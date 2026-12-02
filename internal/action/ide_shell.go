package action

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/config"
	"github.com/micro-editor/micro/v2/internal/configura/docs"
	"github.com/micro-editor/micro/v2/internal/configura/explorer"
	"github.com/micro-editor/micro/v2/internal/configura/layout"
	"github.com/micro-editor/micro/v2/internal/configura/theme"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/micro-editor/tcell/v2"
)

// IDEShellState coordinates Configura's cyberpunk IDE chrome, panels, and explorer.
type IDEShellState struct {
	Config             layout.Config
	Layout             layout.Layout
	Explorer           *explorer.Tree
	DocTree            *explorer.Tree
	IntelTab           int // 0: Completion, 1: Docs, 2: Profile
	BottomTab          int // 0: Output, 1: Problems, 2: Logs
	bottomDiagSelected int

	intelDocListY   int
	intelDocSearchY int
	docSearchMode   bool

	outputMu    sync.Mutex
	outputLines []string

	// Inline prompt state for Explorer file operations
	promptMode  string // "", "newfile", "newdir", "rename", "delete", "filter"
	promptInput string
}

// IDEShell is the global Configura IDE shell instance.
var IDEShell = NewIDEShell()

// NewIDEShell creates an initialized IDEShellState.
func NewIDEShell() *IDEShellState {
	s := &IDEShellState{
		Config:   layout.DefaultConfig(),
		Explorer: explorer.NewTree("."),
		DocTree:  explorer.NewTree("/usr/share/doc"),
	}
	s.Log("Configura IDE initialized [theme: " + theme.DefaultRegistry.Active().ID + "]")
	return s
}

// SyncSettings synchronizes IDEShell configuration from Micro's global settings.
func (s *IDEShellState) SyncSettings() {
	if config.ConfigDir != "" {
		themeDir := filepath.Join(config.ConfigDir, "themes")
		if entries, err := os.ReadDir(themeDir); err == nil {
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".toml") {
					_, _ = theme.ImportThemeFile(theme.DefaultRegistry, filepath.Join(themeDir, e.Name()))
				}
			}
		}
	}
	if v, ok := config.GetGlobalOption("configura.theme").(string); ok && v != "" {
		if th, err := theme.DefaultRegistry.SetActive(v); err == nil {
			applyThemeEverywhere(th)
		}
	}
	if v, ok := config.GetGlobalOption("configura.ascii").(bool); ok {
		theme.DefaultRegistry.SetASCII(v)
	}
	if v, ok := config.GetGlobalOption("configura.topbar").(bool); ok {
		s.Config.ShowTopBar = v
	}
	if v, ok := config.GetGlobalOption("configura.explorer").(bool); ok {
		s.Config.ShowExplorer = v
	}
	if v, ok := config.GetGlobalOption("configura.sidebar").(bool); ok {
		s.Config.ShowIntelligence = v
	}
	if v, ok := config.GetGlobalOption("configura.bottompanel").(bool); ok {
		s.Config.ShowBottomPanel = v
	}
}

// Log appends a timestamped message to the IDE Output panel.
func (s *IDEShellState) Log(msg string) {
	ts := time.Now().Format("15:04:05")
	s.outputMu.Lock()
	s.outputLines = append(s.outputLines, fmt.Sprintf("[%s] %s", ts, msg))
	if len(s.outputLines) > 200 {
		s.outputLines = s.outputLines[len(s.outputLines)-200:]
	}
	s.outputMu.Unlock()
}

// ComputeLayout calculates responsive panel regions for the current screen size.
func (s *IDEShellState) ComputeLayout(screenW, screenH, tabBarH, infoBarH int) layout.Layout {
	s.Layout = layout.Compute(screenW, screenH, tabBarH, infoBarH, s.Config)
	return s.Layout
}

// Display renders the TopBar, Project Explorer, Intelligence Sidebar, and Bottom Panel.
func (s *IDEShellState) Display() {
	if screen.Screen == nil {
		return
	}
	th := theme.DefaultRegistry.Active()
	gl := theme.DefaultRegistry.Glyphs()

	if s.Layout.TopBar.Visible {
		s.drawTopBar(s.Layout.TopBar, th, gl)
	}
	if s.Layout.Explorer.Visible {
		s.drawExplorer(s.Layout.Explorer, th, gl)
	}
	if s.Layout.Intelligence.Visible {
		s.drawIntelligence(s.Layout.Intelligence, th, gl)
	}
	if s.Layout.Bottom.Visible {
		s.drawBottom(s.Layout.Bottom, th, gl)
	}
}

func (s *IDEShellState) drawTopBar(r layout.Region, th *theme.Theme, gl theme.GlyphSet) {
	headerSt := th.StyleHeader()
	fillRect(r.X, r.Y, r.W, 1, ' ', headerSt)

	proj := "."
	if s.Explorer != nil && s.Explorer.RootPath != "" {
		proj = filepath.Base(s.Explorer.RootPath)
	}
	prof := "auto"
	if Tabs != nil && len(Tabs.List) > 0 && MainTab().CurPane() != nil && MainTab().CurPane().Buf != nil {
		prof = MainTab().CurPane().Buf.ProfileDisplay()
	}

	left := fmt.Sprintf(" CONFIGURA %s PROJECT: %s", gl.Brand, proj)
	right := fmt.Sprintf("[%s] [%s] [F6:Prof F8:Tree F9:Intel F11:Docs] ", prof, th.ID)
	if NavController.PrefixActive {
		right = "[" + NavController.StatusBanner() + "] "
	} else if NavController.IsNoVNCEnabled() {
		p := NavController.PrefixLabel()
		right = fmt.Sprintf("[%s] [%s] [%s p:Palette %s e:Tree %s i:Intel %s ?:Keys] ", prof, th.ID, p, p, p, p)
	}

	drawClippedText(r.X, r.Y, r.W, left, headerSt)
	if r.W > len(left)+len(right)+2 {
		drawClippedText(r.X+r.W-len(right), r.Y, len(right), right, th.StyleCyan().Bold(true))
	}
}

