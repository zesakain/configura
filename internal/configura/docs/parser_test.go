package docs

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseDocumentAndLanguageDetection(t *testing.T) {
	md := "# Nginx Guide\nUse `nginx -t` to test.\n\n```nginx\nserver {\n    listen 80;\n}\n```\n\n```nft\ntable inet filter {\n    chain input {\n        type filter hook input priority 0; policy drop;\n    }\n}\n```\n\n```unknownlang\nsome data\n```\n"

	doc := ParseDocument(md, DocEntry{Package: "nginx", Title: "README.md", Format: FormatMarkdown})
	require.NotEmpty(t, doc.Blocks)

	var codeBlocks []Block
	for _, b := range doc.Blocks {
		if b.Kind == BlockCode {
			codeBlocks = append(codeBlocks, b)
		}
	}
	require.Len(t, codeBlocks, 3)

	assert.Equal(t, "nginx", codeBlocks[0].Detected.ProfileID)
	assert.Equal(t, "nginx", codeBlocks[0].Detected.SyntaxName)
	assert.Equal(t, "explicit", codeBlocks[0].Detected.Source)

	assert.Equal(t, "nftables", codeBlocks[1].Detected.ProfileID)
	assert.Equal(t, "nftables", codeBlocks[1].Detected.SyntaxName)

	assert.Equal(t, "default", codeBlocks[2].Detected.SyntaxName)
	assert.Equal(t, "plain", codeBlocks[2].Detected.Source)
}

func TestParseMalformedFenceAndInlineSpans(t *testing.T) {
	md := "Run `systemctl restart nginx` on `/etc/nftables.conf`.\n```yaml\nserver:\n  port: 8080\n"
	doc := ParseDocument(md, DocEntry{Format: FormatMarkdown})
	require.Len(t, doc.Blocks, 2)
	assert.Equal(t, BlockProse, doc.Blocks[0].Kind)
	assert.Equal(t, BlockCode, doc.Blocks[1].Kind)
	assert.Equal(t, "yaml", doc.Blocks[1].Detected.SyntaxName)

	spans := ParseInlineSpans(doc.Blocks[0].Lines[0])
	require.Len(t, spans, 5)
	assert.True(t, spans[1].IsCode)
	assert.Equal(t, "systemctl restart nginx", spans[1].Text)
	assert.True(t, spans[3].IsCode)
	assert.Equal(t, "/etc/nftables.conf", spans[3].Text)
}

func TestDetectLanguageByHeuristicsAndFallback(t *testing.T) {
	// Heuristic detection inside an unnamed snippet
	res := DetectLanguage("", []string{
		"table inet filter {",
		"    chain input {",
		"        type filter hook input priority 0; policy drop;",
		"    }",
		"}",
	}, DocEntry{Title: "example"})
	assert.Equal(t, "nftables", res.ProfileID)
	assert.Equal(t, "nftables", res.SyntaxName)

	// Ambiguous prose falls back to default/plain
	resPlain := DetectLanguage("", []string{"hello world", "just text"}, DocEntry{Title: "notes"})
	assert.Equal(t, "default", resPlain.SyntaxName)
	assert.Equal(t, 0, resPlain.Confidence)
}

func TestManPageExampleDetection(t *testing.T) {
	manText := "NAME\n       nft - tool\n\nEXAMPLES\n       table inet filter {\n           chain input {\n               type filter hook input priority 0;\n           }\n       }\n"
	doc := ParseDocument(manText, DocEntry{Package: "nft", Title: "nft.8", Format: FormatMan})
	var foundCode bool
	for _, b := range doc.Blocks {
		if b.Kind == BlockCode {
			foundCode = true
			assert.Equal(t, "nftables", b.Detected.ProfileID)
		}
	}
	assert.True(t, foundCode)
}
