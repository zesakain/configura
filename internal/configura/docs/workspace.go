package docs

import (
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// OutlineNode represents a heading or section in a documentation page.
type OutlineNode struct {
	Level  int
	Title  string
	Anchor string
	Line   int // 0-based
}

// DocLink represents an internal, cross-reference, anchor, or external link.
type DocLink struct {
	Label      string
	Target     string
	Kind       string // "anchor", "relative", "manref", "external"
	Line       int    // 0-based
	IsExternal bool
}

// DocTabMeta tracks state and navigation history for a dedicated DOC tab.
type DocTabMeta struct {
	CanonicalID string
	Title       string
	Entry       DocEntry
	History     []DocEntry
	HistoryIdx  int
	ScrollY     int
	Outline     []OutlineNode
	Links       []DocLink
	SearchQuery string
	Unavailable bool
}

// TabManager manages open documentation tabs, deduplication, and history.
type TabManager struct {
	mu       sync.RWMutex
	tabs     map[string]*DocTabMeta
	order    []string
	activeID string
}

// NewTabManager creates an empty TabManager.
func NewTabManager() *TabManager {
	return &TabManager{
		tabs: make(map[string]*DocTabMeta),
	}
}

// CanonicalIDFor returns a stable canonical identifier for a DocEntry.
func CanonicalIDFor(e DocEntry) string {
	if e.Path != "" {
		if abs, err := filepath.Abs(e.Path); err == nil {
			return "file:" + abs
		}
		return "file:" + e.Path
	}
	return "pkg:" + strings.ToLower(e.Package) + ":" + strings.ToLower(e.Title)
}

// FormatTabTitle returns a distinct tab label for documentation tabs.
func FormatTabTitle(e DocEntry) string {
	if e.IsExample {
		return "DOC: " + e.Package + " (" + e.Title + ")"
	}
	return "DOC: " + e.Package
}

// Open registers or activates a documentation tab, returning (meta, alreadyOpen).
func (m *TabManager) Open(e DocEntry, content string) (*DocTabMeta, bool) {
	cid := CanonicalIDFor(e)

	m.mu.Lock()
	defer m.mu.Unlock()

	if existing, ok := m.tabs[cid]; ok {
		m.activeID = cid
		return existing, true
	}

	meta := &DocTabMeta{
		CanonicalID: cid,
		Title:       FormatTabTitle(e),
		Entry:       e,
		History:     []DocEntry{e},
		HistoryIdx:  0,
		Outline:     ExtractOutline(content, e.Format),
		Links:       ExtractLinks(content, e),
	}
	m.tabs[cid] = meta
	m.order = append(m.order, cid)
	m.activeID = cid
	return meta, false
}

// Navigate pushes a new DocEntry onto the specified tab's history stack.
func (m *TabManager) Navigate(cid string, next DocEntry, content string) (*DocTabMeta, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	meta, ok := m.tabs[cid]
	if !ok {
		return nil, false
	}
	if meta.HistoryIdx < len(meta.History)-1 {
		meta.History = meta.History[:meta.HistoryIdx+1]
	}
	meta.History = append(meta.History, next)
	meta.HistoryIdx = len(meta.History) - 1
	meta.Entry = next
	meta.Title = FormatTabTitle(next)
	meta.ScrollY = 0
	meta.Outline = ExtractOutline(content, next.Format)
	meta.Links = ExtractLinks(content, next)
	return meta, true
}

// Back moves backward in a tab's navigation history.
func (m *TabManager) Back(cid string) (DocEntry, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	meta, ok := m.tabs[cid]
	if !ok || meta.HistoryIdx <= 0 {
		return DocEntry{}, false
	}
	meta.HistoryIdx--
	meta.Entry = meta.History[meta.HistoryIdx]
	meta.Title = FormatTabTitle(meta.Entry)
	return meta.Entry, true
}

// Forward moves forward in a tab's navigation history.
func (m *TabManager) Forward(cid string) (DocEntry, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	meta, ok := m.tabs[cid]
	if !ok || meta.HistoryIdx >= len(meta.History)-1 {
		return DocEntry{}, false
	}
	meta.HistoryIdx++
	meta.Entry = meta.History[meta.HistoryIdx]
	meta.Title = FormatTabTitle(meta.Entry)
	return meta.Entry, true
}

// Close removes a documentation tab by canonical ID.
func (m *TabManager) Close(cid string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.tabs, cid)
	for i, id := range m.order {
		if id == cid {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
	if m.activeID == cid {
		if len(m.order) > 0 {
			m.activeID = m.order[len(m.order)-1]
		} else {
			m.activeID = ""
		}
	}
}

// Get retrieves metadata for a canonical ID.
func (m *TabManager) Get(cid string) (*DocTabMeta, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	meta, ok := m.tabs[cid]
	return meta, ok
}

// SetScroll updates the saved scroll row for a tab.
func (m *TabManager) SetScroll(cid string, y int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if meta, ok := m.tabs[cid]; ok {
		meta.ScrollY = y
	}
}

// SetActive sets the active documentation tab ID.
func (m *TabManager) SetActive(cid string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tabs[cid]; ok {
		m.activeID = cid
	}
}

// ActiveID returns the active documentation tab canonical ID.
func (m *TabManager) ActiveID() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.activeID
}

// List returns all open documentation tabs in order.
func (m *TabManager) List() []*DocTabMeta {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*DocTabMeta, 0, len(m.order))
	for _, id := range m.order {
		if meta, ok := m.tabs[id]; ok {
			out = append(out, meta)
		}
	}
	return out
}

