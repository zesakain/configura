package theme

import (
	"errors"
	"os"
	"strings"
	"sync"

	"github.com/micro-editor/tcell/v2"
)

// ColorCap represents terminal color capability.
type ColorCap int

const (
	Cap16Color ColorCap = iota
	Cap256Color
	CapTrueColor
)

// DetectTerminalColorCap inspects environment variables to determine terminal color support.
func DetectTerminalColorCap() ColorCap {
	ct := strings.ToLower(os.Getenv("COLORTERM"))
	if ct == "truecolor" || ct == "24bit" {
		return CapTrueColor
	}
	term := strings.ToLower(os.Getenv("TERM"))
	if strings.Contains(term, "256color") || strings.Contains(term, "kitty") || strings.Contains(term, "alacritty") || strings.Contains(term, "wezterm") {
		return Cap256Color
	}
	if term == "" || term == "dumb" || term == "linux" || term == "vt100" {
		return Cap16Color
	}
	return Cap256Color
}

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

// Palette defines semantic UI colors for a Configura IDE theme.
type Palette struct {
	BgPrimary    tcell.Color
	BgPanel      tcell.Color
	BgPanelAlt   tcell.Color
	BgActive     tcell.Color
	BgSelection  tcell.Color
	CursorLine   tcell.Color
	AccentCyan   tcell.Color
	AccentPurple tcell.Color
	AccentMag    tcell.Color
	Success      tcell.Color
	Warning      tcell.Color
	Error        tcell.Color
	Info         tcell.Color
	Hint         tcell.Color
	FgPrimary    tcell.Color
	FgMuted      tcell.Color
	Border       tcell.Color
	BorderActive tcell.Color
	SearchMatch  tcell.Color
}

// SyntaxPalette defines semantic syntax color groups shared by editor and docs.
type SyntaxPalette struct {
	Keyword   tcell.Color
	Function  tcell.Color
	Variable  tcell.Color
	Constant  tcell.Color
	String    tcell.Color
	Number    tcell.Color
	Boolean   tcell.Color
	Comment   tcell.Color
	Operator  tcell.Color
	Type      tcell.Color
	Directive tcell.Color
	Section   tcell.Color
	Error     tcell.Color
	Warning   tcell.Color
}

// StyleOptions controls typography and accessibility modifiers.
type StyleOptions struct {
	BoldEnabled   bool
	ItalicEnabled bool
	HighContrast  bool
}

// Theme represents a complete Configura visual and syntax theme.
type Theme struct {
	ID          string
	Name        string
	Description string
	Variant     string // "dark" or "light"
	Custom      bool
	Palette     Palette
	Syntax      SyntaxPalette
	UseDefault  bool // True for classic-terminal to respect terminal default bg/fg
}

func hex(s string) tcell.Color {
	return tcell.GetColor(s)
}

