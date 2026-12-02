package layout

// PanelID identifies a focusable region in the Configura IDE shell.
type PanelID string

const (
	PanelEditor       PanelID = "editor"
	PanelExplorer     PanelID = "explorer"
	PanelIntelligence PanelID = "intelligence"
	PanelBottom       PanelID = "bottom"
)

// Region describes a rectangular screen area.
type Region struct {
	X, Y    int
	W, H    int
	Visible bool
}

// Contains reports whether screen coordinates (x, y) fall inside this Region.
func (r Region) Contains(x, y int) bool {
	return r.Visible && x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// Config holds user-configurable layout preferences.
type Config struct {
	ShowTopBar        bool
	ShowExplorer      bool
	ShowIntelligence  bool
	ShowBottomPanel   bool
	ExplorerWidth     int
	IntelligenceWidth int
	BottomHeight      int
	Focus             PanelID
}

// DefaultConfig returns the default Configura IDE layout configuration.
func DefaultConfig() Config {
	return Config{
		ShowTopBar:        true,
		ShowExplorer:      true,
		ShowIntelligence:  true,
		ShowBottomPanel:   false,
		ExplorerWidth:     24,
		IntelligenceWidth: 30,
		BottomHeight:      7,
		Focus:             PanelEditor,
	}
}

// ApplyPreset returns a Config configured for a named layout preset.
func ApplyPreset(preset string, cur Config) Config {
	switch preset {
	case "ide", "default", "reset":
		c := DefaultConfig()
		c.ShowBottomPanel = true
		return c
	case "focus":
		cur.ShowTopBar = true
		cur.ShowExplorer = false
		cur.ShowIntelligence = false
		cur.ShowBottomPanel = false
		cur.Focus = PanelEditor
		return cur
	case "zen":
		cur.ShowTopBar = false
		cur.ShowExplorer = false
		cur.ShowIntelligence = false
		cur.ShowBottomPanel = false
		cur.Focus = PanelEditor
		return cur
	case "compact":
		cur.ShowTopBar = true
		cur.ShowExplorer = true
		cur.ShowIntelligence = false
		cur.ShowBottomPanel = false
		return cur
	default:
		return cur
	}
}

// Layout holds the computed screen regions for all IDE shell components.
type Layout struct {
	TopBar       Region
	TabBar       Region
	Explorer     Region
	Editor       Region
	Intelligence Region
	Bottom       Region
	InfoBar      Region
}

const (
	minEditorWidth  = 32
	minEditorHeight = 6
)

// Compute calculates non-overlapping responsive regions for the given terminal dimensions.
func Compute(screenW, screenH, tabBarH, infoBarH int, cfg Config) Layout {
	var l Layout
	if screenW <= 0 || screenH <= 0 {
		return l
	}

	curY := 0
	remH := screenH

	// InfoBar at the bottom
	if infoBarH > 0 && remH > infoBarH {
		l.InfoBar = Region{X: 0, Y: screenH - infoBarH, W: screenW, H: infoBarH, Visible: true}
		remH -= infoBarH
	}

	// TopBar at Y=0 (collapse on very short terminals)
	if cfg.ShowTopBar && remH >= minEditorHeight+tabBarH+2 {
		l.TopBar = Region{X: 0, Y: curY, W: screenW, H: 1, Visible: true}
		curY++
		remH--
	}

	// TabBar below TopBar
	if tabBarH > 0 && remH > tabBarH {
		l.TabBar = Region{X: 0, Y: curY, W: screenW, H: tabBarH, Visible: true}
		curY += tabBarH
		remH -= tabBarH
	}

	// BottomPanel above InfoBar
	if cfg.ShowBottomPanel && cfg.BottomHeight > 0 {
		bh := cfg.BottomHeight
		if remH-bh >= minEditorHeight {
			l.Bottom = Region{
				X:       0,
				Y:       curY + remH - bh,
				W:       screenW,
				H:       bh,
				Visible: true,
			}
			remH -= bh
		}
	}

	// Horizontal split: Explorer | Editor | Intelligence
	edX := 0
	edW := screenW

	// Right Intelligence Sidebar (collapsed first on narrow terminals)
	if cfg.ShowIntelligence && cfg.IntelligenceWidth > 0 {
		iw := cfg.IntelligenceWidth
		if edW-iw >= minEditorWidth+16 {
			l.Intelligence = Region{
				X:       screenW - iw,
				Y:       curY,
				W:       iw,
				H:       remH,
				Visible: true,
			}
			edW -= iw
		}
	}

	// Left Project Explorer
	if cfg.ShowExplorer && cfg.ExplorerWidth > 0 {
		ew := cfg.ExplorerWidth
		if edW-ew >= minEditorWidth {
			l.Explorer = Region{
				X:       0,
				Y:       curY,
				W:       ew,
				H:       remH,
				Visible: true,
			}
			edX += ew
			edW -= ew
		}
	}

	l.Editor = Region{
		X:       edX,
		Y:       curY,
		W:       edW,
		H:       remH,
		Visible: edW > 0 && remH > 0,
	}

	return l
}
