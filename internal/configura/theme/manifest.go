package theme

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/micro-editor/tcell/v2"
)

var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// ParseThemeTOML parses a declarative Configura theme manifest ([theme], [colors.ui], [colors.syntax]).
func ParseThemeTOML(id, content string) (*Theme, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("theme id cannot be empty")
	}

	th := &Theme{
		ID:      strings.ToLower(strings.TrimSpace(id)),
		Name:    id,
		Variant: "dark",
		Custom:  true,
		Palette: cyberpunkNeonTheme.Palette,
		Syntax:  cyberpunkNeonTheme.Syntax,
	}

	section := ""
	for lineNo, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}
		eq := strings.Index(line, "=")
		if eq <= 0 {
			return nil, fmt.Errorf("line %d: expected key = value", lineNo+1)
		}
		k := strings.ToLower(strings.TrimSpace(line[:eq]))
		v := strings.TrimSpace(line[eq+1:])
		v = strings.Trim(v, `"'`)

		switch section {
		case "theme", "":
			switch k {
			case "name":
				th.Name = v
			case "variant":
				if v != "dark" && v != "light" {
					return nil, fmt.Errorf("line %d: invalid variant %q", lineNo+1, v)
				}
				th.Variant = v
			case "description":
				th.Description = v
			}
		case "colors.ui":
			if !hexColorRe.MatchString(v) {
				return nil, fmt.Errorf("line %d: invalid hex color %q for %s", lineNo+1, v, k)
			}
			c := tcell.GetColor(v)
			switch k {
			case "editor_background":
				th.Palette.BgPrimary = c
			case "editor_foreground":
				th.Palette.FgPrimary = c
			case "cursor", "accent_cyan":
				th.Palette.AccentCyan = c
				th.Palette.BorderActive = c
			case "selection":
				th.Palette.BgSelection = c
			case "sidebar_background":
				th.Palette.BgPanel = c
			case "panel_background":
				th.Palette.BgPanelAlt = c
			case "active_tab":
				th.Palette.AccentPurple = c
			case "border":
				th.Palette.Border = c
			case "muted":
				th.Palette.FgMuted = c
			}
		case "colors.syntax":
			if !hexColorRe.MatchString(v) {
				return nil, fmt.Errorf("line %d: invalid hex color %q for %s", lineNo+1, v, k)
			}
			c := tcell.GetColor(v)
			switch k {
			case "keyword":
				th.Syntax.Keyword = c
			case "string":
				th.Syntax.String = c
			case "number":
				th.Syntax.Number = c
			case "boolean":
				th.Syntax.Boolean = c
			case "comment":
				th.Syntax.Comment = c
			case "function":
				th.Syntax.Function = c
			case "operator":
				th.Syntax.Operator = c
			case "directive":
				th.Syntax.Directive = c
			case "type":
				th.Syntax.Type = c
			case "section":
				th.Syntax.Section = c
			case "error":
				th.Syntax.Error = c
				th.Palette.Error = c
			case "warning":
				th.Syntax.Warning = c
				th.Palette.Warning = c
			}
		}
	}

	if th.Name == "" {
		return nil, errors.New("theme name cannot be empty")
	}
	return th, nil
}

// ExportThemeTOML serializes a Theme to Configura's declarative TOML format.
func ExportThemeTOML(th *Theme) string {
	if th == nil {
		return ""
	}
	fmtHex := func(c tcell.Color) string {
		r, g, b := c.RGB()
		if r < 0 || g < 0 || b < 0 {
			return "#E6F1FF"
		}
		return fmt.Sprintf("#%02X%02X%02X", r, g, b)
	}
	return fmt.Sprintf(`[theme]
name = %q
variant = %q
description = %q

[colors.ui]
editor_background = %q
editor_foreground = %q
cursor = %q
selection = %q
sidebar_background = %q
panel_background = %q
active_tab = %q
border = %q
muted = %q

[colors.syntax]
keyword = %q
string = %q
number = %q
comment = %q
function = %q
operator = %q
directive = %q
section = %q
error = %q
warning = %q
`,
		th.Name, th.Variant, th.Description,
		fmtHex(th.Palette.BgPrimary), fmtHex(th.Palette.FgPrimary), fmtHex(th.Palette.AccentCyan),
		fmtHex(th.Palette.BgSelection), fmtHex(th.Palette.BgPanel), fmtHex(th.Palette.BgPanelAlt),
		fmtHex(th.Palette.AccentPurple), fmtHex(th.Palette.Border), fmtHex(th.Palette.FgMuted),
		fmtHex(th.Syntax.Keyword), fmtHex(th.Syntax.String), fmtHex(th.Syntax.Number),
		fmtHex(th.Syntax.Comment), fmtHex(th.Syntax.Function), fmtHex(th.Syntax.Operator),
		fmtHex(th.Syntax.Directive), fmtHex(th.Syntax.Section), fmtHex(th.Syntax.Error),
		fmtHex(th.Syntax.Warning),
	)
}

// ImportThemeFile loads and registers a custom theme manifest from disk.
func ImportThemeFile(r *Registry, path string) (*Theme, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	th, err := ParseThemeTOML(base, string(data))
	if err != nil {
		return nil, err
	}
	if err := r.Register(th); err != nil {
		return nil, err
	}
	return th, nil
}
