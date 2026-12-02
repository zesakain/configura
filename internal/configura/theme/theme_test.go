package theme

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/micro-editor/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThemeRegistryAndAllBuiltins(t *testing.T) {
	expected := []string{
		"cyberpunk-neon",
		"tokyo-night",
		"dracula",
		"catppuccin-mocha",
		"nord",
		"gruvbox-dark",
		"monokai",
		"solarized-dark",
		"matrix-green",
		"minimal-dark",
		"midnight-purple",
		"classic-terminal",
	}

	for _, id := range expected {
		th, ok := DefaultRegistry.Get(id)
		require.True(t, ok, "expected theme %s", id)
		assert.Equal(t, id, th.ID)
		assert.NotEmpty(t, th.Name)
	}

	assert.Equal(t, "cyberpunk-neon", DefaultRegistry.Active().ID)

	th, err := DefaultRegistry.SetActive("tokyo-night")
	require.NoError(t, err)
	assert.Equal(t, "tokyo-night", th.ID)

	_, err = DefaultRegistry.SetActive("unknown-theme")
	assert.Error(t, err)

	// Restore default
	_, err = DefaultRegistry.SetActive("cyberpunk-neon")
	require.NoError(t, err)

	// Unified UI + Syntax colorscheme sync
	cs := make(map[string]tcell.Style)
	var defStyle tcell.Style
	DefaultRegistry.Active().ApplyWithOptions(cs, &defStyle, StyleOptions{BoldEnabled: true, ItalicEnabled: true})
	assert.Contains(t, cs, "statusline")
	assert.Contains(t, cs, "tabbar.active")
	assert.Contains(t, cs, "statement")
	assert.Contains(t, cs, "constant.string")
	assert.Contains(t, cs, "comment")
	assert.Contains(t, cs, "error")
}

func TestManifestImportExportAndValidation(t *testing.T) {
	src := `
[theme]
name = "Neon Test"
variant = "dark"
description = "Custom test theme"

[colors.ui]
editor_background = "#101321"
editor_foreground = "#D8E2F0"
cursor = "#00E5FF"

[colors.syntax]
keyword = "#C792EA"
string = "#A6E3A1"
error = "#FF5370"
`
	th, err := ParseThemeTOML("neon-test", src)
	require.NoError(t, err)
	assert.Equal(t, "Neon Test", th.Name)
	assert.True(t, th.Custom)

	// Export and re-import roundtrip
	exported := ExportThemeTOML(th)
	tmp := t.TempDir()
	path := filepath.Join(tmp, "neon-test.toml")
	require.NoError(t, os.WriteFile(path, []byte(exported), 0o644))

	reg := NewRegistry()
	imported, err := ImportThemeFile(reg, path)
	require.NoError(t, err)
	assert.Equal(t, "neon-test", imported.ID)

	// Reject invalid hex color
	_, err = ParseThemeTOML("bad", "[colors.ui]\ncursor = \"not-a-hex\"\n")
	assert.Error(t, err)

	// Reject invalid variant
	_, err = ParseThemeTOML("bad2", "[theme]\nvariant = \"neon\"\n")
	assert.Error(t, err)
}

func TestGlyphFallbacksAndColorCap(t *testing.T) {
	DefaultRegistry.SetASCII(false)
	assert.Equal(t, "◈", DefaultRegistry.Glyphs().Brand)
	DefaultRegistry.SetASCII(true)
	assert.Equal(t, "*", DefaultRegistry.Glyphs().Brand)
	DefaultRegistry.SetASCII(false)

	cap := DetectTerminalColorCap()
	assert.True(t, cap == Cap16Color || cap == Cap256Color || cap == CapTrueColor)
}
