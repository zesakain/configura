package theme

import (
	"errors"
	"strings"
	"sync"

	"github.com/micro-editor/tcell/v2"
)

// GlyphSet defines UI icons and box-drawing characters with ASCII fallbacks.
type GlyphSet struct {
	Brand       string
	FolderOpen  string
	FolderClose string
	File        string
	ActiveDot   string
	Modified    string
	Error       string
	Warning     string
	Success     string
	ArrowRight  string
	BorderH     rune
	BorderV     rune
	CornerTL    rune
	CornerTR    rune
	CornerBL    rune
	CornerBR    rune
	TeeLeft     rune
	TeeRight    rune
	TeeTop      rune
	TeeBottom   rune
}

// UnicodeGlyphs provides crisp cyberpunk pixel/box-drawing glyphs.
var UnicodeGlyphs = GlyphSet{
	Brand:       "◈",
	FolderOpen:  "▾",
	FolderClose: "▸",
	File:        "·",
	ActiveDot:   "●",
	Modified:    "◆",
	Error:       "✖",
	Warning:     "▲",
	Success:     "✔",
	ArrowRight:  "›",
	BorderH:     '─',
	BorderV:     '│',
	CornerTL:    '┌',
	CornerTR:    '┐',
	CornerBL:    '└',
	CornerBR:    '┘',
	TeeLeft:     '├',
	TeeRight:    '┤',
	TeeTop:      '┬',
	TeeBottom:   '┴',
}

// ASCIIGlyphs provides portable ASCII fallbacks for limited terminals.
var ASCIIGlyphs = GlyphSet{
	Brand:       "*",
	FolderOpen:  "v",
	FolderClose: ">",
	File:        "-",
	ActiveDot:   "*",
	Modified:    "+",
	Error:       "X",
	Warning:     "!",
	Success:     "OK",
	ArrowRight:  ">",
	BorderH:     '-',
	BorderV:     '|',
	CornerTL:    '+',
	CornerTR:    '+',
	CornerBL:    '+',
	CornerBR:    '+',
	TeeLeft:     '+',
	TeeRight:    '+',
	TeeTop:      '+',
	TeeBottom:   '+',
}

// Palette defines semantic colors for a Configura IDE theme.
type Palette struct {
	BgPrimary    tcell.Color
	BgPanel      tcell.Color
	BgPanelAlt   tcell.Color
	BgActive     tcell.Color
	BgSelection  tcell.Color
	AccentCyan   tcell.Color
	AccentPurple tcell.Color
	AccentMag    tcell.Color
	Success      tcell.Color
	Warning      tcell.Color
	Error        tcell.Color
	FgPrimary    tcell.Color
	FgMuted      tcell.Color
	Border       tcell.Color
	BorderActive tcell.Color
}

// Theme represents a complete Configura visual theme.
type Theme struct {
	ID          string
	Name        string
	Description string
	Palette     Palette
	UseDefault  bool // True for classic-terminal to respect terminal default bg/fg
}

func hex(s string) tcell.Color {
	return tcell.GetColor(s)
}

// StylePanel returns the base panel background/foreground style.
func (t *Theme) StylePanel() tcell.Style {
	if t.UseDefault {
		return tcell.StyleDefault
	}
	return tcell.StyleDefault.Background(t.Palette.BgPanel).Foreground(t.Palette.FgPrimary)
}

// StylePanelAlt returns the secondary surface style.
func (t *Theme) StylePanelAlt() tcell.Style {
	if t.UseDefault {
		return tcell.StyleDefault
	}
	return tcell.StyleDefault.Background(t.Palette.BgPanelAlt).Foreground(t.Palette.FgPrimary)
}

// StyleHeader returns the top bar / panel header style.
func (t *Theme) StyleHeader() tcell.Style {
	if t.UseDefault {
		return tcell.StyleDefault.Bold(true)
	}
	return tcell.StyleDefault.Background(t.Palette.BgPanelAlt).Foreground(t.Palette.AccentCyan).Bold(true)
}

// StyleActiveTab returns the active tab/badge style.
func (t *Theme) StyleActiveTab() tcell.Style {
	if t.UseDefault {
		return tcell.StyleDefault.Reverse(true).Bold(true)
	}
	return tcell.StyleDefault.Background(t.Palette.AccentPurple).Foreground(t.Palette.FgPrimary).Bold(true)
}

// StyleInactiveTab returns the inactive tab style.
func (t *Theme) StyleInactiveTab() tcell.Style {
	if t.UseDefault {
		return tcell.StyleDefault
	}
	return tcell.StyleDefault.Background(t.Palette.BgPanel).Foreground(t.Palette.FgMuted)
}

// StyleSelection returns the highlighted row style.
func (t *Theme) StyleSelection() tcell.Style {
	if t.UseDefault {
		return tcell.StyleDefault.Reverse(true)
	}
	return tcell.StyleDefault.Background(t.Palette.BgSelection).Foreground(t.Palette.AccentCyan).Bold(true)
}

