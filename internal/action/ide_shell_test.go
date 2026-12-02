package action

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/micro-editor/micro/v2/internal/configura/explorer"
	"github.com/micro-editor/micro/v2/internal/configura/layout"
	"github.com/micro-editor/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIDEShellFocusAndPanelSwitching(t *testing.T) {
	tmp := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(tmp, "bind9"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(tmp, "nginx"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(tmp, "nftables"), 0o755))

	shell := NewIDEShell()
	shell.DocTree = explorer.NewTree(tmp)
	shell.ComputeLayout(120, 36, 1, 1)
	assert.True(t, shell.Layout.TopBar.Visible)
	assert.True(t, shell.Layout.Explorer.Visible)
	assert.True(t, shell.Layout.Intelligence.Visible)

	// Focus Intelligence Sidebar and cycle tabs
	shell.Config.Focus = layout.PanelIntelligence
	assert.Equal(t, 0, shell.IntelTab)
	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone, "")))
	assert.Equal(t, 1, shell.IntelTab)

	// Wheel scroll inside Intelligence DOCS tree updates selection
	mx := shell.Layout.Intelligence.X + 2
	my := shell.Layout.Intelligence.Y + 4
	assert.True(t, shell.HandleEvent(tcell.NewEventMouse(mx, my, tcell.WheelDown, tcell.ModNone, "")))
	assert.Equal(t, 1, shell.DocTree.Selected)
	assert.True(t, shell.HandleEvent(tcell.NewEventMouse(mx, my, tcell.WheelUp, tcell.ModNone, "")))
	assert.Equal(t, 0, shell.DocTree.Selected)

	// Live search in DOCS tab with '/'
	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyRune, '/', tcell.ModNone, "")))
	assert.True(t, shell.docSearchMode)
	for _, r := range "ngi" {
		assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone, "")))
	}
	assert.Equal(t, "ngi", shell.DocTree.Filter)
	assert.Len(t, shell.DocTree.VisibleNodes(), 1)
	assert.Equal(t, "nginx", shell.DocTree.VisibleNodes()[0].Name)

	// Escape clears search when in searchMode, second Escape returns focus to editor
	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone, "")))
	assert.False(t, shell.docSearchMode)
	assert.Equal(t, "", shell.DocTree.Filter)

	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone, "")))
	assert.Equal(t, layout.PanelEditor, shell.Config.Focus)
}

func TestIntelligenceTabShortcuts(t *testing.T) {
	origShell := IDEShell
	defer func() { IDEShell = origShell }()

	IDEShell = NewIDEShell()
	IDEShell.Config.ShowIntelligence = false
	IDEShell.IntelTab = 0

	var bp *BufPane
	assert.True(t, bp.NextIntelligenceTab())
	assert.True(t, IDEShell.Config.ShowIntelligence)
	assert.Equal(t, 1, IDEShell.IntelTab)

	assert.True(t, bp.NextIntelligenceTab())
	assert.Equal(t, 2, IDEShell.IntelTab)

	assert.True(t, bp.NextIntelligenceTab())
	assert.Equal(t, 0, IDEShell.IntelTab)

	assert.True(t, bp.PrevIntelligenceTab())
	assert.Equal(t, 2, IDEShell.IntelTab)

	assert.True(t, bp.IntelTabDocs())
	assert.Equal(t, 1, IDEShell.IntelTab)

	assert.True(t, bp.IntelTabComp())
	assert.Equal(t, 0, IDEShell.IntelTab)

	assert.True(t, bp.IntelTabProf())
	assert.Equal(t, 2, IDEShell.IntelTab)

	assert.True(t, bp.FocusIntelligence())
	assert.Equal(t, layout.PanelIntelligence, IDEShell.Config.Focus)
	assert.True(t, bp.FocusIntelligence())
	assert.Equal(t, layout.PanelEditor, IDEShell.Config.Focus)

	assert.True(t, bp.FocusExplorer())
	assert.Equal(t, layout.PanelExplorer, IDEShell.Config.Focus)
	assert.True(t, bp.FocusExplorer())
	assert.Equal(t, layout.PanelEditor, IDEShell.Config.Focus)

	// Intelligence tab switching via 1/2/3 and ]/[ while focused
	IDEShell.Config.Focus = layout.PanelIntelligence
	IDEShell.IntelTab = 0
	assert.True(t, IDEShell.HandleEvent(tcell.NewEventKey(tcell.KeyRune, '2', tcell.ModNone, "")))
	assert.Equal(t, 1, IDEShell.IntelTab)
	assert.True(t, IDEShell.HandleEvent(tcell.NewEventKey(tcell.KeyRune, ']', tcell.ModNone, "")))
	assert.Equal(t, 2, IDEShell.IntelTab)
	assert.True(t, IDEShell.HandleEvent(tcell.NewEventKey(tcell.KeyRune, '[', tcell.ModNone, "")))
	assert.Equal(t, 1, IDEShell.IntelTab)
	assert.True(t, IDEShell.HandleEvent(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone, "")))
	assert.Equal(t, layout.PanelEditor, IDEShell.Config.Focus)

	// Ctrl-\, Ctrl-], Ctrl-^ work globally across sidebars without Alt/F-keys
	IDEShell.Config.Focus = layout.PanelExplorer
	assert.True(t, IDEShell.HandleEvent(tcell.NewEventKey(tcell.KeyCtrlRightSq, 0, tcell.ModNone, "")))
	assert.Equal(t, layout.PanelIntelligence, IDEShell.Config.Focus)
	prevTab := IDEShell.IntelTab
	assert.True(t, IDEShell.HandleEvent(tcell.NewEventKey(tcell.KeyCtrlCarat, 0, tcell.ModNone, "")))
	assert.Equal(t, (prevTab+1)%3, IDEShell.IntelTab)
	assert.True(t, IDEShell.HandleEvent(tcell.NewEventKey(tcell.KeyCtrlBackslash, 0, tcell.ModNone, "")))
	assert.Equal(t, layout.PanelExplorer, IDEShell.Config.Focus)
}

