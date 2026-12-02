package diagnostics

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnalyzeProfiles(t *testing.T) {
	t.Run("nftables typo and unclosed brace", func(t *testing.T) {
		lines := []string{
			"table inet filter {",
			"    chain input {",
			"        accpet",
			"    }",
		}
		diags := Analyze("nftables", lines)
		require.Len(t, diags, 2)
		assert.Equal(t, "unclosed-brace", diags[0].Code)
		assert.Equal(t, "nft-typo", diags[1].Code)
		require.NotNil(t, diags[1].Fix)
		assert.Equal(t, "accept", diags[1].Fix.NewText)
	})

	t.Run("yaml tab indent and duplicate key", func(t *testing.T) {
		lines := []string{
			"a: 1",
			"a: 2",
			"\tb: 3",
		}
		diags := Analyze("yaml", lines)
		require.NotEmpty(t, diags)
		assert.Equal(t, "yaml-tab-indent", diags[0].Code)
	})

	t.Run("json syntax error", func(t *testing.T) {
		lines := []string{
			"{",
			`  "key": true,`,
			"}",
		}
		diags := Analyze("json", lines)
		require.Len(t, diags, 1)
		assert.Equal(t, "json-syntax", diags[0].Code)
	})

	t.Run("nginx missing semicolon", func(t *testing.T) {
		lines := []string{
			"server {",
			"    listen 80",
			"}",
		}
		diags := Analyze("nginx", lines)
		require.Len(t, diags, 1)
		assert.Equal(t, "nginx-missing-semicolon", diags[0].Code)
		require.NotNil(t, diags[0].Fix)
		assert.Equal(t, ";", diags[0].Fix.NewText)
	})

	t.Run("wireguard unknown key in section", func(t *testing.T) {
		lines := []string{
			"[Interface]",
			"PrivatKey = abc",
		}
		diags := Analyze("wireguard", lines)
		require.Len(t, diags, 1)
		assert.Equal(t, "wg-unknown-key", diags[0].Code)
	})

	t.Run("haproxy and ifupdown typos", func(t *testing.T) {
		haDiags := Analyze("haproxy", []string{"    default_backned web_servers"})
		require.Len(t, haDiags, 1)
		assert.Equal(t, "default_backend", haDiags[0].Fix.NewText)

		ifDiags := Analyze("ifupdown", []string{"    gatway 10.0.1.254"})
		require.Len(t, ifDiags, 1)
		assert.Equal(t, "gateway", ifDiags[0].Fix.NewText)
	})
}
