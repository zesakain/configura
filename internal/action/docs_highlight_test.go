package action

import (
	"testing"

	"github.com/micro-editor/micro/v2/internal/configura/docs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSharedHighlightAndFolding(t *testing.T) {
	md := "# Example\nUse `nginx -t`.\n\n```nginx\nserver {\n    listen 80;\n}\n```\n"
	entry := docs.DocEntry{Package: "nginx", Title: "README.md", Format: docs.FormatMarkdown}
	parsed := docs.ParseDocument(md, entry)
	require.NotNil(t, parsed)

	opts := DocRenderOptions{
		SyntaxHighlighting: true,
		LineNumbers:        true,
		CodeFolding:        true,
		InlineCode:         true,
		AutoDetect:         true,
	}

	lines := BuildRenderedDocLines(parsed, opts)
	require.NotEmpty(t, lines)

	// Highlighting nginx code block produces non-empty matches via shared pkg/highlight
	matches := HighlightCodeLines("nginx", []string{"server {", "    listen 80;", "}"})
	require.Len(t, matches, 3)

	// Toggle folding on the code block
	for i := range parsed.Blocks {
		if parsed.Blocks[i].Kind == docs.BlockCode {
			parsed.Blocks[i].Folded = true
		}
	}
	foldedLines := BuildRenderedDocLines(parsed, opts)
	assert.Less(t, len(foldedLines), len(lines))
}