func TestDocsTabSearchUpDownAndEnter(t *testing.T) {
	tmp := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(tmp, "bind9"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(tmp, "libnftables1"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(tmp, "libnftnl11"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(tmp, "nftables"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "nftables", "README.Debian"), []byte("nftables docs\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "nftables", "copyright"), []byte("GPL\n"), 0o644))

	shell := NewIDEShell()
	shell.DocTree = explorer.NewTree(tmp)
	shell.ComputeLayout(120, 36, 1, 1)
	shell.Config.Focus = layout.PanelIntelligence
	shell.IntelTab = 1

	// Normal mode: Down + Enter expands bind9
	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone, "")))
	nodes := shell.DocTree.VisibleNodes()
	require.NotEmpty(t, nodes)
	assert.Equal(t, "bind9", nodes[0].Name)
	assert.True(t, nodes[0].Expanded)

	// Enter search mode via '/'
	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyRune, '/', tcell.ModNone, "")))
	assert.True(t, shell.docSearchMode)

	for _, ch := range "nft" {
		assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyRune, ch, tcell.ModNone, "")))
	}
	assert.Equal(t, "nft", shell.DocTree.Filter)
	filtered := shell.DocTree.VisibleNodes()
	require.Len(t, filtered, 3)
	assert.Equal(t, "nftables", filtered[2].Name)

	// Up/Down works inside docSearchMode
	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone, "")))
	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone, "")))
	assert.Equal(t, 2, shell.DocTree.Selected)
	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone, "")))
	assert.Equal(t, 1, shell.DocTree.Selected)
	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone, "")))
	assert.Equal(t, 2, shell.DocTree.Selected)

	// Enter in docSearchMode exits search mode, expands nftables, and reveals its children
	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone, "")))
	assert.False(t, shell.docSearchMode)
	assert.Equal(t, "", shell.DocTree.Filter)

	all := shell.DocTree.VisibleNodes()
	require.GreaterOrEqual(t, shell.DocTree.Selected, 0)
	require.Less(t, shell.DocTree.Selected, len(all))
	assert.Equal(t, "nftables", all[shell.DocTree.Selected].Name)
	assert.True(t, all[shell.DocTree.Selected].Expanded)

	// Next item under nftables is copyright (case-insensitive alphabetical order)
	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone, "")))
	assert.Equal(t, "copyright", all[shell.DocTree.Selected].Name)
}