// StyleBorder returns the panel border style (highlighted when focused).
func (t *Theme) StyleBorder(focused bool) tcell.Style {
	if t.UseDefault {
		if focused {
			return tcell.StyleDefault.Bold(true)
		}
		return tcell.StyleDefault
	}
	fg := t.Palette.Border
	if focused {
		fg = t.Palette.BorderActive
	}
	return tcell.StyleDefault.Background(t.Palette.BgPanel).Foreground(fg)
}

// StyleCyan returns the cyan accent style on the panel surface.
func (t *Theme) StyleCyan() tcell.Style {
	if t.UseDefault {
		return tcell.StyleDefault.Bold(true)
	}
	return tcell.StyleDefault.Background(t.Palette.BgPanel).Foreground(t.Palette.AccentCyan)
}

// StylePurple returns the purple accent style on the panel surface.
func (t *Theme) StylePurple() tcell.Style {
	if t.UseDefault {
		return tcell.StyleDefault.Bold(true)
	}
	return tcell.StyleDefault.Background(t.Palette.BgPanel).Foreground(t.Palette.AccentPurple)
}

// StyleMagenta returns the magenta accent style on the panel surface.
func (t *Theme) StyleMagenta() tcell.Style {
	if t.UseDefault {
		return tcell.StyleDefault.Bold(true)
	}
	return tcell.StyleDefault.Background(t.Palette.BgPanel).Foreground(t.Palette.AccentMag)
}

// StyleSuccess returns the success indicator style.
func (t *Theme) StyleSuccess() tcell.Style {
	if t.UseDefault {
		return tcell.StyleDefault.Bold(true)
	}
	return tcell.StyleDefault.Background(t.Palette.BgPanel).Foreground(t.Palette.Success)
}

// StyleWarning returns the warning indicator style.
func (t *Theme) StyleWarning() tcell.Style {
	if t.UseDefault {
		return tcell.StyleDefault.Bold(true)
	}
	return tcell.StyleDefault.Background(t.Palette.BgPanel).Foreground(t.Palette.Warning)
}

// StyleError returns the error indicator style.
func (t *Theme) StyleError() tcell.Style {
	if t.UseDefault {
		return tcell.StyleDefault.Bold(true)
	}
	return tcell.StyleDefault.Background(t.Palette.BgPanel).Foreground(t.Palette.Error)
}

// StyleMuted returns the muted/secondary text style.
func (t *Theme) StyleMuted() tcell.Style {
	if t.UseDefault {
		return tcell.StyleDefault
	}
	return tcell.StyleDefault.Background(t.Palette.BgPanel).Foreground(t.Palette.FgMuted)
}

// ApplyToColorscheme updates Micro's UI colorscheme keys to harmonize with the Configura theme.
func (t *Theme) ApplyToColorscheme(cs map[string]tcell.Style) {
	if cs == nil || t.UseDefault {
		return
	}
	cs["statusline"] = t.StyleHeader()
	cs["statusline.inactive"] = t.StyleInactiveTab()
	cs["tabbar"] = t.StyleInactiveTab()
	cs["tabbar.active"] = t.StyleActiveTab()
	cs["divider"] = t.StyleBorder(false)
	cs["selection"] = t.StyleSelection()
	cs["line-number"] = t.StyleMuted()
	cs["current-line-number"] = t.StyleCyan().Bold(true)
}

// Registry stores and manages available Configura themes.
type Registry struct {
	mu     sync.RWMutex
	themes map[string]*Theme
	order  []string
	active string
	ascii  bool
}

// NewRegistry creates an empty theme Registry.
func NewRegistry() *Registry {
	return &Registry{
		themes: make(map[string]*Theme),
	}
}

// Register adds a theme to the registry.
func (r *Registry) Register(t *Theme) error {
	if t == nil || t.ID == "" {
		return errors.New("theme id cannot be empty")
	}
	id := strings.ToLower(strings.TrimSpace(t.ID))
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.themes[id]; !exists {
		r.order = append(r.order, id)
	}
	t.ID = id
	r.themes[id] = t
	if r.active == "" {
		r.active = id
	}
	return nil
}

// Get retrieves a theme by ID.
func (r *Registry) Get(id string) (*Theme, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.themes[strings.ToLower(strings.TrimSpace(id))]
	return t, ok
}

// List returns all registered themes in registration order.
func (r *Registry) List() []*Theme {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*Theme, 0, len(r.order))
	for _, id := range r.order {
		if t, ok := r.themes[id]; ok {
			out = append(out, t)
		}
	}
	return out
}

// Active returns the currently active theme.
func (r *Registry) Active() *Theme {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if t, ok := r.themes[r.active]; ok {
		return t
	}
	return cyberpunkNeonTheme
}

// SetActive switches the active theme by ID.
func (r *Registry) SetActive(id string) (*Theme, error) {
	key := strings.ToLower(strings.TrimSpace(id))
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.themes[key]
	if !ok {
		return nil, errors.New("unknown theme: " + id)
	}
	r.active = key
	return t, nil
}

// SetASCII toggles ASCII-compatible glyph fallbacks.
func (r *Registry) SetASCII(ascii bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ascii = ascii
}

// Glyphs returns the active GlyphSet (Unicode or ASCII fallback).
func (r *Registry) Glyphs() GlyphSet {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.ascii {
		return ASCIIGlyphs
	}
	return UnicodeGlyphs
}