func (s *IDEShellState) drawExplorer(r layout.Region, th *theme.Theme, gl theme.GlyphSet) {
	focused := s.Config.Focus == layout.PanelExplorer
	panelSt := th.StylePanel()
	borderSt := th.StyleBorder(focused)

	fillRect(r.X, r.Y, r.W, r.H, ' ', panelSt)
	// Right border separating explorer from editor
	for y := r.Y; y < r.Y+r.H; y++ {
		screen.SetContent(r.X+r.W-1, y, gl.BorderV, nil, borderSt)
	}

	innerW := r.W - 1
	if innerW <= 2 || r.H < 2 {
		return
	}

	// Header
	headerText := " EXPLORER"
	if focused {
		headerText = " " + gl.ActiveDot + " EXPLORER"
	}
	fillRect(r.X, r.Y, innerW, 1, ' ', th.StylePanelAlt())
	drawClippedText(r.X, r.Y, innerW, headerText, th.StyleHeader())

	if s.Explorer == nil {
		return
	}

	nodes := s.Explorer.VisibleNodes()
	listTop := r.Y + 1
	footerRows := 1
	if s.promptMode != "" {
		footerRows = 2
	}
	listH := r.H - 1 - footerRows
	if listH < 1 {
		listH = 1
	}

	if s.Explorer.Selected >= len(nodes) {
		s.Explorer.Selected = len(nodes) - 1
	}
	if s.Explorer.Selected < 0 {
		s.Explorer.Selected = 0
	}
	if s.Explorer.Selected < s.Explorer.Scroll {
		s.Explorer.Scroll = s.Explorer.Selected
	} else if s.Explorer.Selected >= s.Explorer.Scroll+listH {
		s.Explorer.Scroll = s.Explorer.Selected - listH + 1
	}

	if len(nodes) == 0 {
		drawClippedText(r.X+1, listTop, innerW-1, "(empty)", th.StyleMuted())
	} else {
		for row := 0; row < listH; row++ {
			idx := s.Explorer.Scroll + row
			if idx >= len(nodes) {
				break
			}
			n := nodes[idx]
			y := listTop + row
			indent := strings.Repeat(" ", (n.Depth-1)*2)
			icon := gl.File
			if n.IsDir {
				if n.Expanded {
					icon = gl.FolderOpen
				} else {
					icon = gl.FolderClose
				}
			}
			mod := ""
			if !n.IsDir && isPathModified(n.Path) {
				mod = " " + gl.Modified
			}
			line := fmt.Sprintf(" %s%s %s%s", indent, icon, n.Name, mod)
			st := panelSt
			if n.IsDir {
				st = th.StylePurple()
			}
			if idx == s.Explorer.Selected {
				st = th.StyleSelection()
				fillRect(r.X, y, innerW, 1, ' ', st)
			}
			drawClippedText(r.X, y, innerW, line, st)
		}
	}

	// Prompt or hints footer
	if s.promptMode != "" && r.H >= 3 {
		py := r.Y + r.H - 2
		fillRect(r.X, py, innerW, 1, ' ', th.StylePanelAlt())
		label := s.promptLabel()
		drawClippedText(r.X+1, py, innerW-1, label+s.promptInput+"_", th.StyleWarning())
	}
	fy := r.Y + r.H - 1
	fillRect(r.X, fy, innerW, 1, ' ', th.StylePanelAlt())
	hint := " Enter:Open a:New d:Del /:Find"
	if s.Explorer.Filter != "" {
		hint = " Filter:" + s.Explorer.Filter
	}
	drawClippedText(r.X, fy, innerW, hint, th.StyleMuted())
}

func (s *IDEShellState) promptLabel() string {
	switch s.promptMode {
	case "newfile":
		return "New file: "
	case "newdir":
		return "New dir: "
	case "rename":
		return "Rename: "
	case "delete":
		return "Delete (y/n)? "
	case "filter":
		return "Filter: "
	default:
		return ""
	}
}

func isPathModified(path string) bool {
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	for _, b := range buffer.OpenBuffers {
		if b.AbsPath == abs && b.Modified() {
			return true
		}
	}
	return false
}

