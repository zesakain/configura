package docs

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// PersistedDocTab stores lightweight metadata for restoring a documentation tab.
type PersistedDocTab struct {
	CanonicalID string `json:"canonical_id"`
	Path        string `json:"path"`
	Package     string `json:"package"`
	Title       string `json:"title"`
	Format      string `json:"format"`
	Compressed  bool   `json:"compressed"`
	IsExample   bool   `json:"is_example"`
	ScrollY     int    `json:"scroll_y"`
	SearchQuery string `json:"search_query,omitempty"`
}

// SessionState stores the persisted documentation tab session.
type SessionState struct {
	Tabs     []PersistedDocTab `json:"tabs"`
	ActiveID string            `json:"active_id"`
}

// SaveSession writes lightweight documentation tab metadata to path.
func SaveSession(path string, mgr *TabManager) error {
	if mgr == nil || path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	list := mgr.List()
	state := SessionState{
		ActiveID: mgr.ActiveID(),
		Tabs:     make([]PersistedDocTab, 0, len(list)),
	}
	for _, m := range list {
		state.Tabs = append(state.Tabs, PersistedDocTab{
			CanonicalID: m.CanonicalID,
			Path:        m.Entry.Path,
			Package:     m.Entry.Package,
			Title:       m.Entry.Title,
			Format:      string(m.Entry.Format),
			Compressed:  m.Entry.Compressed,
			IsExample:   m.Entry.IsExample,
			ScrollY:     m.ScrollY,
			SearchQuery: m.SearchQuery,
		})
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// LoadSession reads persisted documentation tabs and verifies whether each source file still exists.
func LoadSession(path string) ([]DocTabMeta, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	var state SessionState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, "", err
	}

	out := make([]DocTabMeta, 0, len(state.Tabs))
	for _, pt := range state.Tabs {
		_, statErr := os.Stat(pt.Path)
		entry := DocEntry{
			Package:    pt.Package,
			Title:      pt.Title,
			Path:       pt.Path,
			Format:     DocFormat(pt.Format),
			Compressed: pt.Compressed,
			IsExample:  pt.IsExample,
		}
		out = append(out, DocTabMeta{
			CanonicalID: pt.CanonicalID,
			Title:       FormatTabTitle(entry),
			Entry:       entry,
			History:     []DocEntry{entry},
			ScrollY:     pt.ScrollY,
			SearchQuery: pt.SearchQuery,
			Unavailable: statErr != nil,
		})
	}
	return out, state.ActiveID, nil
}
