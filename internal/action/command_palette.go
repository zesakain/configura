package action

import (
	"fmt"
	"strings"

	"github.com/micro-editor/micro/v2/internal/configura/theme"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/micro-editor/tcell/v2"
)

// PaletteEntry represents a single executable command in the Command Palette.
type PaletteEntry struct {
	ID       string
	Label    string
	Category string
	Action   string
	Run      func(bp *BufPane)
}

// CommandPaletteState manages the keyboard-only searchable Command Palette overlay.
type CommandPaletteState struct {
	Active   bool
	pane     *BufPane
	query    string
	entries  []PaletteEntry
	selected int
	scroll   int
}

// CommandPalette is the global Command Palette overlay instance.
var CommandPalette = &CommandPaletteState{}

// Open opens the Command Palette for bp.
func (cp *CommandPaletteState) Open(bp *BufPane) {
	if bp == nil {
		return
	}
	cp.Active = true
	cp.pane = bp
	cp.query = ""
	cp.selected = 0
	cp.scroll = 0
	cp.rebuild()
}

// Close dismisses the Command Palette.
func (cp *CommandPaletteState) Close() {
	cp.Active = false
	cp.pane = nil
	cp.query = ""
	cp.entries = nil
	cp.selected = 0
	cp.scroll = 0
}