var cyberpunkNeonTheme = &Theme{
	ID:          "cyberpunk-neon",
	Name:        "Cyberpunk Neon",
	Description: "Deep navy surfaces with electric cyan, purple, and magenta accents",
	Palette: Palette{
		BgPrimary:    hex("#090B16"),
		BgPanel:      hex("#101426"),
		BgPanelAlt:   hex("#141A2B"),
		BgActive:     hex("#1A2035"),
		BgSelection:  hex("#1E2947"),
		AccentCyan:   hex("#00F5FF"),
		AccentPurple: hex("#9D4EDD"),
		AccentMag:    hex("#FF2E88"),
		Success:      hex("#39FF88"),
		Warning:      hex("#FFD166"),
		Error:        hex("#FF4560"),
		FgPrimary:    hex("#E6F1FF"),
		FgMuted:      hex("#77839B"),
		Border:       hex("#232B45"),
		BorderActive: hex("#00F5FF"),
	},
}

// DefaultRegistry is the global Configura theme registry.
var DefaultRegistry = NewRegistry()

func init() {
	builtins := []*Theme{
		cyberpunkNeonTheme,
		{
			ID:          "midnight-purple",
			Name:        "Midnight Purple",
			Description: "Velvet midnight surfaces with neon violet and ice-blue accents",
			Palette: Palette{
				BgPrimary:    hex("#0B0914"),
				BgPanel:      hex("#130F24"),
				BgPanelAlt:   hex("#1B1533"),
				BgActive:     hex("#251D44"),
				BgSelection:  hex("#2F2456"),
				AccentCyan:   hex("#72EFDD"),
				AccentPurple: hex("#B5179E"),
				AccentMag:    hex("#F72585"),
				Success:      hex("#4CC9F0"),
				Warning:      hex("#FFD166"),
				Error:        hex("#FF4D6D"),
				FgPrimary:    hex("#EDE8FF"),
				FgMuted:      hex("#8B80A8"),
				Border:       hex("#2D244D"),
				BorderActive: hex("#B5179E"),
			},
		},
		{
			ID:          "matrix-green",
			Name:        "Matrix Green",
			Description: "Obsidian terminal surfaces with phosphor-green highlights",
			Palette: Palette{
				BgPrimary:    hex("#050A06"),
				BgPanel:      hex("#0A120C"),
				BgPanelAlt:   hex("#101C13"),
				BgActive:     hex("#16281A"),
				BgSelection:  hex("#1B3521"),
				AccentCyan:   hex("#39FF88"),
				AccentPurple: hex("#00C896"),
				AccentMag:    hex("#AACC00"),
				Success:      hex("#39FF88"),
				Warning:      hex("#FFD166"),
				Error:        hex("#FF4560"),
				FgPrimary:    hex("#D8FDE4"),
				FgMuted:      hex("#5E8068"),
				Border:       hex("#1E3323"),
				BorderActive: hex("#39FF88"),
			},
		},
		{
			ID:          "synthwave",
			Name:        "Synthwave",
			Description: "Retro-futuristic dusk surfaces with hot magenta and sunset amber",
			Palette: Palette{
				BgPrimary:    hex("#120A1E"),
				BgPanel:      hex("#1A102B"),
				BgPanelAlt:   hex("#24173B"),
				BgActive:     hex("#2F1E4D"),
				BgSelection:  hex("#3A255E"),
				AccentCyan:   hex("#00E5FF"),
				AccentPurple: hex("#FF2E88"),
				AccentMag:    hex("#FF7B00"),
				Success:      hex("#39FF88"),
				Warning:      hex("#FFD166"),
				Error:        hex("#FF3366"),
				FgPrimary:    hex("#FFF0FA"),
				FgMuted:      hex("#947EB0"),
				Border:       hex("#3B285C"),
				BorderActive: hex("#FF2E88"),
			},
		},
		{
			ID:          "monochrome",
			Name:        "Monochrome",
			Description: "High-contrast grayscale cyberpunk terminal theme",
			Palette: Palette{
				BgPrimary:    hex("#0A0A0C"),
				BgPanel:      hex("#121216"),
				BgPanelAlt:   hex("#1A1A20"),
				BgActive:     hex("#24242C"),
				BgSelection:  hex("#30303B"),
				AccentCyan:   hex("#FFFFFF"),
				AccentPurple: hex("#CCCCCC"),
				AccentMag:    hex("#AAAAAA"),
				Success:      hex("#D8D8D8"),
				Warning:      hex("#B8B8B8"),
				Error:        hex("#FFFFFF"),
				FgPrimary:    hex("#F0F0F5"),
				FgMuted:      hex("#7A7A85"),
				Border:       hex("#2E2E36"),
				BorderActive: hex("#FFFFFF"),
			},
		},
		{
			ID:          "classic-terminal",
			Name:        "Classic Terminal",
			Description: "Respects default terminal palette for limited-color environments",
			UseDefault:  true,
		},
	}

	for _, t := range builtins {
		_ = DefaultRegistry.Register(t)
	}
}