func (s *IDEShellState) drawIntelligence(r layout.Region, th *theme.Theme, gl theme.GlyphSet) {
	focused := s.Config.Focus == layout.PanelIntelligence
	panelSt := th.StylePanel()
	borderSt := th.StyleBorder(focused)

	fillRect(r.X, r.Y, r.W, r.H, ' ', panelSt)
	for y := r.Y; y < r.Y+r.H; y++ {
		screen.SetContent(r.X, y, gl.BorderV, nil, borderSt)
	}

	ix := r.X + 1
	iw := r.W - 1
	if iw <= 2 || r.H < 3 {
		return
	}

	// Header + Tabs
	fillRect(ix, r.Y, iw, 1, ' ', th.StylePanelAlt())
	title := " INTELLIGENCE"
	if focused {
		title = " " + gl.ActiveDot + " INTELLIGENCE"
	}
	drawClippedText(ix, r.Y, iw, title, th.StyleHeader())

	tabLabels := []string{"COMP", "DOCS", "PROF"}
	tx := ix + 1
	fillRect(ix, r.Y+1, iw, 1, ' ', panelSt)
	for i, lbl := range tabLabels {
		st := th.StyleInactiveTab()
		if i == s.IntelTab {
			st = th.StyleActiveTab()
		}
		tag := " " + lbl + " "
		if tx+len(tag) <= ix+iw {
			drawClippedText(tx, r.Y+1, iw-(tx-ix), tag, st)
			tx += len(tag) + 1
		}
	}

	bodyY := r.Y + 2
	bodyH := r.H - 3
	if bodyH < 1 {
		return
	}

	var curBuf *buffer.Buffer
	if Tabs != nil && len(Tabs.List) > 0 && MainTab().CurPane() != nil {
		curBuf = MainTab().CurPane().Buf
	}

	if curBuf == nil {
		drawClippedText(ix+1, bodyY, iw-2, "No active buffer", th.StyleMuted())
		return
	}

	switch s.IntelTab {
	case 0: // Completion preview
		_, res := curBuf.CompleteAtCursor()
		if len(res.Items) == 0 {
			drawClippedText(ix+1, bodyY, iw-2, "No completions at cursor", th.StyleMuted())
			drawClippedText(ix+1, bodyY+1, iw-2, "F5/Ctrl+Space: Complete", th.StyleCyan())
			if bodyH >= 4 {
				drawClippedText(ix+1, bodyY+3, iw-2, "Alt-h/l:Tab  Alt-i:Focus", th.StyleMuted())
			}
		} else {
			for row := 0; row < bodyH && row < len(res.Items); row++ {
				it := res.Items[row]
				line := fmt.Sprintf("%s %s", gl.ArrowRight, it.Label)
				drawClippedText(ix+1, bodyY+row, iw-2, line, th.StyleCyan())
			}
		}
	case 1: // Full /usr/share/doc directory tree browser with live search
		if s.DocTree == nil || s.DocTree.Root == nil {
			drawClippedText(ix+1, bodyY, iw-2, "/usr/share/doc unavailable", th.StyleMuted())
			return
		}
		nodes := s.DocTree.VisibleNodes()
		drawClippedText(ix+1, bodyY, iw-2, fmt.Sprintf("/usr/share/doc (%d)", len(nodes)), th.StylePurple())

		s.intelDocSearchY = bodyY + 1
		if bodyH >= 3 {
			fillRect(ix, s.intelDocSearchY, iw, 1, ' ', th.StylePanelAlt())
			prefix := "/: "
			if s.docSearchMode {
				prefix = "Search: "
			}
			drawClippedText(ix+1, s.intelDocSearchY, iw-2, prefix+s.DocTree.Filter+"_", th.StyleCyan())
		}

		s.intelDocListY = bodyY + 2
		listH := bodyH - 2
		if listH < 1 {
			listH = 1
		}
		if s.DocTree.Selected >= len(nodes) {
			s.DocTree.Selected = len(nodes) - 1
		}
		if s.DocTree.Selected < 0 {
			s.DocTree.Selected = 0
		}
		if s.DocTree.Selected < s.DocTree.Scroll {
			s.DocTree.Scroll = s.DocTree.Selected
		} else if s.DocTree.Selected >= s.DocTree.Scroll+listH {
			s.DocTree.Scroll = s.DocTree.Selected - listH + 1
		}
		if s.DocTree.Scroll < 0 {
			s.DocTree.Scroll = 0
		}

		if len(nodes) == 0 {
			drawClippedText(ix+1, s.intelDocListY, iw-2, "(empty)", th.StyleMuted())
		}
		for i := 0; i < listH && s.DocTree.Scroll+i < len(nodes); i++ {
			idx := s.DocTree.Scroll + i
			n := nodes[idx]
			indent := strings.Repeat(" ", (n.Depth-1)*2)
			icon := gl.File
			st := panelSt
			if n.IsDir {
				st = th.StyleCyan()
				if n.Expanded {
					icon = gl.FolderOpen
				} else {
					icon = gl.FolderClose
				}
			}
			if idx == s.DocTree.Selected {
				st = th.StyleSelection()
				fillRect(ix, s.intelDocListY+i, iw, 1, ' ', st)
			}
			drawClippedText(ix+1, s.intelDocListY+i, iw-2, fmt.Sprintf("%s%s %s", indent, icon, n.Name), st)
		}
	case 2: // Profile info
		p := curBuf.ActiveProfile()
		drawClippedText(ix+1, bodyY, iw-2, "State: "+curBuf.ProfileDisplay(), th.StyleCyan())
		if p != nil {
			if bodyH >= 2 {
				drawClippedText(ix+1, bodyY+1, iw-2, "Name:  "+p.Name, panelSt)
			}
			if bodyH >= 3 {
				drawClippedText(ix+1, bodyY+2, iw-2, "Cat:   "+string(p.Category), th.StylePurple())
			}
			if bodyH >= 4 {
				drawClippedText(ix+1, bodyY+3, iw-2, p.Description, th.StyleMuted())
			}
		} else {
			if bodyH >= 2 {
				drawClippedText(ix+1, bodyY+1, iw-2, "Press F6 to pick profile", th.StyleMuted())
			}
		}
	}

	fy := r.Y + r.H - 1
	fillRect(ix, fy, iw, 1, ' ', th.StylePanelAlt())
	drawClippedText(ix+1, fy, iw-2, "F6:Profile F5:Complete", th.StyleMuted())
}

func (s *IDEShellState) drawBottom(r layout.Region, th *theme.Theme, gl theme.GlyphSet) {
	focused := s.Config.Focus == layout.PanelBottom
	panelSt := th.StylePanel()
	borderSt := th.StyleBorder(focused)

	fillRect(r.X, r.Y, r.W, r.H, ' ', panelSt)
	for x := r.X; x < r.X+r.W; x++ {
		screen.SetContent(x, r.Y, gl.BorderH, nil, borderSt)
	}
	if r.H < 3 {
		return
	}

	// Tab strip
	fillRect(r.X, r.Y+1, r.W, 1, ' ', th.StylePanelAlt())
	tabs := []string{"OUTPUT", "PROBLEMS", "LOGS"}
	tx := r.X + 1
	for i, lbl := range tabs {
		st := th.StyleInactiveTab()
		if i == s.BottomTab {
			st = th.StyleActiveTab()
		}
		tag := " " + lbl + " "
		if tx+len(tag) < r.X+r.W {
			drawClippedText(tx, r.Y+1, r.W-(tx-r.X), tag, st)
			tx += len(tag) + 1
		}
	}

	bodyY := r.Y + 2
	bodyH := r.H - 2
	switch s.BottomTab {
	case 0, 2:
		s.outputMu.Lock()
		linesCopy := append([]string(nil), s.outputLines...)
		s.outputMu.Unlock()
		start := 0
		if len(linesCopy) > bodyH {
			start = len(linesCopy) - bodyH
		}
		for i := 0; i < bodyH && start+i < len(linesCopy); i++ {
			drawClippedText(r.X+1, bodyY+i, r.W-2, linesCopy[start+i], panelSt)
		}
	case 1:
		var curBuf *buffer.Buffer
		if Tabs != nil && len(Tabs.List) > 0 && MainTab().CurPane() != nil {
			curBuf = MainTab().CurPane().Buf
		}
		if curBuf == nil {
			drawClippedText(r.X+1, bodyY, r.W-2, "No active buffer", th.StyleMuted())
			return
		}
		diags := curBuf.Diagnostics()
		if len(diags) == 0 {
			drawClippedText(ixOrX(r.X)+1, bodyY, r.W-2, gl.Success+" No problems detected in "+curBuf.ProfileDisplay(), th.StyleSuccess())
			return
		}
		for i := 0; i < bodyH && i < len(diags); i++ {
			d := diags[i]
			st := th.StyleWarning()
			if d.Severity == 0 {
				st = th.StyleError()
			}
			if focused && i == s.bottomDiagSelected {
				st = th.StyleSelection()
				fillRect(r.X+1, bodyY+i, r.W-2, 1, ' ', st)
			}
			line := fmt.Sprintf("[%s] L%d:%d %s (%s)", d.Severity.Tag(), d.Line+1, d.Column+1, d.Message, d.Code)
			drawClippedText(r.X+1, bodyY+i, r.W-2, line, st)
		}
	}
}

