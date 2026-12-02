package completion

import "strings"

// JSONProvider provides structural completion for JSON / JSON5 documents.
type JSONProvider struct{}

// NewJSONProvider creates a new JSONProvider.
func NewJSONProvider() *JSONProvider {
	return &JSONProvider{}
}

// ID returns the provider identifier.
func (p *JSONProvider) ID() string {
	return "json"
}

// Complete suggests valid JSON values or structural templates based on cursor context.
func (p *JSONProvider) Complete(ctx Context) Result {
	before := strings.TrimSpace(strings.TrimSuffix(ctx.BeforeCursor, ctx.Prefix))
	var items []Item

	if strings.HasSuffix(before, ":") || strings.HasSuffix(before, "[") || strings.HasSuffix(before, ",") && inJSONArray(ctx.Lines, ctx.LineNumber, ctx.BeforeCursor) {
		items = []Item{
			{Label: "true", Detail: "JSON boolean true", Kind: KindValue, Priority: 90},
			{Label: "false", Detail: "JSON boolean false", Kind: KindValue, Priority: 88},
			{Label: "null", Detail: "JSON null", Kind: KindValue, Priority: 85},
			{Label: "{}", InsertText: "{\n\t\n}", Detail: "Empty JSON object", Kind: KindSnippet, Priority: 80, IsSnippet: true},
			{Label: "[]", InsertText: "[\n\t\n]", Detail: "Empty JSON array", Kind: KindSnippet, Priority: 78, IsSnippet: true},
		}
	} else {
		items = []Item{
			{Label: "\"key\": value", InsertText: "\"\": ", Detail: "JSON object property", Documentation: "Inserts a quoted key-value entry.", Kind: KindSnippet, Priority: 85, IsSnippet: true},
		}
	}

	return Result{Items: items, ProviderID: p.ID()}
}

func inJSONArray(lines []string, curLine int, beforeCursor string) bool {
	var stack []rune
	limit := curLine
	if limit >= len(lines) {
		limit = len(lines) - 1
	}
	for i := 0; i <= limit; i++ {
		l := ""
		if i < len(lines) {
			l = lines[i]
		}
		if i == curLine {
			l = beforeCursor
		}
		inStr := false
		esc := false
		for _, r := range l {
			if esc {
				esc = false
				continue
			}
			if r == '\\' && inStr {
				esc = true
				continue
			}
			if r == '"' {
				inStr = !inStr
				continue
			}
			if inStr {
				continue
			}
			switch r {
			case '{', '[':
				stack = append(stack, r)
			case '}', ']':
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
			}
		}
	}
	return len(stack) > 0 && stack[len(stack)-1] == '['
}

// TOMLProvider provides structural completion for TOML configuration files.
type TOMLProvider struct{}

// NewTOMLProvider creates a new TOMLProvider.
func NewTOMLProvider() *TOMLProvider {
	return &TOMLProvider{}
}

// ID returns the provider identifier.
func (p *TOMLProvider) ID() string {
	return "toml"
}

// Complete suggests TOML values after '=' or section/key templates at line start.
func (p *TOMLProvider) Complete(ctx Context) Result {
	before := strings.TrimSpace(strings.TrimSuffix(ctx.BeforeCursor, ctx.Prefix))
	var items []Item

	if strings.HasSuffix(before, "=") {
		items = []Item{
			{Label: "true", Detail: "TOML boolean true", Kind: KindValue, Priority: 90},
			{Label: "false", Detail: "TOML boolean false", Kind: KindValue, Priority: 88},
			{Label: "[]", Detail: "TOML array", Kind: KindValue, Priority: 82},
			{Label: "{}", Detail: "TOML inline table", Kind: KindValue, Priority: 78},
		}
	} else {
		items = []Item{
			{Label: "[section]", InsertText: "[section]\n", Detail: "TOML table header", Documentation: "Starts a named TOML table section.", Kind: KindBlock, Priority: 85, IsSnippet: true},
			{Label: "[[array]]", InsertText: "[[items]]\n", Detail: "TOML array of tables", Documentation: "Starts an array-of-tables entry.", Kind: KindBlock, Priority: 80, IsSnippet: true},
			{Label: "key = value", InsertText: "key = \"\"", Detail: "TOML key-value pair", Kind: KindSnippet, Priority: 75, IsSnippet: true},
		}
	}

	return Result{Items: items, ProviderID: p.ID()}
}
