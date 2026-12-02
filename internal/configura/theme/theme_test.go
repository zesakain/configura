package theme

import (
	"testing"

	"github.com/micro-editor/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThemeRegistryAndSwitching(t *testing.T) {
	expected := []string{
		"cyberpunk-neon",
		"midnight-purple",
		"matrix-green",
		"synthwave",
		"monochrome",
		"classic-terminal",
	}

	for _, id := range expected {
		th, ok := DefaultRegistry.Get(id)
		require.True(t, ok, "expected theme %s", id)
		assert.Equal(t, id, th.ID)
	}

	assert.Equal(t, "cyberpunk-neon", DefaultRegistry.Active().ID)

	th, err := DefaultRegistry.SetActive("matrix-green")
	require.NoError(t, err)
	assert.Equal(t, "matrix-green", th.ID)
	assert.Equal(t, "matrix-green", DefaultRegistry.Active().ID)

	_, err = DefaultRegistry.SetActive("unknown-theme")
	assert.Error(t, err)

	// Restore default
	_, err = DefaultRegistry.SetActive("cyberpunk-neon")
	require.NoError(t, err)

	// Colorscheme sync
	cs := make(map[string]tcell.Style)
	DefaultRegistry.Active().ApplyToColorscheme(cs)
	assert.Contains(t, cs, "statusline")
	assert.Contains(t, cs, "tabbar.active")
}

func TestGlyphFallbacks(t *testing.T) {
	DefaultRegistry.SetASCII(false)
	assert.Equal(t, "◈", DefaultRegistry.Glyphs().Brand)

	DefaultRegistry.SetASCII(true)
	assert.Equal(t, "*", DefaultRegistry.Glyphs().Brand)

	DefaultRegistry.SetASCII(false)
}