func ixOrX(x int) int { return x }

func fillRect(x, y, w, h int, ch rune, st tcell.Style) {
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			screen.SetContent(x+dx, y+dy, ch, nil, st)
		}
	}
}

// HandleEvent processes keyboard/mouse events directed at IDE panels.
// Returns true if the event was consumed.
func (s *IDEShellState) HandleEvent(event tcell.Event) bool {
	if mouse, ok := event.(*tcell.EventMouse); ok {
		mx, my := mouse.Position()
		btns := mouse.Buttons()

		// Handle mouse wheel scrolling over IDE sidebars
		if btns == tcell.WheelUp || btns == tcell.WheelDown {
			delta := -1
			if btns == tcell.WheelDown {
				delta = 1
			}
			if s.Layout.Explorer.Contains(mx, my) && s.Explorer != nil {
				nodes := s.Explorer.VisibleNodes()
				if len(nodes) > 0 {
					s.Explorer.Selected += delta
					if s.Explorer.Selected < 0 {
						s.Explorer.Selected = 0
					} else if s.Explorer.Selected >= len(nodes) {
						s.Explorer.Selected = len(nodes) - 1
					}
				}
				return true
			}
			if s.Layout.Intelligence.Contains(mx, my) && s.IntelTab == 1 && s.DocTree != nil {
				nodes := s.DocTree.VisibleNodes()
				if len(nodes) > 0 {
					s.DocTree.Selected += delta
					if s.DocTree.Selected < 0 {
						s.DocTree.Selected = 0
					} else if s.DocTree.Selected >= len(nodes) {
						s.DocTree.Selected = len(nodes) - 1
					}
				}
				return true
			}
		}

		if btns == tcell.Button1 {
			if s.Layout.Explorer.Contains(mx, my) {
				s.Config.Focus = layout.PanelExplorer
				row := my - (s.Layout.Explorer.Y + 1)
				if row >= 0 && s.Explorer != nil {
					idx := s.Explorer.Scroll + row
					if idx < len(s.Explorer.VisibleNodes()) {
						if s.Explorer.Selected == idx {
							s.activateExplorerNode(idx)
						} else {
							s.Explorer.Selected = idx
						}
					}
				}
				return true
			}
			if s.Layout.Intelligence.Contains(mx, my) {
				s.Config.Focus = layout.PanelIntelligence
				if my == s.Layout.Intelligence.Y+1 {
					relX := mx - (s.Layout.Intelligence.X + 2)
					switch {
					case relX >= 0 && relX < 6:
						s.IntelTab = 0
					case relX >= 7 && relX < 13:
						s.IntelTab = 1
					case relX >= 14 && relX < 20:
						s.IntelTab = 2
					}
				} else if s.IntelTab == 1 && s.DocTree != nil {
					if s.intelDocSearchY > 0 && my == s.intelDocSearchY {
						s.docSearchMode = true
						return true
					}
					if s.intelDocListY > 0 && my >= s.intelDocListY && my < s.Layout.Intelligence.Y+s.Layout.Intelligence.H-1 {
						s.docSearchMode = false
						idx := s.DocTree.Scroll + (my - s.intelDocListY)
						nodes := s.DocTree.VisibleNodes()
						if idx >= 0 && idx < len(nodes) {
							if s.DocTree.Selected == idx {
								s.activateDocTreeNode(idx)
							} else {
								s.DocTree.Selected = idx
							}
						}
					}
				}
				return true
			}
			if s.Layout.Bottom.Contains(mx, my) {
				s.Config.Focus = layout.PanelBottom
				return true
			}
			if s.Layout.Editor.Contains(mx, my) {
				s.Config.Focus = layout.PanelEditor
				return false
			}
		}
	}

	if s.Config.Focus == layout.PanelEditor {
		return false
	}

	ke, ok := event.(*tcell.EventKey)
	if !ok {
		return false
	}

	if s.handleGlobalPanelShortcut(ke) {
		return true
	}

	switch s.Config.Focus {
	case layout.PanelExplorer:
		return s.handleExplorerKey(ke)
	case layout.PanelIntelligence:
		return s.handleSidebarKey(ke, &s.IntelTab, 3)
	case layout.PanelBottom:
		return s.handleSidebarKey(ke, &s.BottomTab, 3)
	}
	return false
}

