package action

import (
	"testing"
	"time"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/config"
	"github.com/micro-editor/micro/v2/internal/configura/layout"
	"github.com/micro-editor/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNavControllerPrefixAndFocusTransitions(t *testing.T) {
	origNoVNC := config.GetGlobalOption("configura.novnccompatibility")
	defer func() { config.GlobalSettings["configura.novnccompatibility"] = origNoVNC }()
	config.GlobalSettings["configura.novnccompatibility"] = "enabled"

	nc := NewNavController()
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	nc.nowFunc = func() time.Time { return now }

	IDEShell.Config.ShowExplorer = false
	IDEShell.Config.ShowIntelligence = false
	IDEShell.Config.ShowBottomPanel = false
	IDEShell.Config.Focus = layout.PanelEditor

	// 1. Ctrl-k activates prefix
	assert.True(t, nc.HandleEvent(tcell.NewEventKey(tcell.KeyCtrlK, 0, tcell.ModNone, "")))
	assert.True(t, nc.PrefixActive)
	assert.Contains(t, nc.StatusBanner(), "NAV (Ctrl-k)")

	// 2. 'e' focuses Explorer and clears prefix
	assert.True(t, nc.HandleEvent(tcell.NewEventKey(tcell.KeyRune, 'e', tcell.ModNone, "")))
	assert.False(t, nc.PrefixActive)
	assert.True(t, IDEShell.Config.ShowExplorer)
	assert.Equal(t, FocusExplorer, nc.CurrentFocus())

	// 3. Ctrl-k then 'c'/'d'/'r' switches Intelligence tabs
	assert.True(t, nc.HandleEvent(tcell.NewEventKey(tcell.KeyCtrlK, 0, tcell.ModNone, "")))
	assert.True(t, nc.HandleEvent(tcell.NewEventKey(tcell.KeyRune, 'd', tcell.ModNone, "")))
	assert.True(t, IDEShell.Config.ShowIntelligence)
	assert.Equal(t, 1, IDEShell.IntelTab)

	// 4. Ctrl-k then '4' focuses Bottom Panel
	assert.True(t, nc.HandleEvent(tcell.NewEventKey(tcell.KeyCtrlK, 0, tcell.ModNone, "")))
	assert.True(t, nc.HandleEvent(tcell.NewEventKey(tcell.KeyRune, '4', tcell.ModNone, "")))
	assert.Equal(t, FocusBottomPanel, nc.CurrentFocus())

	// 5. Ctrl-k then Esc cancels prefix cleanly
	assert.True(t, nc.HandleEvent(tcell.NewEventKey(tcell.KeyCtrlK, 0, tcell.ModNone, "")))
	assert.True(t, nc.PrefixActive)
	assert.True(t, nc.HandleEvent(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone, "")))
	assert.False(t, nc.PrefixActive)

	// 6. Timeout expires prefix cleanly and passes next normal rune through
	assert.True(t, nc.HandleEvent(tcell.NewEventKey(tcell.KeyCtrlK, 0, tcell.ModNone, "")))
	assert.True(t, nc.PrefixActive)
	now = now.Add(6 * time.Second)
	assert.False(t, nc.HandleEvent(tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone, "")))
	assert.False(t, nc.PrefixActive)

	// 7. Disabled novnccompatibility passes Ctrl-k through to editor
	config.GlobalSettings["configura.novnccompatibility"] = "disabled"
	assert.False(t, nc.IsNoVNCEnabled())
	assert.False(t, nc.HandleEvent(tcell.NewEventKey(tcell.KeyCtrlK, 0, tcell.ModNone, "")))
}

func TestCommandPaletteAndDynamicShortcuts(t *testing.T) {
	origNoVNC := config.GetGlobalOption("configura.novnccompatibility")
	defer func() { config.GlobalSettings["configura.novnccompatibility"] = origNoVNC }()
	config.GlobalSettings["configura.novnccompatibility"] = "enabled"

	buf := buffer.NewBufferFromString("table inet filter {}\n", "rules.nft", buffer.BTDefault)
	bp := NewBufPaneFromBuf(buf, nil)

	// Dynamic shortcut discovery inspects real registered commands
	shortcuts := CollectDynamicShortcuts()
	require.NotEmpty(t, shortcuts)
	var foundExplorer bool
	for _, s := range shortcuts {
		if s.Command == "FocusExplorer" && s.NoVNCSafe {
			foundExplorer = true
		}
	}
	assert.True(t, foundExplorer)
	assert.Contains(t, RegisteredShortcutForAction("FocusExplorer"), "Ctrl-k e")

	// Command Palette search & execution
	CommandPalette.Open(bp)
	require.True(t, CommandPalette.Active)
	assert.Equal(t, FocusCommandPalette, NavController.CurrentFocus())

	for _, r := range "DOCS Tab" {
		assert.True(t, CommandPalette.HandleEvent(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone, "")))
	}
	require.NotEmpty(t, CommandPalette.entries)
	assert.Equal(t, "intel-docs", CommandPalette.entries[0].ID)

	assert.True(t, CommandPalette.HandleEvent(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone, "")))
	assert.False(t, CommandPalette.Active)
	assert.Equal(t, 1, IDEShell.IntelTab)

	// ShortcutHelp open/filter/close
	ShortcutHelp.Open(bp)
	require.True(t, ShortcutHelp.Active)
	assert.True(t, ShortcutHelp.HandleEvent(tcell.NewEventKey(tcell.KeyRune, 'e', tcell.ModNone, "")))
	assert.True(t, ShortcutHelp.HandleEvent(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone, "")))
	assert.False(t, ShortcutHelp.Active)
}

func TestBottomPanelDiagnosticNavigation(t *testing.T) {
	IDEShell.Config.ShowBottomPanel = true
	IDEShell.Config.Focus = layout.PanelBottom
	IDEShell.BottomTab = 1
	IDEShell.bottomDiagSelected = 0

	assert.True(t, IDEShell.HandleEvent(tcell.NewEventKey(tcell.KeyRune, '2', tcell.ModNone, "")))
	assert.Equal(t, 1, IDEShell.BottomTab)
	assert.True(t, IDEShell.HandleEvent(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone, "")))
	assert.Equal(t, layout.PanelEditor, IDEShell.Config.Focus)
}
