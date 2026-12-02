package action

import (
	"fmt"
	"strings"
	"time"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/config"
	"github.com/micro-editor/micro/v2/internal/configura/layout"
	"github.com/micro-editor/tcell/v2"
)

// FocusTarget enumerates every focusable IDE component.
type FocusTarget string

const (
	FocusEditor          FocusTarget = "EDITOR"
	FocusExplorer        FocusTarget = "EXPLORER"
	FocusIntelligence    FocusTarget = "INTELLIGENCE"
	FocusBottomPanel     FocusTarget = "BOTTOM_PANEL"
	FocusDocumentation   FocusTarget = "DOCUMENTATION"
	FocusCommandPalette  FocusTarget = "COMMAND_PALETTE"
	FocusCompletionPopup FocusTarget = "COMPLETION_POPUP"
)

// NavCommand describes a two-step prefix navigation command (single source of truth).
type NavCommand struct {
	Key    string
	Action string
	Label  string
	Desc   string
}

// NavPrefixCommands lists all two-step navigation commands available after the prefix key.
var NavPrefixCommands = []NavCommand{
	{Key: "e", Action: "FocusExplorer", Label: "Focus Explorer", Desc: "Focus or open Project Explorer"},
	{Key: "E", Action: "ToggleExplorer", Label: "Toggle Explorer", Desc: "Show or hide Project Explorer"},
	{Key: "i", Action: "FocusIntelligence", Label: "Focus Intelligence", Desc: "Focus or open Intelligence Panel"},
	{Key: "I", Action: "ToggleIntelligence", Label: "Toggle Intelligence", Desc: "Show or hide Intelligence Panel"},
	{Key: "b", Action: "ToggleBottomPanel", Label: "Toggle Bottom Panel", Desc: "Show or hide Bottom Panel"},
	{Key: "B", Action: "FocusBottomPanel", Label: "Focus Bottom Panel", Desc: "Focus Bottom Panel"},
	{Key: "c", Action: "IntelTabComp", Label: "Intelligence: COMP", Desc: "Switch Intelligence to Completion tab"},
	{Key: "d", Action: "IntelTabDocs", Label: "Intelligence: DOCS", Desc: "Switch Intelligence to Documentation tab"},
	{Key: "r", Action: "IntelTabProf", Label: "Intelligence: PROF", Desc: "Switch Intelligence to Profiler tab"},
	{Key: "o", Action: "OpenDocsExplorer", Label: "Docs Explorer", Desc: "Open Local System Documentation Explorer"},
	{Key: "p", Action: "OpenCommandPalette", Label: "Command Palette", Desc: "Open searchable IDE Command Palette"},
	{Key: "f", Action: "OpenProfileSelector", Label: "Profile Selector", Desc: "Select configuration profile"},
	{Key: "?", Action: "OpenShortcutHelp", Label: "Shortcut Reference", Desc: "Open dynamic keyboard shortcut reference"},
	{Key: "1", Action: "FocusEditor", Label: "Focus Editor", Desc: "Return focus to Editor"},
	{Key: "2", Action: "FocusExplorer", Label: "Focus Explorer", Desc: "Focus Project Explorer"},
	{Key: "3", Action: "FocusIntelligence", Label: "Focus Intelligence", Desc: "Focus Intelligence Panel"},
	{Key: "4", Action: "FocusBottomPanel", Label: "Focus Bottom Panel", Desc: "Focus Bottom Panel"},
	{Key: "n", Action: "NextTab", Label: "Next Editor Tab", Desc: "Switch to next editor tab"},
	{Key: "N", Action: "PreviousTab", Label: "Previous Editor Tab", Desc: "Switch to previous editor tab"},
	{Key: "w", Action: "CloseTab", Label: "Close Editor Tab", Desc: "Close current editor tab"},
	{Key: "R", Action: "ReopenClosedTab", Label: "Reopen Closed Tab", Desc: "Reopen most recently closed file tab"},
	{Key: "s", Action: "NextSplit", Label: "Next Split Pane", Desc: "Switch to next split pane"},
	{Key: " ", Action: "ConfiguraComplete", Label: "Autocomplete", Desc: "Open inline contextual autocompletion"},
	{Key: "k", Action: "CutLine", Label: "Cut Line", Desc: "Cut current line (classic Ctrl-k fallback)"},
}

// NavControllerState is the centralized IDE navigation and two-step prefix controller.
type NavControllerState struct {
	Current          FocusTarget
	Previous         FocusTarget
	PrefixActive     bool
	PrefixStartedAt  time.Time
	RecentClosedTabs []string
	nowFunc          func() time.Time
}

// NewNavController creates a centralized navigation controller.
func NewNavController() *NavControllerState {
	return &NavControllerState{
		Current: FocusEditor,
		nowFunc: time.Now,
	}
}

// NavController is the global IDE navigation controller instance.
var NavController = NewNavController()

func (nc *NavControllerState) now() time.Time {
	if nc.nowFunc != nil {
		return nc.nowFunc()
	}
	return time.Now()
}