func allPaletteEntries() []PaletteEntry {
	return []PaletteEntry{
		{ID: "focus-explorer", Category: "Explorer", Label: "Explorer: Focus / Open", Action: "FocusExplorer", Run: func(bp *BufPane) { IDEShell.focusExplorer() }},
		{ID: "toggle-explorer", Category: "Explorer", Label: "Explorer: Toggle Visibility", Action: "ToggleExplorer", Run: func(bp *BufPane) { bp.ToggleExplorer() }},
		{ID: "refresh-explorer", Category: "Explorer", Label: "Explorer: Refresh Tree", Action: "", Run: func(bp *BufPane) {
			if IDEShell.Explorer != nil {
				IDEShell.Explorer.Refresh()
			}
		}},
		{ID: "focus-intel", Category: "Intelligence", Label: "Intelligence: Focus / Open", Action: "FocusIntelligence", Run: func(bp *BufPane) { IDEShell.focusIntelligence() }},
		{ID: "toggle-intel", Category: "Intelligence", Label: "Intelligence: Toggle Visibility", Action: "ToggleIntelligence", Run: func(bp *BufPane) { bp.ToggleIntelligence() }},
		{ID: "intel-comp", Category: "Intelligence", Label: "Intelligence: Switch to COMP Tab", Action: "IntelTabComp", Run: func(bp *BufPane) { IDEShell.setIntelligenceTab(0) }},
		{ID: "intel-docs", Category: "Intelligence", Label: "Intelligence: Switch to DOCS Tab", Action: "IntelTabDocs", Run: func(bp *BufPane) { IDEShell.setIntelligenceTab(1) }},
		{ID: "intel-prof", Category: "Intelligence", Label: "Intelligence: Switch to PROF Tab", Action: "IntelTabProf", Run: func(bp *BufPane) { IDEShell.setIntelligenceTab(2) }},
		{ID: "open-docs", Category: "Docs", Label: "Documentation: Open System Docs Explorer", Action: "OpenDocsExplorer", Run: func(bp *BufPane) { bp.OpenDocsExplorer() }},
		{ID: "toggle-bottom", Category: "Bottom", Label: "Bottom Panel: Toggle Visibility", Action: "ToggleBottomPanel", Run: func(bp *BufPane) { bp.ToggleBottomPanel() }},
		{ID: "focus-bottom", Category: "Bottom", Label: "Bottom Panel: Focus", Action: "FocusBottomPanel", Run: func(bp *BufPane) { NavController.SetFocus(FocusBottomPanel) }},
		{ID: "focus-editor", Category: "Editor", Label: "Editor: Return Focus", Action: "FocusEditor", Run: func(bp *BufPane) { NavController.SetFocus(FocusEditor) }},
		{ID: "next-tab", Category: "Tabs", Label: "Tabs: Next Editor Tab", Action: "NextTab", Run: func(bp *BufPane) { bp.NextTab() }},
		{ID: "prev-tab", Category: "Tabs", Label: "Tabs: Previous Editor Tab", Action: "PreviousTab", Run: func(bp *BufPane) { bp.PreviousTab() }},
		{ID: "new-tab", Category: "Tabs", Label: "Tabs: New Tab", Action: "AddTab", Run: func(bp *BufPane) { bp.AddTab() }},
		{ID: "close-tab", Category: "Tabs", Label: "Tabs: Close Current Tab", Action: "CloseTab", Run: func(bp *BufPane) { NavController.CloseCurrentTab(bp) }},
		{ID: "reopen-tab", Category: "Tabs", Label: "Tabs: Reopen Closed Tab", Action: "ReopenClosedTab", Run: func(bp *BufPane) { NavController.ReopenClosedTab(bp) }},
		{ID: "next-split", Category: "Editor", Label: "Split: Switch Split Pane", Action: "NextSplit", Run: func(bp *BufPane) { bp.NextSplit() }},
		{ID: "profile-select", Category: "Configura", Label: "Profile: Select Configuration Profile", Action: "OpenProfileSelector", Run: func(bp *BufPane) { bp.OpenProfileSelector() }},
		{ID: "complete", Category: "Configura", Label: "Completion: Trigger Autocomplete", Action: "ConfiguraComplete", Run: func(bp *BufPane) { bp.ConfiguraComplete() }},
		{ID: "quickfix", Category: "Configura", Label: "Diagnostics: Quick Fix Menu", Action: "ConfiguraQuickFix", Run: func(bp *BufPane) { bp.ConfiguraQuickFix() }},
		{ID: "validate", Category: "Configura", Label: "Validate: Run External Dry-Run Validator", Action: "", Run: func(bp *BufPane) { bp.ValidateCmd(nil) }},
		{ID: "knowledge", Category: "Configura", Label: "Knowledge: Show Local Discovery Status", Action: "", Run: func(bp *BufPane) { bp.KnowledgeCmd([]string{"status"}) }},
		{ID: "shortcuts", Category: "Help", Label: "Help: Dynamic Shortcut Reference", Action: "OpenShortcutHelp", Run: func(bp *BufPane) { ShortcutHelp.Open(bp) }},
		{ID: "theme-studio", Category: "Configura", Label: "Theme: Open Theme Studio", Action: "", Run: func(bp *BufPane) { ThemeEditor.Open(bp) }},
		{ID: "settings-cmd", Category: "Editor", Label: "Settings: Open Command Prompt (:set)", Action: "CommandMode", Run: func(bp *BufPane) { bp.CommandMode() }},
		{ID: "save", Category: "File", Label: "File: Save", Action: "Save", Run: func(bp *BufPane) { bp.Save() }},
		{ID: "quit", Category: "File", Label: "File: Quit", Action: "Quit", Run: func(bp *BufPane) { bp.Quit() }},
	}
}

// RegisteredShortcutForAction inspects actual registered prefix + keybindings for an action name.
func RegisteredShortcutForAction(actionName string) string {
	if actionName == "" {
		return ""
	}
	var found []string
	prefix := NavController.PrefixLabel()
	if NavController.IsNoVNCEnabled() {
		for _, nc := range NavPrefixCommands {
			if nc.Action == actionName {
				k := nc.Key
				if k == " " {
					k = "Space"
				}
				found = append(found, prefix+" "+k)
			}
		}
	}
	for key, act := range bufdefaults {
		if act == actionName {
			found = append(found, key)
		}
	}
	if len(found) == 0 {
		return ""
	}
	if len(found) > 2 {
		found = found[:2]
	}
	return strings.Join(found, ", ")
}

