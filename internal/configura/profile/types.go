package profile

import "regexp"

// Mode represents how a buffer's configuration profile is managed.
type Mode string

const (
	// ModeAuto automatically detects the configuration format from filename and content.
	ModeAuto Mode = "auto"
	// ModeManual locks the buffer to a user-selected profile.
	ModeManual Mode = "manual"
	// ModePlain disables configuration-specific intelligence for the buffer.
	ModePlain Mode = "plain"
)

// PlainProfileID is the reserved identifier for Plain Mode.
const PlainProfileID = "plain"

// Category groups configuration profiles by infrastructure domain.
type Category string

// Capability declares a specific IDE feature supported by a profile.
type Capability string

const (
	CapDetection     Capability = "detection"
	CapSyntax        Capability = "syntax"
	CapCompletion    Capability = "completion"
	CapDiagnostics   Capability = "diagnostics"
	CapDocumentation Capability = "documentation"
	CapQuickFix      Capability = "quickfix"
	CapValidation    Capability = "validation"
)

const (
	CategoryNetworking Category = "NETWORKING"
	CategoryDNS        Category = "DNS"
	CategoryMail       Category = "MAIL"
	CategoryDirectory  Category = "DIRECTORY"
	CategoryWeb        Category = "WEB"
	CategoryGeneral    Category = "GENERAL"
)

// CategoryOrder defines the display order of categories in the UI.
var CategoryOrder = []Category{
	CategoryNetworking,
	CategoryDNS,
	CategoryMail,
	CategoryDirectory,
	CategoryWeb,
	CategoryGeneral,
}

// Heuristic defines a weighted content-matching rule for format detection.
type Heuristic struct {
	Pattern     *regexp.Regexp
	Weight      int
	Description string
}

// Snippet represents a reusable configuration block or template.
type Snippet struct {
	Trigger     string
	Label       string
	Body        string
	Description string
}

// CompletionContext describes the cursor context for configuration-aware completion.
type CompletionContext struct {
	Line       string
	Prefix     string
	BlockStack []string
	LineNumber int
	Column     int
}

// CompletionItem represents a single configuration completion candidate.
type CompletionItem struct {
	Label         string
	InsertText    string
	Detail        string
	Documentation string
	Kind          string
	Score         int
}

// Completer provides context-aware completions for a profile.
type Completer interface {
	Complete(ctx CompletionContext) []CompletionItem
}

// DiagnosticSeverity indicates the severity of a configuration diagnostic.
type DiagnosticSeverity int

const (
	SeverityInfo DiagnosticSeverity = iota
	SeverityWarning
	SeverityError
)

// Diagnostic represents a syntax or configuration issue found in a buffer.
type Diagnostic struct {
	Line     int
	Column   int
	EndCol   int
	Severity DiagnosticSeverity
	Code     string
	Message  string
	Source   string
}

// DiagnosticsProvider analyzes buffer lines and returns diagnostics.
type DiagnosticsProvider interface {
	Analyze(lines []string) []Diagnostic
}

// Validator runs safe validation checks (e.g., dry-run external tools).
type Validator interface {
	Name() string
	Available() bool
	Validate(path string, content []byte) ([]Diagnostic, error)
}

// DocEntry holds documentation metadata for a configuration directive.
type DocEntry struct {
	Directive   string
	Service     string
	Summary     string
	Parameters  string
	Example     string
	CommonError string
}

// DocProvider looks up documentation for directives in a profile.
type DocProvider interface {
	Lookup(directive string, blockStack []string) (*DocEntry, bool)
}

// Profile defines a configuration intelligence profile for a specific format or daemon.
type Profile struct {
	ID           string
	Aliases      []string
	Name         string
	Category     Category
	Description  string
	SyntaxFile   string
	FilePatterns []string
	Heuristics   []Heuristic
	Capabilities []Capability
	Completer    Completer
	Diagnostics  DiagnosticsProvider
	Validator    Validator
	Docs         DocProvider
	Snippets     []Snippet
}

// HasCapability reports whether the profile explicitly declares capability c.
func (p *Profile) HasCapability(c Capability) bool {
	if p == nil {
		return false
	}
	for _, capItem := range p.Capabilities {
		if capItem == c {
			return true
		}
	}
	return false
}

// BufferState tracks the active configuration profile state for a single buffer.
type BufferState struct {
	Mode           Mode
	ProfileID      string
	DetectedID     string
	ManualOverride bool
}

// NewBufferState creates a default BufferState in Auto Mode.
func NewBufferState() *BufferState {
	return &BufferState{
		Mode: ModeAuto,
	}
}

// SetManual locks the buffer to the specified profile ID.
func (s *BufferState) SetManual(profileID string) {
	if profileID == PlainProfileID {
		s.SetPlain()
		return
	}
	s.Mode = ModeManual
	s.ProfileID = profileID
	s.ManualOverride = true
}

// SetAuto switches the buffer to Auto Mode and clears any manual override.
func (s *BufferState) SetAuto(detectedID string) {
	s.Mode = ModeAuto
	s.ManualOverride = false
	s.DetectedID = detectedID
	s.ProfileID = detectedID
}

// SetPlain disables configuration-specific intelligence for this buffer.
func (s *BufferState) SetPlain() {
	s.Mode = ModePlain
	s.ProfileID = PlainProfileID
	s.ManualOverride = true
}

// ApplyAutoDetection updates the detected profile only if the buffer is in Auto Mode
// and has not been manually overridden.
func (s *BufferState) ApplyAutoDetection(detectedID string) bool {
	s.DetectedID = detectedID
	if s.ManualOverride || s.Mode != ModeAuto {
		return false
	}
	s.ProfileID = detectedID
	return true
}

// EffectiveProfileID returns the active profile ID, or empty string if none.
func (s *BufferState) EffectiveProfileID() string {
	if s.Mode == ModePlain {
		return PlainProfileID
	}
	return s.ProfileID
}
