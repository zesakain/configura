package completion

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v2"
)

// YAMLSchemaNode describes an optional schema node for YAML completion.
type YAMLSchemaNode struct {
	Key         string
	Type        string
	Description string
	Enum        []string
	Children    map[string]*YAMLSchemaNode
}

// YAMLSchema holds a root schema tree for structured YAML completion.
type YAMLSchema struct {
	Name string
	Root map[string]*YAMLSchemaNode
}

// YAMLProvider provides indentation-aware and optional schema-aware completion for YAML.
type YAMLProvider struct {
	Schema *YAMLSchema
}

// NewYAMLProvider creates a YAMLProvider with an optional schema (may be nil).
func NewYAMLProvider(schema *YAMLSchema) *YAMLProvider {
	return &YAMLProvider{Schema: schema}
}

// ID returns the provider identifier.
func (p *YAMLProvider) ID() string {
	return "yaml"
}

type yamlIndentFrame struct {
	indent int
	key    string
}

type yamlParsedDoc struct {
	root          yaml.MapSlice
	valid         bool
	duplicateKeys []string
}

// Complete generates YAML completions based on indentation, parent key path,
// existing document structure, and optional schema metadata.
func (p *YAMLProvider) Complete(ctx Context) Result {
	doc := parseYAMLDocument(ctx.Lines)
	path, isValuePos, currentKey, isListItem := analyzeYAMLContext(ctx.Lines, ctx.LineNumber, ctx.BeforeCursor)

	var items []Item

	if isValuePos {
		items = p.completeValue(doc, path, currentKey)
	} else {
		items = p.completeKey(doc, path, ctx.LineNumber, isListItem)
	}

	return Result{
		Items:       items,
		ProviderID:  p.ID(),
		Diagnostics: doc.duplicateKeys,
	}
}

func parseYAMLDocument(lines []string) yamlParsedDoc {
	text := strings.Join(lines, "\n")
	var doc yamlParsedDoc
	var root yaml.MapSlice
	if err := yaml.Unmarshal([]byte(text), &root); err == nil {
		doc.root = root
		doc.valid = true
		doc.duplicateKeys = findDuplicateYAMLKeys(root, "")
	}
	return doc
}

func findDuplicateYAMLKeys(ms yaml.MapSlice, prefix string) []string {
	var dups []string
	seen := make(map[string]bool, len(ms))
	for _, item := range ms {
		k := fmt.Sprint(item.Key)
		full := k
		if prefix != "" {
			full = prefix + "." + k
		}
		if seen[k] {
			dups = append(dups, "duplicate YAML key: "+full)
		}
		seen[k] = true

		switch v := item.Value.(type) {
		case yaml.MapSlice:
			dups = append(dups, findDuplicateYAMLKeys(v, full)...)
		case []any:
			for _, elem := range v {
				if child, ok := elem.(yaml.MapSlice); ok {
					dups = append(dups, findDuplicateYAMLKeys(child, full+"[]")...)
				}
			}
		}
	}
	return dups
}

func analyzeYAMLContext(lines []string, curLine int, beforeCursor string) (path []string, isValuePos bool, currentKey string, isListItem bool) {
	trimmedBefore := strings.TrimSpace(beforeCursor)
	curIndent := leadingSpaces(beforeCursor)

	// Check if cursor is after "key:" on the current line.
	if colonIdx := strings.Index(trimmedBefore, ":"); colonIdx > 0 {
		rawKey := strings.TrimSpace(trimmedBefore[:colonIdx])
		rawKey = strings.TrimPrefix(rawKey, "- ")
		rawKey = strings.TrimSpace(rawKey)
		if rawKey != "" && !strings.ContainsAny(rawKey, " \t") {
			isValuePos = true
			currentKey = rawKey
		}
	}

	if strings.HasPrefix(trimmedBefore, "-") {
		isListItem = true
	}

	var stack []yamlIndentFrame
	limit := curLine
	if limit > len(lines) {
		limit = len(lines)
	}

	for i := 0; i < limit; i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || trimmed == "---" || trimmed == "..." {
			continue
		}

		indent := leadingSpaces(line)
		content := trimmed
		if strings.HasPrefix(content, "- ") {
			content = strings.TrimSpace(content[2:])
			indent += 2
		}

		colonIdx := strings.Index(content, ":")
		if colonIdx <= 0 {
			continue
		}
		key := strings.TrimSpace(content[:colonIdx])
		if key == "" {
			continue
		}

		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}

		afterColon := strings.TrimSpace(content[colonIdx+1:])
		if afterColon == "" || strings.HasPrefix(afterColon, "#") {
			stack = append(stack, yamlIndentFrame{indent: indent, key: key})
		}
	}

	// Pop frames that are at or deeper than the current cursor indentation.
	effectiveIndent := curIndent
	if isListItem && strings.HasPrefix(trimmedBefore, "- ") {
		effectiveIndent += 2
	}
	for len(stack) > 0 && stack[len(stack)-1].indent >= effectiveIndent {
		stack = stack[:len(stack)-1]
	}

	path = make([]string, len(stack))
	for i, f := range stack {
		path[i] = f.key
	}
	return path, isValuePos, currentKey, isListItem
}

func leadingSpaces(s string) int {
	count := 0
	for _, r := range s {
		if r == ' ' {
			count++
		} else if r == '\t' {
			count += 2
		} else {
			break
		}
	}
	return count
}