// IsNoVNCEnabled reports whether noVNC-compatible navigation mode is active.
func (nc *NavControllerState) IsNoVNCEnabled() bool {
	val, _ := config.GetGlobalOption("configura.novnccompatibility").(string)
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "disabled", "off", "false":
		return false
	default:
		// "auto" and "enabled" both activate terminal-safe prefix & palette navigation.
		return true
	}
}

// PrefixLabel returns the configured human-readable navigation prefix key.
func (nc *NavControllerState) PrefixLabel() string {
	if v, ok := config.GetGlobalOption("configura.navprefix").(string); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return "Ctrl-k"
}

// PrefixTimeout returns the configured timeout for the two-step navigation prefix.
func (nc *NavControllerState) PrefixTimeout() time.Duration {
	if v, ok := config.GetGlobalOption("configura.navtimeout").(float64); ok && v > 0 {
		return time.Duration(v) * time.Millisecond
	}
	return 5000 * time.Millisecond
}

// CurrentFocus returns the active IDE component taking overlays into account.
func (nc *NavControllerState) CurrentFocus() FocusTarget {
	switch {
	case CommandPalette.Active:
		return FocusCommandPalette
	case DocsExplorer.Active:
		return FocusDocumentation
	case CompletionPopup.Active:
		return FocusCompletionPopup
	case IDEShell.Config.Focus == layout.PanelExplorer:
		return FocusExplorer
	case IDEShell.Config.Focus == layout.PanelIntelligence:
		return FocusIntelligence
	case IDEShell.Config.Focus == layout.PanelBottom:
		return FocusBottomPanel
	default:
		return FocusEditor
	}
}

// SetFocus transitions focus cleanly between IDE panels.
func (nc *NavControllerState) SetFocus(target FocusTarget) {
	cur := nc.CurrentFocus()
	if cur != target {
		nc.Previous = cur
	}
	nc.Current = target
	switch target {
	case FocusEditor:
		IDEShell.Config.Focus = layout.PanelEditor
	case FocusExplorer:
		IDEShell.Config.ShowExplorer = true
		IDEShell.Config.Focus = layout.PanelExplorer
	case FocusIntelligence:
		IDEShell.Config.ShowIntelligence = true
		IDEShell.Config.Focus = layout.PanelIntelligence
	case FocusBottomPanel:
		IDEShell.Config.ShowBottomPanel = true
		IDEShell.Config.Focus = layout.PanelBottom
	}
	if Tabs != nil {
		Tabs.Resize()
	}
}

// CancelPrefix exits prefix-pending mode without modifying any buffer.
func (nc *NavControllerState) CancelPrefix() {
	nc.PrefixActive = false
	nc.PrefixStartedAt = time.Time{}
	if InfoBar != nil {
		InfoBar.Reset()
	}
}

// StatusBanner returns the live hint displayed while waiting for the second prefix key.
func (nc *NavControllerState) StatusBanner() string {
	if !nc.PrefixActive {
		return ""
	}
	return fmt.Sprintf("NAV (%s): e:Tree i:Intel b:Bottom c/d/r:Tabs o:Docs p:Palette ?:Keys Esc:Cancel", nc.PrefixLabel())
}

// HandleEvent processes two-step navigation prefix activation and dispatch.
func (nc *NavControllerState) HandleEvent(event tcell.Event) bool {
	if !nc.IsNoVNCEnabled() {
		nc.CancelPrefix()
		return false
	}

	ke, ok := event.(*tcell.EventKey)
	if !ok {
		return false
	}

	if nc.PrefixActive {
		if nc.now().Sub(nc.PrefixStartedAt) > nc.PrefixTimeout() {
			nc.CancelPrefix()
		} else {
			return nc.handleSecondKey(ke)
		}
	}

	// Never hijack keys while typing inside an active prompt or modal overlay.
	if nc.inTextPromptOrOverlay() {
		return false
	}

	if nc.matchesPrefixKey(ke) {
		nc.PrefixActive = true
		nc.PrefixStartedAt = nc.now()
		if InfoBar != nil {
			InfoBar.Message(nc.StatusBanner())
		}
		return true
	}
	return false
}

func (nc *NavControllerState) inTextPromptOrOverlay() bool {
	if InfoBar != nil && InfoBar.HasPrompt {
		return true
	}
	if CommandPalette.Active || ShortcutHelp.Active || DocsExplorer.Active ||
		ProfileSelector.Active || ThemeEditor.Active || QuickFixPopup.Active ||
		DocOutlinePopup.Active {
		return true
	}
	if IDEShell.promptMode != "" {
		return true
	}
	if IDEShell.Config.Focus == layout.PanelIntelligence && IDEShell.IntelTab == 1 && IDEShell.docSearchMode {
		return true
	}
	return false
}

func (nc *NavControllerState) matchesPrefixKey(ke *tcell.EventKey) bool {
	label := strings.ToLower(nc.PrefixLabel())
	switch label {
	case "ctrl-j", "ctrlj":
		return ke.Key() == tcell.KeyCtrlJ
	case "ctrl-b", "ctrlb":
		return ke.Key() == tcell.KeyCtrlB
	case "ctrl-g", "ctrlg":
		return ke.Key() == tcell.KeyCtrlG
	default:
		return ke.Key() == tcell.KeyCtrlK
	}
}