func (cp *CommandPaletteState) rebuild() {
	q := strings.ToLower(strings.TrimSpace(cp.query))
	all := allPaletteEntries()
	cp.entries = cp.entries[:0]
	for _, e := range all {
		if q == "" || strings.Contains(strings.ToLower(e.Label), q) ||
			strings.Contains(strings.ToLower(e.Category), q) ||
			strings.Contains(strings.ToLower(e.Action), q) {
			cp.entries = append(cp.entries, e)
		}
	}
	if cp.selected >= len(cp.entries) {
		cp.selected = len(cp.entries) - 1
	}
	if cp.selected < 0 {
		cp.selected = 0
	}
}

// HandleEvent handles keyboard events for the Command Palette.
func (cp *CommandPaletteState) HandleEvent(event tcell.Event) bool {
	if !cp.Active {
		return false
	}
	ke, ok := event.(*tcell.EventKey)
	if !ok {
		return true
	}
	switch ke.Key() {
	case tcell.KeyEsc, tcell.KeyCtrlC, tcell.KeyCtrlQ:
		cp.Close()
		return true
	case tcell.KeyUp:
		if cp.selected > 0 {
			cp.selected--
		}
		return true
	case tcell.KeyDown:
		if cp.selected < len(cp.entries)-1 {
			cp.selected++
		}
		return true
	case tcell.KeyEnter:
		cp.ExecuteSelected()
		return true
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if len(cp.query) > 0 {
			r := []rune(cp.query)
			cp.query = string(r[:len(r)-1])
			cp.rebuild()
		}
		return true
	case tcell.KeyRune:
		cp.query += string(ke.Rune())
		cp.rebuild()
		return true
	}
	return true
}

// ExecuteSelected runs the currently highlighted command and closes the palette.
func (cp *CommandPaletteState) ExecuteSelected() bool {
	if !cp.Active || cp.selected < 0 || cp.selected >= len(cp.entries) {
		cp.Close()
		return false
	}
	entry := cp.entries[cp.selected]
	bp := cp.pane
	cp.Close()
	if entry.Run != nil && bp != nil {
		entry.Run(bp)
	}
	return true
}

// Display renders the centered Command Palette overlay.
func (cp *CommandPaletteState) Display() {
	if !cp.Active || screen.Screen == nil {
		return
	}
	sw, sh := screen.Screen.Size()
	w := sw - 4
	if w > 76 {
		w = 76
	}
	h := sh - 4
	if h > 18 {
		h = 18
	}
	if w < 30 || h < 8 {
		return
	}
	x := (sw - w) / 2
	y := (sh - h) / 2

	th := theme.DefaultRegistry.Active()
	bg := th.StylePanel()
	selSt := th.StyleSelection()
	borderSt := th.StyleHeader()

	for row := 0; row < h; row++ {
		fillRect(x, y+row, w, 1, ' ', bg)
	}
	drawClippedText(x+2, y, w-4, " COMMAND PALETTE (Esc:Close  Enter:Run) ", borderSt)
	drawClippedText(x+2, y+1, w-4, fmt.Sprintf("> %s_", cp.query), bg)

	listH := h - 3
	if cp.selected < cp.scroll {
		cp.scroll = cp.selected
	} else if cp.selected >= cp.scroll+listH {
		cp.scroll = cp.selected - listH + 1
	}

	for i := 0; i < listH; i++ {
		idx := cp.scroll + i
		if idx >= len(cp.entries) {
			break
		}
		e := cp.entries[idx]
		st := bg
		if idx == cp.selected {
			st = selSt
			fillRect(x+1, y+2+i, w-2, 1, ' ', selSt)
		}
		sc := RegisteredShortcutForAction(e.Action)
		line := e.Label
		if sc != "" {
			line = fmt.Sprintf("%-44s [%s]", e.Label, sc)
		}
		drawClippedText(x+2, y+2+i, w-4, line, st)
	}
}

// CommandPaletteCmd implements `:palette` to open the Command Palette.
func (h *BufPane) CommandPaletteCmd(args []string) {
	CommandPalette.Open(h)
}