func (s *IDEShellState) handleGlobalPanelShortcut(ke *tcell.EventKey) bool {
	if s.promptMode != "" || (s.Config.Focus == layout.PanelIntelligence && s.IntelTab == 1 && s.docSearchMode) {
		return false
	}
	curPane := (*BufPane)(nil)
	if Tabs != nil && len(Tabs.List) > 0 {
		curPane = MainTab().CurPane()
	}
	switch ke.Key() {
	case tcell.KeyCtrlBackslash:
		return s.focusExplorer()
	case tcell.KeyCtrlRightSq:
		return s.focusIntelligence()
	case tcell.KeyCtrlCarat:
		return s.setIntelligenceTab(s.IntelTab + 1)
	case tcell.KeyF8:
		if curPane != nil {
			return curPane.ToggleExplorer()
		}
	case tcell.KeyF9:
		if curPane != nil {
			return curPane.ToggleIntelligence()
		}
	case tcell.KeyF11:
		if curPane != nil {
			return curPane.OpenDocsExplorer()
		}
	case tcell.KeyF12:
		if curPane != nil {
			return curPane.ToggleBottomPanel()
		}
	case tcell.KeyF6:
		if curPane != nil {
			return curPane.OpenProfileSelector()
		}
	case tcell.KeyRune:
		if ke.Modifiers()&tcell.ModAlt != 0 && curPane != nil {
			switch ke.Rune() {
			case 't':
				return curPane.FocusExplorer()
			case 'T':
				return curPane.ToggleExplorer()
			case 'i':
				return curPane.FocusIntelligence()
			case 'I':
				return curPane.ToggleIntelligence()
			case 'l':
				return curPane.NextIntelligenceTab()
			case 'h':
				return curPane.PrevIntelligenceTab()
			case '1':
				return curPane.IntelTabComp()
			case '2':
				return curPane.IntelTabDocs()
			case '3':
				return curPane.IntelTabProf()
			case 'd':
				return curPane.OpenDocsExplorer()
			case 'r':
				return curPane.OpenProfileSelector()
			case 'o':
				return curPane.ToggleBottomPanel()
			}
		}
	}
	return false
}

func (s *IDEShellState) handleSidebarKey(ke *tcell.EventKey, tab *int, count int) bool {
	if s.Config.Focus == layout.PanelIntelligence && s.IntelTab == 1 && s.docSearchMode && s.DocTree != nil {
		switch ke.Key() {
		case tcell.KeyEsc:
			s.docSearchMode = false
			s.DocTree.Filter = ""
			s.DocTree.Selected = 0
			return true
		case tcell.KeyUp:
			if s.DocTree.Selected > 0 {
				s.DocTree.Selected--
			}
			return true
		case tcell.KeyDown:
			nodes := s.DocTree.VisibleNodes()
			if s.DocTree.Selected < len(nodes)-1 {
				s.DocTree.Selected++
			}
			return true
		case tcell.KeyEnter:
			s.docSearchMode = false
			s.activateDocTreeNode(s.DocTree.Selected)
			return true
		case tcell.KeyBackspace, tcell.KeyBackspace2:
			if len(s.DocTree.Filter) > 0 {
				r := []rune(s.DocTree.Filter)
				s.DocTree.Filter = string(r[:len(r)-1])
				s.DocTree.Selected = 0
			}
			return true
		case tcell.KeyRune:
			s.DocTree.Filter += string(ke.Rune())
			s.DocTree.Selected = 0
			return true
		}
		return true
	}

	switch ke.Key() {
	case tcell.KeyEsc, tcell.KeyTab:
		s.Config.Focus = layout.PanelEditor
		return true
	case tcell.KeyLeft:
		*tab = (*tab - 1 + count) % count
		return true
	case tcell.KeyRight:
		*tab = (*tab + 1) % count
		return true
	case tcell.KeyUp:
		if s.Config.Focus == layout.PanelIntelligence && s.IntelTab == 1 && s.DocTree != nil {
			if s.DocTree.Selected > 0 {
				s.DocTree.Selected--
			}
		} else if s.Config.Focus == layout.PanelBottom && s.BottomTab == 1 && s.bottomDiagSelected > 0 {
			s.bottomDiagSelected--
		}
		return true
	case tcell.KeyDown:
		if s.Config.Focus == layout.PanelIntelligence && s.IntelTab == 1 && s.DocTree != nil {
			nodes := s.DocTree.VisibleNodes()
			if s.DocTree.Selected < len(nodes)-1 {
				s.DocTree.Selected++
			}
		} else if s.Config.Focus == layout.PanelBottom && s.BottomTab == 1 {
			if Tabs != nil && len(Tabs.List) > 0 && MainTab().CurPane() != nil && MainTab().CurPane().Buf != nil {
				diags := MainTab().CurPane().Buf.Diagnostics()
				if s.bottomDiagSelected < len(diags)-1 {
					s.bottomDiagSelected++
				}
			}
		}
		return true
	case tcell.KeyEnter:
		if s.Config.Focus == layout.PanelIntelligence && s.IntelTab == 1 && s.DocTree != nil {
			s.activateDocTreeNode(s.DocTree.Selected)
		} else if s.Config.Focus == layout.PanelBottom && s.BottomTab == 1 {
			s.jumpToSelectedBottomProblem()
		}
		return true
	case tcell.KeyRune:
		switch ke.Rune() {
		case '1':
			*tab = 0
		case '2':
			if count > 1 {
				*tab = 1
			}
		case '3':
			if count > 2 {
				*tab = 2
			}
		case ']':
			*tab = (*tab + 1) % count
		case '[':
			*tab = (*tab - 1 + count) % count
		case 'j':
			if s.Config.Focus == layout.PanelIntelligence && s.IntelTab == 1 && s.DocTree != nil {
				nodes := s.DocTree.VisibleNodes()
				if s.DocTree.Selected < len(nodes)-1 {
					s.DocTree.Selected++
				}
			} else if s.Config.Focus == layout.PanelBottom && s.BottomTab == 1 {
				if Tabs != nil && len(Tabs.List) > 0 && MainTab().CurPane() != nil && MainTab().CurPane().Buf != nil {
					diags := MainTab().CurPane().Buf.Diagnostics()
					if s.bottomDiagSelected < len(diags)-1 {
						s.bottomDiagSelected++
					}
				}
			}
		case 'k':
			if s.Config.Focus == layout.PanelIntelligence && s.IntelTab == 1 && s.DocTree != nil {
				if s.DocTree.Selected > 0 {
					s.DocTree.Selected--
				}
			} else if s.Config.Focus == layout.PanelBottom && s.BottomTab == 1 && s.bottomDiagSelected > 0 {
				s.bottomDiagSelected--
			}
		case '/':
			if s.Config.Focus == layout.PanelIntelligence && s.IntelTab == 1 {
				s.docSearchMode = true
			}
		}
		return true
	}
	return true
}