var (
	mdHeadingRe = regexp.MustCompile(`^(#{1,4})\s+(.+)$`)
	mdLinkRe    = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	manRefRe    = regexp.MustCompile(`\b([a-zA-Z0-9_.-]+)\(([1-8])\)`)
	manSecRe    = regexp.MustCompile(`^[A-Z][A-Z0-9 _-]{2,40}$`)
)

// ExtractOutline parses headings and sections from documentation text.
func ExtractOutline(content string, format DocFormat) []OutlineNode {
	var nodes []OutlineNode
	lines := strings.Split(content, "\n")

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if m := mdHeadingRe.FindStringSubmatch(trimmed); len(m) == 3 {
			title := strings.TrimSpace(strings.TrimRight(m[2], "#"))
			nodes = append(nodes, OutlineNode{
				Level:  len(m[1]),
				Title:  title,
				Anchor: slugify(title),
				Line:   i,
			})
			continue
		}

		if format == FormatMan && manSecRe.MatchString(trimmed) && !strings.HasPrefix(line, " ") {
			nodes = append(nodes, OutlineNode{
				Level:  1,
				Title:  trimmed,
				Anchor: slugify(trimmed),
				Line:   i,
			})
			continue
		}

		// RST underlined heading (next line is === or ---)
		if format == FormatRST && i+1 < len(lines) {
			next := strings.TrimSpace(lines[i+1])
			if len(next) >= 3 && (strings.Count(next, "=") == len(next) || strings.Count(next, "-") == len(next)) {
				lvl := 1
				if strings.HasPrefix(next, "-") {
					lvl = 2
				}
				nodes = append(nodes, OutlineNode{
					Level:  lvl,
					Title:  trimmed,
					Anchor: slugify(trimmed),
					Line:   i,
				})
			}
		}
	}
	return nodes
}

// ExtractLinks finds Markdown links, relative paths, anchors, and man-page cross-references.
func ExtractLinks(content string, base DocEntry) []DocLink {
	var links []DocLink
	seen := make(map[string]bool)
	lines := strings.Split(content, "\n")

	for i, line := range lines {
		for _, m := range mdLinkRe.FindAllStringSubmatch(line, -1) {
			label, target := strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
			if target == "" || seen[target] {
				continue
			}
			seen[target] = true
			kind := "relative"
			ext := false
			if strings.HasPrefix(target, "#") {
				kind = "anchor"
			} else if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
				kind = "external"
				ext = true
			}
			links = append(links, DocLink{
				Label:      label,
				Target:     target,
				Kind:       kind,
				Line:       i,
				IsExternal: ext,
			})
		}

		for _, m := range manRefRe.FindAllStringSubmatch(line, -1) {
			ref := m[1] + "(" + m[2] + ")"
			if seen[ref] {
				continue
			}
			seen[ref] = true
			links = append(links, DocLink{
				Label:  ref,
				Target: m[1],
				Kind:   "manref",
				Line:   i,
			})
		}
	}
	return links
}

// ResolveLink resolves an anchor, relative local path, or man-page reference safely.
// External links are never fetched automatically.
func ResolveLink(cat *Catalog, current DocEntry, content string, link DocLink) (DocEntry, int, bool) {
	if link.IsExternal {
		return DocEntry{}, 0, false
	}
	switch link.Kind {
	case "anchor":
		targetSlug := slugify(strings.TrimPrefix(link.Target, "#"))
		for _, node := range ExtractOutline(content, current.Format) {
			if node.Anchor == targetSlug {
				return current, node.Line, true
			}
		}
	case "relative":
		if current.Path == "" {
			return DocEntry{}, 0, false
		}
		clean := filepath.Clean(filepath.Join(filepath.Dir(current.Path), link.Target))
		if current.Root != "" {
			rel, err := filepath.Rel(current.Root, clean)
			if err != nil || strings.HasPrefix(rel, "..") {
				return DocEntry{}, 0, false
			}
		}
		if pkg, ok := cat.GetPackage(current.Package); ok {
			for _, e := range pkg.Entries {
				if e.Path == clean {
					return e, 0, true
				}
			}
		}
	case "manref":
		if cat == nil {
			return DocEntry{}, 0, false
		}
		if pkg, ok := cat.GetPackage(link.Target); ok && len(pkg.Entries) > 0 {
			for _, e := range pkg.Entries {
				if e.Format == FormatMan {
					return e, 0, true
				}
			}
			return pkg.Entries[0], 0, true
		}
	}
	return DocEntry{}, 0, false
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