func (nc *NavControllerState) handleSecondKey(ke *tcell.EventKey) bool {
	nc.CancelPrefix()
	if InfoBar != nil {
		InfoBar.Reset()
	}
	if ke.Key() == tcell.KeyEsc || ke.Key() == tcell.KeyCtrlC {
		return true
	}

	curPane := (*BufPane)(nil)
	if Tabs != nil && len(Tabs.List) > 0 {
		curPane = MainTab().CurPane()
	}

	var keyStr string
	switch ke.Key() {
	case tcell.KeyRune:
		keyStr = string(ke.Rune())
	case tcell.KeyTab:
		keyStr = "n"
	case tcell.KeyBacktab:
		keyStr = "N"
	case tcell.KeyCtrlE:
		keyStr = "e"
	case tcell.KeyCtrlB:
		keyStr = "b"
	case tcell.KeyCtrlP:
		keyStr = "p"
	case tcell.KeyCtrlD:
		keyStr = "d"
	case tcell.KeyCtrlO:
		keyStr = "o"
	case tcell.KeyCtrlK:
		keyStr = "k"
	default:
		return true
	}

	for _, cmd := range NavPrefixCommands {
		if cmd.Key == keyStr {
			nc.executeAction(cmd.Action, curPane)
			return true
		}
	}
	if InfoBar != nil {
		InfoBar.Message("Unknown nav key: ", keyStr)
	}
	return true
}

func (nc *NavControllerState) executeAction(actionName string, curPane *BufPane) {
	switch actionName {
	case "FocusEditor":
		nc.SetFocus(FocusEditor)
	case "FocusExplorer":
		IDEShell.focusExplorer()
	case "ToggleExplorer":
		if curPane != nil {
			curPane.ToggleExplorer()
		}
	case "FocusIntelligence":
		IDEShell.focusIntelligence()
	case "ToggleIntelligence":
		if curPane != nil {
			curPane.ToggleIntelligence()
		}
	case "ToggleBottomPanel":
		if curPane != nil {
			curPane.ToggleBottomPanel()
		}
	case "FocusBottomPanel":
		nc.SetFocus(FocusBottomPanel)
	case "IntelTabComp":
		IDEShell.setIntelligenceTab(0)
	case "IntelTabDocs":
		IDEShell.setIntelligenceTab(1)
	case "IntelTabProf":
		IDEShell.setIntelligenceTab(2)
	case "OpenDocsExplorer":
		if curPane != nil {
			curPane.OpenDocsExplorer()
		}
	case "OpenCommandPalette":
		if curPane != nil {
			CommandPalette.Open(curPane)
		}
	case "OpenProfileSelector":
		if curPane != nil {
			curPane.OpenProfileSelector()
		}
	case "OpenShortcutHelp":
		if curPane != nil {
			ShortcutHelp.Open(curPane)
		}
	case "NextTab":
		if curPane != nil {
			curPane.NextTab()
		}
	case "PreviousTab":
		if curPane != nil {
			curPane.PreviousTab()
		}
	case "CloseTab":
		nc.CloseCurrentTab(curPane)
	case "ReopenClosedTab":
		nc.ReopenClosedTab(curPane)
	case "NextSplit":
		if curPane != nil {
			curPane.NextSplit()
		}
	case "ConfiguraComplete":
		if curPane != nil {
			curPane.ConfiguraComplete()
		}
	case "CutLine":
		if curPane != nil {
			curPane.CutLine()
		}
	}
}

// CloseCurrentTab closes the active tab (if safe) and records its file path for reopening.
func (nc *NavControllerState) CloseCurrentTab(curPane *BufPane) bool {
	if curPane == nil || curPane.Buf == nil {
		return false
	}
	if curPane.Buf.Path != "" {
		nc.RecentClosedTabs = append(nc.RecentClosedTabs, curPane.Buf.Path)
	}
	return curPane.Quit()
}

// ReopenClosedTab reopens the most recently closed file tab.
func (nc *NavControllerState) ReopenClosedTab(curPane *BufPane) bool {
	if curPane == nil || len(nc.RecentClosedTabs) == 0 {
		if InfoBar != nil {
			InfoBar.Message("No recently closed tabs")
		}
		return false
	}
	n := len(nc.RecentClosedTabs)
	path := nc.RecentClosedTabs[n-1]
	nc.RecentClosedTabs = nc.RecentClosedTabs[:n-1]

	b, err := buffer.NewBufferFromFile(path, buffer.BTDefault)
	if err != nil {
		if InfoBar != nil {
			InfoBar.Error("Failed to reopen: ", err)
		}
		return false
	}
	curPane.AddTab()
	MainTab().CurPane().OpenBuffer(b)
	nc.SetFocus(FocusEditor)
	return true
}

// SwitchTabByIndex switches to a 1-based editor tab index.
func (nc *NavControllerState) SwitchTabByIndex(idx int) bool {
	if Tabs == nil || idx < 1 || idx > len(Tabs.List) {
		return false
	}
	Tabs.SetActive(idx - 1)
	nc.SetFocus(FocusEditor)
	return true
}