func (s *IDEShellState) jumpToSelectedBottomProblem() {
	if Tabs == nil || len(Tabs.List) == 0 || MainTab().CurPane() == nil || MainTab().CurPane().Buf == nil {
		return
	}
	pane := MainTab().CurPane()
	diags := pane.Buf.Diagnostics()
	if s.bottomDiagSelected < 0 || s.bottomDiagSelected >= len(diags) {
		return
	}
	d := diags[s.bottomDiagSelected]
	pane.Cursor.GotoLoc(buffer.Loc{X: d.Column, Y: d.Line})
	pane.Relocate()
	NavController.SetFocus(FocusEditor)
}

func (s *IDEShellState) activateDocTreeNode(idx int) {
	if s.DocTree == nil {
		return
	}
	nodes := s.DocTree.VisibleNodes()
	if idx < 0 || idx >= len(nodes) {
		return
	}
	n := nodes[idx]
	if n.IsDir {
		_ = s.DocTree.ToggleExpand(idx)
		if n.Expanded && s.DocTree.Filter != "" {
			s.DocTree.Filter = ""
			for i, vn := range s.DocTree.VisibleNodes() {
				if vn == n {
					s.DocTree.Selected = i
					break
				}
			}
		}
		return
	}
	if Tabs == nil || len(Tabs.List) == 0 || MainTab().CurPane() == nil {
		return
	}
	pkgName := filepath.Base(filepath.Dir(n.Path))
	if rel, err := filepath.Rel(s.DocTree.RootPath, n.Path); err == nil {
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if len(parts) > 0 {
			pkgName = parts[0]
		}
	}
	entry := docs.DocEntry{
		Package:    pkgName,
		Title:      n.Name,
		Path:       n.Path,
		Root:       s.DocTree.RootPath,
		Compressed: strings.HasSuffix(strings.ToLower(n.Name), ".gz"),
		IsExample:  true,
		Format:     docs.FormatExample,
	}
	DocWorkspace.OpenDocTab(MainTab().CurPane(), entry, false)
	s.Config.Focus = layout.PanelEditor
}

func (s *IDEShellState) handleExplorerKey(ke *tcell.EventKey) bool {
	if s.Explorer == nil {
		s.Config.Focus = layout.PanelEditor
		return true
	}

	if s.promptMode != "" {
		return s.handleExplorerPromptKey(ke)
	}

	nodes := s.Explorer.VisibleNodes()
	switch ke.Key() {
	case tcell.KeyEsc, tcell.KeyTab:
		s.Config.Focus = layout.PanelEditor
		return true
	case tcell.KeyUp:
		if s.Explorer.Selected > 0 {
			s.Explorer.Selected--
		}
		return true
	case tcell.KeyDown:
		if s.Explorer.Selected < len(nodes)-1 {
			s.Explorer.Selected++
		}
		return true
	case tcell.KeyEnter, tcell.KeyRight:
		s.activateExplorerNode(s.Explorer.Selected)
		return true
	case tcell.KeyLeft:
		if s.Explorer.Selected >= 0 && s.Explorer.Selected < len(nodes) && nodes[s.Explorer.Selected].IsDir && nodes[s.Explorer.Selected].Expanded {
			_ = s.Explorer.ToggleExpand(s.Explorer.Selected)
		}
		return true
	case tcell.KeyRune:
		switch ke.Rune() {
		case 'j':
			if s.Explorer.Selected < len(nodes)-1 {
				s.Explorer.Selected++
			}
		case 'k':
			if s.Explorer.Selected > 0 {
				s.Explorer.Selected--
			}
		case 'a':
			s.promptMode = "newfile"
			s.promptInput = ""
		case 'A':
			s.promptMode = "newdir"
			s.promptInput = ""
		case 'r':
			if len(nodes) > 0 {
				s.promptMode = "rename"
				s.promptInput = nodes[s.Explorer.Selected].Name
			}
		case 'd':
			if len(nodes) > 0 {
				s.promptMode = "delete"
				s.promptInput = ""
			}
		case '/':
			s.promptMode = "filter"
			s.promptInput = s.Explorer.Filter
		case 'R':
			s.Explorer.Refresh()
		}
		return true
	}
	return true
}

func (s *IDEShellState) handleExplorerPromptKey(ke *tcell.EventKey) bool {
	if s.promptMode == "delete" {
		if ke.Key() == tcell.KeyRune && (ke.Rune() == 'y' || ke.Rune() == 'Y') {
			if err := s.Explorer.Delete(s.Explorer.Selected); err != nil {
				s.Log("Delete failed: " + err.Error())
			} else {
				s.Log("Deleted item from explorer")
			}
		}
		s.promptMode = ""
		s.promptInput = ""
		return true
	}

	switch ke.Key() {
	case tcell.KeyEsc:
		if s.promptMode == "filter" {
			s.Explorer.Filter = ""
		}
		s.promptMode = ""
		s.promptInput = ""
		return true
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if len(s.promptInput) > 0 {
			runes := []rune(s.promptInput)
			s.promptInput = string(runes[:len(runes)-1])
			if s.promptMode == "filter" {
				s.Explorer.Filter = s.promptInput
			}
		}
		return true
	case tcell.KeyEnter:
		dir := s.Explorer.TargetDir(s.Explorer.Selected)
		switch s.promptMode {
		case "newfile":
			if p, err := s.Explorer.CreateFile(dir, s.promptInput); err != nil {
				s.Log("Create file error: " + err.Error())
			} else {
				s.Log("Created file: " + p)
				s.openFileInEditor(p)
			}
		case "newdir":
			if p, err := s.Explorer.CreateDir(dir, s.promptInput); err != nil {
				s.Log("Create dir error: " + err.Error())
			} else {
				s.Log("Created dir: " + p)
			}
		case "rename":
			if p, err := s.Explorer.Rename(s.Explorer.Selected, s.promptInput); err != nil {
				s.Log("Rename error: " + err.Error())
			} else {
				s.Log("Renamed to: " + p)
			}
		case "filter":
			s.Explorer.Filter = s.promptInput
		}
		s.promptMode = ""
		s.promptInput = ""
		return true
	case tcell.KeyRune:
		s.promptInput += string(ke.Rune())
		if s.promptMode == "filter" {
			s.Explorer.Filter = s.promptInput
		}
		return true
	}
	return true
}

