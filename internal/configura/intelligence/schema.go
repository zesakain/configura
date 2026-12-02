package intelligence

import (
	"embed"
	"fmt"
	"strings"
	"sync"

	"gopkg.in/yaml.v2"
)

//go:embed data/*.yaml
var embeddedKnowledgeFS embed.FS

// MaturityLevel honestly reports the completeness of a software knowledge pack.
type MaturityLevel string

const (
	MaturityComplete          MaturityLevel = "complete"
	MaturityGood              MaturityLevel = "good"
	MaturityPartial           MaturityLevel = "partial"
	MaturityExperimental      MaturityLevel = "experimental"
	MaturityUnsupported       MaturityLevel = "unsupported"
	MaturityNeedsVerification MaturityLevel = "needs_verification"
)

// Provenance records the authoritative source of a knowledge pack.
type Provenance struct {
	Source        string `yaml:"source"`
	URL           string `yaml:"url"`
	RetrievedDate string `yaml:"retrieved_date"`
	TargetVersion string `yaml:"target_version"`
}

// DirectiveSpec describes a single documented configuration directive.
type DirectiveSpec struct {
	Name           string   `yaml:"name"`
	Contexts       []string `yaml:"contexts"`
	ArgType        string   `yaml:"arg_type"`
	AcceptedValues []string `yaml:"accepted_values,omitempty"`
	DefaultValue   string   `yaml:"default,omitempty"`
	Required       bool     `yaml:"required,omitempty"`
	IntroducedIn   string   `yaml:"introduced_in,omitempty"`
	DeprecatedIn   string   `yaml:"deprecated_in,omitempty"`
	RemovedIn      string   `yaml:"removed_in,omitempty"`
	Description    string   `yaml:"description"`
	Example        string   `yaml:"example,omitempty"`
	CommonMistake  string   `yaml:"common_mistake,omitempty"`
	Related        []string `yaml:"related,omitempty"`
	Reference      string   `yaml:"reference,omitempty"`
}

// SnippetSpec describes a version-aware configuration snippet.
type SnippetSpec struct {
	ID           string `yaml:"id"`
	Label        string `yaml:"label"`
	Trigger      string `yaml:"trigger"`
	Body         string `yaml:"body"`
	Description  string `yaml:"description"`
	SecurityNote string `yaml:"security_note,omitempty"`
	MinVersion   string `yaml:"min_version,omitempty"`
}

// CoverageSpec declares honest capability maturity for a software pack.
type CoverageSpec struct {
	Detection     MaturityLevel `yaml:"detection"`
	Syntax        MaturityLevel `yaml:"syntax"`
	Completion    MaturityLevel `yaml:"completion"`
	Diagnostics   MaturityLevel `yaml:"diagnostics"`
	Correction    MaturityLevel `yaml:"correction"`
	Snippets      MaturityLevel `yaml:"snippets"`
	Documentation MaturityLevel `yaml:"documentation"`
	Validation    MaturityLevel `yaml:"validation"`
}

// ValidatorSpec defines safe external validation and version commands.
type ValidatorSpec struct {
	Executable  string   `yaml:"executable"`
	CheckArgs   []string `yaml:"check_args"`   // e.g. ["-t", "-c", "{file}"] or ["-c", "-f", "{file}"]
	VersionArgs []string `yaml:"version_args"` // e.g. ["-v"] or ["--version"]
	UsesTemp    bool     `yaml:"uses_temp"`
}

// SoftwareKnowledge is the declarative knowledge schema for a software package.
type SoftwareKnowledge struct {
	ID          string          `yaml:"id"`
	Name        string          `yaml:"name"`
	Category    string          `yaml:"category"`
	Versions    []string        `yaml:"versions"`
	Provenance  Provenance      `yaml:"provenance"`
	Coverage    CoverageSpec    `yaml:"coverage"`
	Validator   ValidatorSpec   `yaml:"validator"`
	CommonPaths []string        `yaml:"common_paths,omitempty"`
	Directives  []DirectiveSpec `yaml:"directives"`
	Snippets    []SnippetSpec   `yaml:"snippets,omitempty"`

	// Indexed lookup populated on registration
	byName map[string]DirectiveSpec
}

