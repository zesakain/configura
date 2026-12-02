package profile

import (
	"errors"
	"path/filepath"
	"strings"
	"sync"
)

// CategoryGroup holds a category name and its registered profiles.
type CategoryGroup struct {
	Category Category
	Profiles []*Profile
}

// Registry manages all available configuration profiles.
type Registry struct {
	mu       sync.RWMutex
	profiles map[string]*Profile
	aliases  map[string]string
	order    []string
}

// NewRegistry creates an empty profile Registry.
func NewRegistry() *Registry {
	return &Registry{
		profiles: make(map[string]*Profile),
		aliases:  make(map[string]string),
	}
}

// Register adds a profile to the registry.
func (r *Registry) Register(p *Profile) error {
	if p == nil || p.ID == "" {
		return errors.New("profile id cannot be empty")
	}
	id := strings.ToLower(strings.TrimSpace(p.ID))
	if id == PlainProfileID || id == string(ModeAuto) {
		return errors.New("profile id cannot use reserved mode name")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.profiles[id]; !exists {
		r.order = append(r.order, id)
	}
	p.ID = id
	r.profiles[id] = p
	r.aliases[id] = id
	for _, alias := range p.Aliases {
		a := strings.ToLower(strings.TrimSpace(alias))
		if a != "" {
			r.aliases[a] = id
		}
	}
	return nil
}

// Get looks up a profile by ID or alias (case-insensitive).
func (r *Registry) Get(idOrAlias string) (*Profile, bool) {
	key := strings.ToLower(strings.TrimSpace(idOrAlias))
	if key == "" {
		return nil, false
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	if id, ok := r.aliases[key]; ok {
		p, found := r.profiles[id]
		return p, found
	}
	return nil, false
}

// List returns all registered profiles in registration order.
func (r *Registry) List() []*Profile {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]*Profile, 0, len(r.order))
	for _, id := range r.order {
		if p, ok := r.profiles[id]; ok {
			out = append(out, p)
		}
	}
	return out
}

// ListByCategory returns profiles grouped by CategoryOrder.
func (r *Registry) ListByCategory() []CategoryGroup {
	r.mu.RLock()
	defer r.mu.RUnlock()

	byCat := make(map[Category][]*Profile)
	for _, id := range r.order {
		p := r.profiles[id]
		byCat[p.Category] = append(byCat[p.Category], p)
	}

	groups := make([]CategoryGroup, 0, len(CategoryOrder))
	for _, cat := range CategoryOrder {
		if ps := byCat[cat]; len(ps) > 0 {
			groups = append(groups, CategoryGroup{
				Category: cat,
				Profiles: ps,
			})
		}
	}
	return groups
}

// Search returns profiles whose ID, Name, Category, Description, or Aliases match query.
func (r *Registry) Search(query string) []*Profile {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return r.List()
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	var matches []*Profile
	for _, id := range r.order {
		p := r.profiles[id]
		if matchesProfileQuery(p, q) {
			matches = append(matches, p)
		}
	}
	return matches
}

func matchesProfileQuery(p *Profile, q string) bool {
	if strings.Contains(strings.ToLower(p.ID), q) ||
		strings.Contains(strings.ToLower(p.Name), q) ||
		strings.Contains(strings.ToLower(string(p.Category)), q) ||
		strings.Contains(strings.ToLower(p.Description), q) {
		return true
	}
	for _, alias := range p.Aliases {
		if strings.Contains(strings.ToLower(alias), q) {
			return true
		}
	}
	return false
}

const minDetectionScore = 5

// Detect identifies the best-matching profile using file path patterns and content heuristics.
// Content heuristics are evaluated across sample lines so arbitrary filenames (e.g. "config",
// "rules", "backup", "server.conf") are detected reliably.
func (r *Registry) Detect(path string, lines []string) (*Profile, int) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	base := strings.ToLower(filepath.Base(path))
	sample := buildSampleText(lines, 100)

	var best *Profile
	bestScore := 0

	for _, id := range r.order {
		p := r.profiles[id]
		score := scoreProfile(p, base, path, sample)
		if score > bestScore {
			bestScore = score
			best = p
		}
	}

	if bestScore < minDetectionScore {
		return nil, 0
	}
	return best, bestScore
}

func buildSampleText(lines []string, maxLines int) string {
	if len(lines) == 0 {
		return ""
	}
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	return strings.Join(lines, "\n")
}

func scoreProfile(p *Profile, base, fullPath, sample string) int {
	score := 0

	if base != "" && base != "." {
		for _, pat := range p.FilePatterns {
			lp := strings.ToLower(pat)
			if matched, err := filepath.Match(lp, base); err == nil && matched {
				score += 10
				break
			}
			if strings.Contains(lp, "/") && fullPath != "" {
				if matched, err := filepath.Match(lp, strings.ToLower(fullPath)); err == nil && matched {
					score += 10
					break
				}
			}
		}
	}

	if sample != "" {
		for _, h := range p.Heuristics {
			if h.Pattern != nil && h.Pattern.MatchString(sample) {
				score += h.Weight
			}
		}
	}

	return score
}

// DefaultRegistry is the global registry populated with built-in profiles.
var DefaultRegistry = NewRegistry()

func init() {
	registerBuiltinProfiles(DefaultRegistry)
}