func (s *IDEShellState) activateExplorerNode(idx int) {
	nodes := s.Explorer.VisibleNodes()
	if idx < 0 || idx >= len(nodes) {
		return
	}
	n := nodes[idx]
	if n.IsDir {
		_ = s.Explorer.ToggleExpand(idx)
		return
	}
	s.openFileInEditor(n.Path)
}

func (s *IDEShellState) openFileInEditor(path string) {
	if Tabs == nil || len(Tabs.List) == 0 || MainTab().CurPane() == nil {
		return
	}
	b, err := buffer.NewBufferFromFile(path, buffer.BTDefault)
	if err != nil {
		if InfoBar != nil {
			InfoBar.Error(err)
		}
		s.Log("Open error: " + err.Error())
		return
	}
	MainTab().CurPane().AddTab()
	MainTab().CurPane().OpenBuffer(b)
	s.Config.Focus = layout.PanelEditor
	s.Log("Opened: " + path + " [" + b.ProfileDisplay() + "]")
}

// --- Actions & Commands ---

// ToggleExplorer toggles the Project Explorer sidebar.
func (h *BufPane) ToggleExplorer() bool {
	IDEShell.Config.ShowExplorer = !IDEShell.Config.ShowExplorer
	if !IDEShell.Config.ShowExplorer && IDEShell.Config.Focus == layout.PanelExplorer {
		IDEShell.Config.Focus = layout.PanelEditor
	}
	if Tabs != nil {
		Tabs.Resize()
	}
	return true
}

func (s *IDEShellState) focusExplorer() bool {
	if !s.Config.ShowExplorer {
		s.Config.ShowExplorer = true
		s.Config.Focus = layout.PanelExplorer
	} else if s.Config.Focus == layout.PanelExplorer {
		s.Config.Focus = layout.PanelEditor
	} else {
		s.Config.Focus = layout.PanelExplorer
	}
	if Tabs != nil {
		Tabs.Resize()
	}
	return true
}

func (s *IDEShellState) focusIntelligence() bool {
	if !s.Config.ShowIntelligence {
		s.Config.ShowIntelligence = true
		s.Config.Focus = layout.PanelIntelligence
	} else if s.Config.Focus == layout.PanelIntelligence {
		s.Config.Focus = layout.PanelEditor
	} else {
		s.Config.Focus = layout.PanelIntelligence
	}
	if Tabs != nil {
		Tabs.Resize()
	}
	return true
}

func (s *IDEShellState) setIntelligenceTab(tab int) bool {
	if !s.Config.ShowIntelligence {
		s.Config.ShowIntelligence = true
		if Tabs != nil {
			Tabs.Resize()
		}
	}
	s.IntelTab = ((tab % 3) + 3) % 3
	return true
}

// FocusExplorer opens the Project Explorer if hidden and toggles focus with the editor.
func (h *BufPane) FocusExplorer() bool { return IDEShell.focusExplorer() }

// ToggleIntelligence toggles the right Intelligence Sidebar.
func (h *BufPane) ToggleIntelligence() bool {
	IDEShell.Config.ShowIntelligence = !IDEShell.Config.ShowIntelligence
	if !IDEShell.Config.ShowIntelligence && IDEShell.Config.Focus == layout.PanelIntelligence {
		IDEShell.Config.Focus = layout.PanelEditor
	}
	if Tabs != nil {
		Tabs.Resize()
	}
	return true
}

// FocusIntelligence opens the Intelligence Sidebar if hidden and toggles focus with the editor.
func (h *BufPane) FocusIntelligence() bool { return IDEShell.focusIntelligence() }

func (h *BufPane) setIntelligenceTab(tab int) bool { return IDEShell.setIntelligenceTab(tab) }

// NextIntelligenceTab cycles the Intelligence Sidebar tab forward (COMP -> DOCS -> PROF).
func (h *BufPane) NextIntelligenceTab() bool {
	return h.setIntelligenceTab(IDEShell.IntelTab + 1)
}

// PrevIntelligenceTab cycles the Intelligence Sidebar tab backward (COMP -> PROF -> DOCS).
func (h *BufPane) PrevIntelligenceTab() bool {
	return h.setIntelligenceTab(IDEShell.IntelTab - 1)
}

// IntelTabComp switches the Intelligence Sidebar to the Completion tab.
func (h *BufPane) IntelTabComp() bool { return h.setIntelligenceTab(0) }

// IntelTabDocs switches the Intelligence Sidebar to the Docs tab.
func (h *BufPane) IntelTabDocs() bool { return h.setIntelligenceTab(1) }

// IntelTabProf switches the Intelligence Sidebar to the Profile tab.
func (h *BufPane) IntelTabProf() bool { return h.setIntelligenceTab(2) }

// ToggleBottomPanel toggles the unified Bottom Panel.
func (h *BufPane) ToggleBottomPanel() bool {
	IDEShell.Config.ShowBottomPanel = !IDEShell.Config.ShowBottomPanel
	if !IDEShell.Config.ShowBottomPanel && IDEShell.Config.Focus == layout.PanelBottom {
		IDEShell.Config.Focus = layout.PanelEditor
	}
	if Tabs != nil {
		Tabs.Resize()
	}
	return true
}