// Catalog manages all loaded SoftwareKnowledge packs.
type Catalog struct {
	mu             sync.RWMutex
	packs          map[string]*SoftwareKnowledge
	order          []string
	targetVersions map[string]string
}

// NewCatalog creates an empty knowledge Catalog.
func NewCatalog() *Catalog {
	return &Catalog{
		packs:          make(map[string]*SoftwareKnowledge),
		targetVersions: make(map[string]string),
	}
}

// SetTargetVersion overrides the active target version for a software pack.
func (c *Catalog) SetTargetVersion(softwareID, version string) {
	id := strings.ToLower(strings.TrimSpace(softwareID))
	if id == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.targetVersions == nil {
		c.targetVersions = make(map[string]string)
	}
	if strings.TrimSpace(version) == "" {
		delete(c.targetVersions, id)
		return
	}
	c.targetVersions[id] = strings.TrimSpace(version)
}

// TargetVersion returns the active target version override for a software pack,
// falling back to the pack's Provenance.TargetVersion if no override is set.
func (c *Catalog) TargetVersion(softwareID string) string {
	id := strings.ToLower(strings.TrimSpace(softwareID))
	c.mu.RLock()
	defer c.mu.RUnlock()
	if v, ok := c.targetVersions[id]; ok && v != "" {
		return v
	}
	if sk, ok := c.packs[id]; ok {
		return sk.Provenance.TargetVersion
	}
	return ""
}

// Register validates and indexes a SoftwareKnowledge pack.
func (c *Catalog) Register(sk *SoftwareKnowledge) error {
	if sk == nil || strings.TrimSpace(sk.ID) == "" {
		return fmt.Errorf("software knowledge id cannot be empty")
	}
	id := strings.ToLower(strings.TrimSpace(sk.ID))
	sk.ID = id
	sk.byName = make(map[string]DirectiveSpec, len(sk.Directives))
	for _, d := range sk.Directives {
		if d.Name != "" {
			sk.byName[strings.ToLower(d.Name)] = d
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.packs[id]; !exists {
		c.order = append(c.order, id)
	}
	c.packs[id] = sk
	return nil
}

// Get retrieves a SoftwareKnowledge pack by ID.
func (c *Catalog) Get(id string) (*SoftwareKnowledge, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	sk, ok := c.packs[strings.ToLower(strings.TrimSpace(id))]
	return sk, ok
}

// List returns all registered SoftwareKnowledge packs in order.
func (c *Catalog) List() []*SoftwareKnowledge {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*SoftwareKnowledge, 0, len(c.order))
	for _, id := range c.order {
		if sk, ok := c.packs[id]; ok {
			out = append(out, sk)
		}
	}
	return out
}

// LookupDirective returns directive metadata for a software ID and directive name.
func (c *Catalog) LookupDirective(softwareID, directive string) (DirectiveSpec, bool) {
	sk, ok := c.Get(softwareID)
	if !ok {
		return DirectiveSpec{}, false
	}
	d, found := sk.byName[strings.ToLower(strings.TrimSpace(directive))]
	return d, found
}

// DirectivesForContext returns directives valid in contextName (or all if contextName is empty).
func (sk *SoftwareKnowledge) DirectivesForContext(contextName string) []DirectiveSpec {
	if contextName == "" {
		return sk.Directives
	}
	ctxLower := strings.ToLower(contextName)
	var out []DirectiveSpec
	for _, d := range sk.Directives {
		for _, c := range d.Contexts {
			if strings.ToLower(c) == ctxLower || c == "*" {
				out = append(out, d)
				break
			}
		}
	}
	return out
}

// DefaultCatalog is the global software knowledge catalog loaded from embedded YAML packs.
var DefaultCatalog = NewCatalog()

func init() {
	entries, err := embeddedKnowledgeFS.ReadDir("data")
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		raw, err := embeddedKnowledgeFS.ReadFile("data/" + e.Name())
		if err != nil {
			continue
		}
		var sk SoftwareKnowledge
		if err := yaml.Unmarshal(raw, &sk); err == nil && sk.ID != "" {
			_ = DefaultCatalog.Register(&sk)
		}
	}
}
