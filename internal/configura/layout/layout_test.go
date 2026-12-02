package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestComputeDesktopAndResponsive(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ShowBottomPanel = true

	t.Run("desktop 120x36 shows all panels", func(t *testing.T) {
		l := Compute(120, 36, 1, 1, cfg)
		assert.True(t, l.TopBar.Visible)
		assert.True(t, l.TabBar.Visible)
		assert.True(t, l.Explorer.Visible)
		assert.True(t, l.Intelligence.Visible)
		assert.True(t, l.Bottom.Visible)
		assert.True(t, l.InfoBar.Visible)
		assert.Equal(t, 24, l.Explorer.W)
		assert.Equal(t, 30, l.Intelligence.W)
		assert.Equal(t, 120-24-30, l.Editor.W)
		assert.Equal(t, 36-1-1-7-1, l.Editor.H)
	})

	t.Run("narrow terminal 70x24 collapses sidebars", func(t *testing.T) {
		l := Compute(70, 24, 1, 1, cfg)
		assert.True(t, l.TopBar.Visible)
		assert.False(t, l.Intelligence.Visible)
		assert.True(t, l.Explorer.Visible) // 70 - 24 = 46 >= 32
		assert.GreaterOrEqual(t, l.Editor.W, minEditorWidth)
	})

	t.Run("very narrow terminal 45x18 collapses both sidebars", func(t *testing.T) {
		l := Compute(45, 18, 0, 1, cfg)
		assert.False(t, l.Explorer.Visible)
		assert.False(t, l.Intelligence.Visible)
		assert.Equal(t, 45, l.Editor.W)
	})

	t.Run("zen preset hides chrome", func(t *testing.T) {
		zen := ApplyPreset("zen", cfg)
		l := Compute(120, 36, 0, 1, zen)
		assert.False(t, l.TopBar.Visible)
		assert.False(t, l.Explorer.Visible)
		assert.False(t, l.Intelligence.Visible)
		assert.False(t, l.Bottom.Visible)
		assert.Equal(t, 120, l.Editor.W)
		assert.Equal(t, 35, l.Editor.H)
	})
}