// ExplorerCmd implements `:explorer [toggle|focus|open <dir>]`.
func (h *BufPane) ExplorerCmd(args []string) {
	if len(args) == 0 || strings.EqualFold(args[0], "toggle") {
		h.ToggleExplorer()
		return
	}
	switch strings.ToLower(args[0]) {
	case "focus":
		IDEShell.Config.ShowExplorer = true
		IDEShell.Config.Focus = layout.PanelExplorer
		if Tabs != nil {
			Tabs.Resize()
		}
	case "open":
		if len(args) < 2 {
			InfoBar.Error("usage: explorer open <dir>")
			return
		}
		if err := IDEShell.Explorer.Open(args[1]); err != nil {
			InfoBar.Error(err)
			return
		}
		IDEShell.Config.ShowExplorer = true
		IDEShell.Log("Opened project: " + IDEShell.Explorer.RootPath)
		if Tabs != nil {
			Tabs.Resize()
		}
	default:
		InfoBar.Error("Unknown explorer subcommand: ", args[0])
	}
}

// SidebarCmd implements `:sidebar [toggle|focus|comp|docs|prof]`.
func (h *BufPane) SidebarCmd(args []string) {
	if len(args) == 0 || strings.EqualFold(args[0], "toggle") {
		h.ToggleIntelligence()
		return
	}
	switch strings.ToLower(args[0]) {
	case "focus":
		IDEShell.Config.ShowIntelligence = true
		IDEShell.Config.Focus = layout.PanelIntelligence
	case "comp":
		IDEShell.Config.ShowIntelligence = true
		IDEShell.IntelTab = 0
	case "docs":
		IDEShell.Config.ShowIntelligence = true
		IDEShell.IntelTab = 1
	case "prof":
		IDEShell.Config.ShowIntelligence = true
		IDEShell.IntelTab = 2
	default:
		InfoBar.Error("Unknown sidebar subcommand: ", args[0])
		return
	}
	if Tabs != nil {
		Tabs.Resize()
	}
}

// BottomCmd implements `:bottom [toggle|focus|output|problems|logs]`.
func (h *BufPane) BottomCmd(args []string) {
	if len(args) == 0 || strings.EqualFold(args[0], "toggle") {
		h.ToggleBottomPanel()
		return
	}
	switch strings.ToLower(args[0]) {
	case "focus":
		IDEShell.Config.ShowBottomPanel = true
		IDEShell.Config.Focus = layout.PanelBottom
	case "output":
		IDEShell.Config.ShowBottomPanel = true
		IDEShell.BottomTab = 0
	case "problems":
		IDEShell.Config.ShowBottomPanel = true
		IDEShell.BottomTab = 1
	case "logs":
		IDEShell.Config.ShowBottomPanel = true
		IDEShell.BottomTab = 2
	default:
		InfoBar.Error("Unknown bottom subcommand: ", args[0])
		return
	}
	if Tabs != nil {
		Tabs.Resize()
	}
}

// LayoutCmd implements `:layout [ide|focus|zen|compact|reset]`.
func (h *BufPane) LayoutCmd(args []string) {
	if len(args) == 0 {
		InfoBar.Message(fmt.Sprintf("Layout: top=%v explorer=%v intel=%v bottom=%v",
			IDEShell.Config.ShowTopBar, IDEShell.Config.ShowExplorer,
			IDEShell.Config.ShowIntelligence, IDEShell.Config.ShowBottomPanel))
		return
	}
	preset := strings.ToLower(args[0])
	IDEShell.Config = layout.ApplyPreset(preset, IDEShell.Config)
	IDEShell.Log("Layout switched to: " + preset)
	if Tabs != nil {
		Tabs.Resize()
	}
	InfoBar.Message("Layout: ", preset)
}

// ThemeCmd implements `:theme [name|import <path>|export <path>|reset]`.
func (h *BufPane) ThemeCmd(args []string) {
	if len(args) == 0 {
		ThemeEditor.Open(h)
		return
	}
	switch strings.ToLower(args[0]) {
	case "reset":
		th, err := theme.DefaultRegistry.SetActive("cyberpunk-neon")
		if err != nil {
			InfoBar.Error(err)
			return
		}
		applyThemeEverywhere(th)
		config.GlobalSettings["configura.theme"] = th.ID
		InfoBar.Message("Theme reset to ", th.Name)
		return
	case "import":
		if len(args) < 2 {
			InfoBar.Error("usage: theme import <file.toml>")
			return
		}
		th, err := theme.ImportThemeFile(theme.DefaultRegistry, args[1])
		if err != nil {
			InfoBar.Error(err)
			return
		}
		_, _ = theme.DefaultRegistry.SetActive(th.ID)
		applyThemeEverywhere(th)
		config.GlobalSettings["configura.theme"] = th.ID
		InfoBar.Message("Imported and activated theme: ", th.Name)
		return
	case "export":
		if len(args) < 2 {
			InfoBar.Error("usage: theme export <file.toml>")
			return
		}
		th := theme.DefaultRegistry.Active()
		if err := os.WriteFile(args[1], []byte(theme.ExportThemeTOML(th)), 0o644); err != nil {
			InfoBar.Error(err)
			return
		}
		InfoBar.Message("Exported theme to ", args[1])
		return
	}

	th, err := theme.DefaultRegistry.SetActive(args[0])
	if err != nil {
		InfoBar.Error(err)
		return
	}
	applyThemeEverywhere(th)
	config.GlobalSettings["configura.theme"] = th.ID
	IDEShell.Log("Theme switched to: " + th.ID)
	InfoBar.Message("Theme set to ", th.Name)
}

// ThemeComplete provides tab-completion for the `:theme` command.
func ThemeComplete(b *buffer.Buffer) ([]string, []string) {
	input, _ := b.GetArg()
	q := strings.ToLower(strings.TrimSpace(input))
	var out []string
	for _, th := range theme.DefaultRegistry.List() {
		if q == "" || strings.HasPrefix(th.ID, q) {
			out = append(out, th.ID)
		}
	}
	return out, out
}
