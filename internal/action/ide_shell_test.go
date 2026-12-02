package action

import (
	"testing"

	"github.com/micro-editor/micro/v2/internal/configura/layout"
	"github.com/micro-editor/tcell/v2"
	"github.com/stretchr/testify/assert"
)

func TestIDEShellFocusAndPanelSwitching(t *testing.T) {
	shell := NewIDEShell()
	shell.ComputeLayout(120, 36, 1, 1)
	assert.True(t, shell.Layout.TopBar.Visible)
	assert.True(t, shell.Layout.Explorer.Visible)
	assert.True(t, shell.Layout.Intelligence.Visible)

	// Focus Intelligence Sidebar and cycle tabs
	shell.Config.Focus = layout.PanelIntelligence
	assert.Equal(t, 0, shell.IntelTab)
	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone, "")))
	assert.Equal(t, 1, shell.IntelTab)

	// Escape returns focus to editor
	assert.True(t, shell.HandleEvent(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone, "")))
	assert.Equal(t, layout.PanelEditor, shell.Config.Focus)
}