func defaultSyntaxFromPalette(p Palette) SyntaxPalette {
	return SyntaxPalette{
		Keyword:   p.AccentCyan,
		Function:  p.AccentPurple,
		Variable:  p.FgPrimary,
		Constant:  p.AccentCyan,
		String:    p.Success,
		Number:    p.Warning,
		Boolean:   p.Warning,
		Comment:   p.FgMuted,
		Operator:  p.AccentMag,
		Type:      p.AccentPurple,
		Directive: p.AccentCyan,
		Section:   p.AccentPurple,
		Error:     p.Error,
		Warning:   p.Warning,
	}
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

// ApplyToColorscheme updates Micro's UI and Syntax colorscheme keys to match this theme.
func (t *Theme) ApplyToColorscheme(cs map[string]tcell.Style) {
	t.ApplyWithOptions(cs, nil, StyleOptions{BoldEnabled: true, ItalicEnabled: true})
}

// ApplyWithOptions updates Micro's colorscheme and DefStyle using StyleOptions.
func (t *Theme) ApplyWithOptions(cs map[string]tcell.Style, defStyle *tcell.Style, opts StyleOptions) {
	if cs == nil || t.UseDefault {
		return
	}
	syn := t.Syntax
	if syn.Keyword == 0 {
		syn = defaultSyntaxFromPalette(t.Palette)
	}

	edBg := t.Palette.BgPrimary
	edFg := t.Palette.FgPrimary
	baseEd := tcell.StyleDefault.Background(edBg).Foreground(edFg)
	if defStyle != nil {
		*defStyle = baseEd
	}

	maybeBold := func(s tcell.Style) tcell.Style {
		if opts.BoldEnabled {
			return s.Bold(true)
		}
		return s
	}
	maybeItalic := func(s tcell.Style) tcell.Style {
		if opts.ItalicEnabled {
			return s.Italic(true)
		}
		return s
	}

	// UI Roles
	cs["default"] = baseEd
	cs["statusline"] = t.StyleHeader()
	cs["statusline.inactive"] = t.StyleInactiveTab()
	cs["tabbar"] = t.StyleInactiveTab()
	cs["tabbar.active"] = t.StyleActiveTab()
	cs["divider"] = t.StyleBorder(false)
	cs["selection"] = t.StyleSelection()
	cs["line-number"] = t.StyleMuted()
	cs["current-line-number"] = maybeBold(t.StyleCyan())
	if t.Palette.CursorLine != 0 {
		cs["cursor-line"] = tcell.StyleDefault.Background(t.Palette.CursorLine)
	}
	if t.Palette.SearchMatch != 0 {
		cs["hlsearch"] = tcell.StyleDefault.Background(t.Palette.SearchMatch).Foreground(edFg)
	}
	cs["gutter-error"] = maybeBold(tcell.StyleDefault.Background(edBg).Foreground(t.Palette.Error))
	cs["gutter-warning"] = maybeBold(tcell.StyleDefault.Background(edBg).Foreground(t.Palette.Warning))
	cs["gutter-info"] = tcell.StyleDefault.Background(edBg).Foreground(t.Palette.AccentCyan)

	// Unified Syntax Groups
	cs["comment"] = maybeItalic(tcell.StyleDefault.Background(edBg).Foreground(syn.Comment))
	cs["identifier"] = tcell.StyleDefault.Background(edBg).Foreground(syn.Function)
	cs["identifier.var"] = tcell.StyleDefault.Background(edBg).Foreground(syn.Variable)
	cs["identifier.class"] = maybeBold(tcell.StyleDefault.Background(edBg).Foreground(syn.Section))
	cs["constant"] = tcell.StyleDefault.Background(edBg).Foreground(syn.Constant)
	cs["constant.string"] = tcell.StyleDefault.Background(edBg).Foreground(syn.String)
	cs["constant.number"] = tcell.StyleDefault.Background(edBg).Foreground(syn.Number)
	cs["constant.bool"] = tcell.StyleDefault.Background(edBg).Foreground(syn.Boolean)
	cs["constant.specialChar"] = tcell.StyleDefault.Background(edBg).Foreground(syn.Operator)
	cs["statement"] = maybeBold(tcell.StyleDefault.Background(edBg).Foreground(syn.Keyword))
	cs["preproc"] = maybeBold(tcell.StyleDefault.Background(edBg).Foreground(syn.Directive))
	cs["type"] = tcell.StyleDefault.Background(edBg).Foreground(syn.Type)
	cs["type.keyword"] = maybeBold(tcell.StyleDefault.Background(edBg).Foreground(syn.Keyword))
	cs["special"] = tcell.StyleDefault.Background(edBg).Foreground(syn.Section)
	cs["symbol"] = tcell.StyleDefault.Background(edBg).Foreground(syn.Operator)
	cs["symbol.operator"] = tcell.StyleDefault.Background(edBg).Foreground(syn.Operator)
	cs["symbol.brackets"] = tcell.StyleDefault.Background(edBg).Foreground(edFg)
	cs["symbol.tag"] = tcell.StyleDefault.Background(edBg).Foreground(syn.Keyword)
	cs["underlined"] = tcell.StyleDefault.Background(edBg).Foreground(syn.Directive).Underline(true)
	cs["error"] = maybeBold(tcell.StyleDefault.Background(edBg).Foreground(syn.Error))
	cs["todo"] = maybeBold(tcell.StyleDefault.Background(edBg).Foreground(syn.Warning))
}

// Registry stores and manages available Configura themes.
type Registry struct {
	mu     sync.RWMutex
	themes map[string]*Theme
	order  []string
	active string
	ascii  bool
	opts   StyleOptions
}

// NewRegistry creates an empty theme Registry.
func NewRegistry() *Registry {
	return &Registry{
		themes: make(map[string]*Theme),
		opts:   StyleOptions{BoldEnabled: true, ItalicEnabled: true},
	}
}

// Register adds a theme to the registry.
func (r *Registry) Register(t *Theme) error {
	if t == nil || t.ID == "" {
		return errors.New("theme id cannot be empty")
	}
	id := strings.ToLower(strings.TrimSpace(t.ID))
	if t.Syntax.Keyword == 0 && !t.UseDefault {
		t.Syntax = defaultSyntaxFromPalette(t.Palette)
	}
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

// Options returns the current StyleOptions.
func (r *Registry) Options() StyleOptions {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.opts
}

// SetOptions updates StyleOptions.
func (r *Registry) SetOptions(opts StyleOptions) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.opts = opts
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
	Name:        "Configura Cyberpunk Neon",
	Description: "Deep navy surfaces with electric cyan, purple, and magenta accents",
	Variant:     "dark",
	Palette: Palette{
		BgPrimary:    hex("#090B16"),
		BgPanel:      hex("#101426"),
		BgPanelAlt:   hex("#141A2B"),
		BgActive:     hex("#1A2035"),
		BgSelection:  hex("#1E2947"),
		CursorLine:   hex("#12182E"),
		AccentCyan:   hex("#00F5FF"),
		AccentPurple: hex("#9D4EDD"),
		AccentMag:    hex("#FF2E88"),
		Success:      hex("#39FF88"),
		Warning:      hex("#FFD166"),
		Error:        hex("#FF4560"),
		Info:         hex("#00F5FF"),
		Hint:         hex("#77839B"),
		FgPrimary:    hex("#E6F1FF"),
		FgMuted:      hex("#77839B"),
		Border:       hex("#232B45"),
		BorderActive: hex("#00F5FF"),
		SearchMatch:  hex("#2A3B63"),
	},
	Syntax: SyntaxPalette{
		Keyword:   hex("#00F5FF"),
		Function:  hex("#C792EA"),
		Variable:  hex("#E6F1FF"),
		Constant:  hex("#00D9FF"),
		String:    hex("#39FF88"),
		Number:    hex("#FFD166"),
		Boolean:   hex("#FFD166"),
		Comment:   hex("#77839B"),
		Operator:  hex("#FF2E88"),
		Type:      hex("#9D4EDD"),
		Directive: hex("#00F5FF"),
		Section:   hex("#C792EA"),
		Error:     hex("#FF4560"),
		Warning:   hex("#FFD166"),
	},
}

// DefaultRegistry is the global Configura theme registry.
var DefaultRegistry = NewRegistry()

func init() {
	builtins := []*Theme{
		cyberpunkNeonTheme,
		{
			ID:          "tokyo-night",
			Name:        "Tokyo Night",
			Description: "Clean dark indigo palette inspired by Tokyo city lights",
			Variant:     "dark",
			Palette: Palette{
				BgPrimary:    hex("#1A1B26"),
				BgPanel:      hex("#16161E"),
				BgPanelAlt:   hex("#1F2335"),
				BgActive:     hex("#292E42"),
				BgSelection:  hex("#283457"),
				CursorLine:   hex("#202330"),
				AccentCyan:   hex("#7DCFFF"),
				AccentPurple: hex("#BB9AF7"),
				AccentMag:    hex("#F7768E"),
				Success:      hex("#9ECE6A"),
				Warning:      hex("#E0AF68"),
				Error:        hex("#F7768E"),
				FgPrimary:    hex("#C0CAF5"),
				FgMuted:      hex("#565F89"),
				Border:       hex("#292E42"),
				BorderActive: hex("#7DCFFF"),
				SearchMatch:  hex("#3D59A1"),
			},
		},
		{
			ID:          "dracula",
			Name:        "Dracula",
			Description: "High-contrast dark violet theme with vibrant pastels",
			Variant:     "dark",
			Palette: Palette{
				BgPrimary:    hex("#282A36"),
				BgPanel:      hex("#21222C"),
				BgPanelAlt:   hex("#2D303E"),
				BgActive:     hex("#343746"),
				BgSelection:  hex("#44475A"),
				CursorLine:   hex("#2F3240"),
				AccentCyan:   hex("#8BE9FD"),
				AccentPurple: hex("#BD93F9"),
				AccentMag:    hex("#FF79C6"),
				Success:      hex("#50FA7B"),
				Warning:      hex("#F1FA8C"),
				Error:        hex("#FF5555"),
				FgPrimary:    hex("#F8F8F2"),
				FgMuted:      hex("#6272A4"),
				Border:       hex("#44475A"),
				BorderActive: hex("#BD93F9"),
				SearchMatch:  hex("#44475A"),
			},
		},
		{
			ID:          "catppuccin-mocha",
			Name:        "Catppuccin Mocha",
			Description: "Soothing warm dark pastel theme",
			Variant:     "dark",
			Palette: Palette{
				BgPrimary:    hex("#1E1E2E"),
				BgPanel:      hex("#181825"),
				BgPanelAlt:   hex("#313244"),
				BgActive:     hex("#45475A"),
				BgSelection:  hex("#3B3E52"),
				CursorLine:   hex("#262637"),
				AccentCyan:   hex("#89DCEB"),
				AccentPurple: hex("#CBA6F7"),
				AccentMag:    hex("#F5C2E7"),
				Success:      hex("#A6E3A1"),
				Warning:      hex("#F9E2AF"),
				Error:        hex("#F38BA8"),
				FgPrimary:    hex("#CDD6F4"),
				FgMuted:      hex("#6C7086"),
				Border:       hex("#313244"),
				BorderActive: hex("#CBA6F7"),
				SearchMatch:  hex("#45475A"),
			},
		},
		{
			ID:          "nord",
			Name:        "Nord",
			Description: "Arctic, north-bluish clean palette",
			Variant:     "dark",
			Palette: Palette{
				BgPrimary:    hex("#2E3440"),
				BgPanel:      hex("#272C36"),
				BgPanelAlt:   hex("#3B4252"),
				BgActive:     hex("#434C5E"),
				BgSelection:  hex("#434C5E"),
				CursorLine:   hex("#353B49"),
				AccentCyan:   hex("#88C0D0"),
				AccentPurple: hex("#B48EAD"),
				AccentMag:    hex("#BF616A"),
				Success:      hex("#A3BE8C"),
				Warning:      hex("#EBCB8B"),
				Error:        hex("#BF616A"),
				FgPrimary:    hex("#ECEFF4"),
				FgMuted:      hex("#616E88"),
				Border:       hex("#434C5E"),
				BorderActive: hex("#88C0D0"),
				SearchMatch:  hex("#4C566A"),
			},
		},
		{
			ID:          "gruvbox-dark",
			Name:        "Gruvbox Dark",
			Description: "Retro groove warm earthy dark theme",
			Variant:     "dark",
			Palette: Palette{
				BgPrimary:    hex("#282828"),
				BgPanel:      hex("#1D2021"),
				BgPanelAlt:   hex("#3C3836"),
				BgActive:     hex("#504945"),
				BgSelection:  hex("#504945"),
				CursorLine:   hex("#32302F"),
				AccentCyan:   hex("#8EC07C"),
				AccentPurple: hex("#D3869B"),
				AccentMag:    hex("#FE8019"),
				Success:      hex("#B8BB26"),
				Warning:      hex("#FABD2F"),
				Error:        hex("#FB4934"),
				FgPrimary:    hex("#EBDBB2"),
				FgMuted:      hex("#928374"),
				Border:       hex("#504945"),
				BorderActive: hex("#FABD2F"),
				SearchMatch:  hex("#665C54"),
			},
		},
		{
			ID:          "monokai",
			Name:        "Monokai",
			Description: "Classic high-contrast dark syntax theme",
			Variant:     "dark",
			Palette: Palette{
				BgPrimary:    hex("#272822"),
				BgPanel:      hex("#1E1F1C"),
				BgPanelAlt:   hex("#3E3D32"),
				BgActive:     hex("#49483E"),
				BgSelection:  hex("#49483E"),
				CursorLine:   hex("#32332D"),
				AccentCyan:   hex("#66D9EF"),
				AccentPurple: hex("#AE81FF"),
				AccentMag:    hex("#F92672"),
				Success:      hex("#A6E22E"),
				Warning:      hex("#E6DB74"),
				Error:        hex("#F92672"),
				FgPrimary:    hex("#F8F8F2"),
				FgMuted:      hex("#75715E"),
				Border:       hex("#49483E"),
				BorderActive: hex("#66D9EF"),
				SearchMatch:  hex("#49483E"),
			},
		},
		{
			ID:          "solarized-dark",
			Name:        "Solarized Dark",
			Description: "Precision engineered low-glare dark theme",
			Variant:     "dark",
			Palette: Palette{
				BgPrimary:    hex("#002B36"),
				BgPanel:      hex("#073642"),
				BgPanelAlt:   hex("#0A4150"),
				BgActive:     hex("#115263"),
				BgSelection:  hex("#164E5C"),
				CursorLine:   hex("#073642"),
				AccentCyan:   hex("#2AA198"),
				AccentPurple: hex("#6C71C4"),
				AccentMag:    hex("#D33682"),
				Success:      hex("#859900"),
				Warning:      hex("#B58900"),
				Error:        hex("#DC322F"),
				FgPrimary:    hex("#EEE8D5"),
				FgMuted:      hex("#586E75"),
				Border:       hex("#0D4A59"),
				BorderActive: hex("#2AA198"),
				SearchMatch:  hex("#164E5C"),
			},
		},
		{
			ID:          "matrix-green",
			Name:        "Matrix",
			Description: "Obsidian terminal surfaces with phosphor-green highlights",
			Variant:     "dark",
			Palette: Palette{
				BgPrimary:    hex("#050A06"),
				BgPanel:      hex("#0A120C"),
				BgPanelAlt:   hex("#101C13"),
				BgActive:     hex("#16281A"),
				BgSelection:  hex("#1B3521"),
				CursorLine:   hex("#0D1810"),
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
				SearchMatch:  hex("#1F3D27"),
			},
		},
		{
			ID:          "minimal-dark",
			Name:        "Minimal Dark",
			Description: "Distraction-free high-contrast neutral dark theme",
			Variant:     "dark",
			Palette: Palette{
				BgPrimary:    hex("#0E0E10"),
				BgPanel:      hex("#141417"),
				BgPanelAlt:   hex("#1C1C21"),
				BgActive:     hex("#27272E"),
				BgSelection:  hex("#2E2E38"),
				CursorLine:   hex("#18181D"),
				AccentCyan:   hex("#7DD3FC"),
				AccentPurple: hex("#C4B5FD"),
				AccentMag:    hex("#F472B6"),
				Success:      hex("#86EFAC"),
				Warning:      hex("#FDE047"),
				Error:        hex("#FCA5A5"),
				FgPrimary:    hex("#F4F4F5"),
				FgMuted:      hex("#71717A"),
				Border:       hex("#27272A"),
				BorderActive: hex("#7DD3FC"),
				SearchMatch:  hex("#3F3F46"),
			},
		},
		{
			ID:          "midnight-purple",
			Name:        "Midnight Purple",
			Description: "Velvet midnight surfaces with neon violet and ice-blue accents",
			Variant:     "dark",
			Palette: Palette{
				BgPrimary:    hex("#0B0914"),
				BgPanel:      hex("#130F24"),
				BgPanelAlt:   hex("#1B1533"),
				BgActive:     hex("#251D44"),
				BgSelection:  hex("#2F2456"),
				CursorLine:   hex("#161129"),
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
				SearchMatch:  hex("#3A2B68"),
			},
		},
		{
			ID:          "classic-terminal",
			Name:        "Classic Terminal",
			Description: "Respects default terminal palette for limited-color environments",
			Variant:     "dark",
			UseDefault:  true,
		},
	}

	for _, t := range builtins {
		_ = DefaultRegistry.Register(t)
	}
}