func (p *YAMLProvider) lookupSchemaNode(path []string) *YAMLSchemaNode {
	if p.Schema == nil || len(p.Schema.Root) == 0 {
		return nil
	}
	if len(path) == 0 {
		return &YAMLSchemaNode{Children: p.Schema.Root}
	}

	curMap := p.Schema.Root
	var node *YAMLSchemaNode
	for _, seg := range path {
		if curMap == nil {
			return nil
		}
		var ok bool
		node, ok = curMap[seg]
		if !ok || node == nil {
			return nil
		}
		curMap = node.Children
	}
	return node
}

func (p *YAMLProvider) completeKey(doc yamlParsedDoc, path []string, curLine int, isListItem bool) []Item {
	var items []Item
	existing := existingKeysAtPath(doc.root, path)

	// 1. Schema-based keys if schema is attached.
	if node := p.lookupSchemaNode(path); node != nil && len(node.Children) > 0 {
		for k, child := range node.Children {
			if existing[k] {
				continue
			}
			insert := k + ": "
			if child.Type == "map" || child.Type == "object" {
				insert = k + ":\n  "
			} else if child.Type == "list" || child.Type == "array" {
				insert = k + ":\n  - "
			}
			items = append(items, Item{
				Label:         k,
				InsertText:    insert,
				Detail:        fmt.Sprintf("schema (%s)", child.Type),
				Documentation: child.Description,
				Kind:          KindSchema,
				Priority:      95,
			})
		}
	}

	// 2. Sibling keys from other items in the same list-of-maps in the document.
	if doc.valid && len(path) > 0 {
		for _, k := range collectListSiblingKeys(doc.root, path) {
			if existing[k] {
				continue
			}
			items = append(items, Item{
				Label:         k,
				InsertText:    k + ": ",
				Detail:        "sibling key in document",
				Documentation: "Key used in another mapping under " + strings.Join(path, "."),
				Kind:          KindProperty,
				Priority:      70,
			})
		}
	}

	// 3. Generic YAML directives/structures when at root or list context.
	if len(path) == 0 && curLine == 0 {
		items = append(items, Item{
			Label:         "---",
			InsertText:    "---\n",
			Detail:        "YAML document start",
			Documentation: "Marks the beginning of a YAML document.",
			Kind:          KindDirective,
			Priority:      60,
		})
	}
	if len(items) == 0 && !isListItem {
		items = append(items,
			Item{Label: "key: value", InsertText: "key: ", Detail: "YAML mapping entry", Documentation: "Defines a key-value mapping pair.", Kind: KindSnippet, Priority: 40, IsSnippet: true},
			Item{Label: "- item", InsertText: "- ", Detail: "YAML sequence item", Documentation: "Starts a list/sequence element.", Kind: KindSnippet, Priority: 35, IsSnippet: true},
		)
	}

	return items
}

func (p *YAMLProvider) completeValue(doc yamlParsedDoc, path []string, key string) []Item {
	var items []Item

	// 1. Schema enum/type suggestions if available.
	fullPath := append(append([]string{}, path...), key)
	if node := p.lookupSchemaNode(fullPath); node != nil {
		for _, val := range node.Enum {
			items = append(items, Item{
				Label:         val,
				Detail:        "allowed value",
				Documentation: node.Description,
				Kind:          KindValue,
				Priority:      95,
			})
		}
		if node.Type == "bool" || node.Type == "boolean" {
			items = append(items, yamlBoolItems...)
			return items
		}
		if len(items) > 0 {
			return items
		}
	}

	// 2. Generic YAML value literals.
	items = append(items, yamlBoolItems...)
	items = append(items,
		Item{Label: "null", Detail: "YAML null", Documentation: "Represents an empty/null value.", Kind: KindValue, Priority: 55},
		Item{Label: "[]", Detail: "Empty list", Documentation: "Inline empty YAML sequence.", Kind: KindValue, Priority: 45},
		Item{Label: "{}", Detail: "Empty map", Documentation: "Inline empty YAML mapping.", Kind: KindValue, Priority: 40},
	)
	return items
}

var yamlBoolItems = []Item{
	{Label: "true", Detail: "YAML boolean", Documentation: "Boolean true value.", Kind: KindValue, Priority: 80},
	{Label: "false", Detail: "YAML boolean", Documentation: "Boolean false value.", Kind: KindValue, Priority: 78},
}

func existingKeysAtPath(root yaml.MapSlice, path []string) map[string]bool {
	out := make(map[string]bool)
	cur := root
	for _, seg := range path {
		found := false
		for _, item := range cur {
			if fmt.Sprint(item.Key) == seg {
				if next, ok := item.Value.(yaml.MapSlice); ok {
					cur = next
					found = true
				}
				break
			}
		}
		if !found {
			return out
		}
	}
	for _, item := range cur {
		out[fmt.Sprint(item.Key)] = true
	}
	return out
}

func collectListSiblingKeys(root yaml.MapSlice, path []string) []string {
	var cur any = root
	for _, seg := range path {
		ms, ok := cur.(yaml.MapSlice)
		if !ok {
			return nil
		}
		matched := false
		for _, item := range ms {
			if fmt.Sprint(item.Key) == seg {
				cur = item.Value
				matched = true
				break
			}
		}
		if !matched {
			return nil
		}
	}

	list, ok := cur.([]any)
	if !ok {
		return nil
	}

	seen := make(map[string]bool)
	var keys []string
	for _, elem := range list {
		if m, ok := elem.(yaml.MapSlice); ok {
			for _, item := range m {
				k := fmt.Sprint(item.Key)
				if !seen[k] {
					seen[k] = true
					keys = append(keys, k)
				}
			}
		}
	}
	return keys
}
