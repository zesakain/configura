package action

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/micro-editor/micro/v2/internal/config"
	"github.com/micro-editor/micro/v2/internal/configura/theme"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/micro-editor/tcell/v2"
)

// ThemeEditorState provides an interactive theme selector, live preview, and exporter.
type ThemeEditorState struct {
	Active       bool
	pane         *BufPane
	themes       []*theme.Theme
	selected     int
	scroll       int
	query        string
	prevThemeID  string
	boldEnabled  bool
	italicEnable bool
}

// ThemeEditor is the global interactive Theme Editor overlay.
var ThemeEditor = &ThemeEditorState{
	boldEnabled:  true,
	italicEnable: true,
}

// Open opens the interactive Theme Editor with live preview.
func (te *ThemeEditorState) Open(bp *BufPane) {
	te.Active = true
	te.pane = bp
	te.query = ""
	te.prevThemeID = theme.DefaultRegistry.Active().ID
	opts := theme.DefaultRegistry.Options()
	te.boldEnabled = opts.BoldEnabled
	te.italicEnable = opts.ItalicEnabled
	te.rebuild()
	for i, th := range te.themes {
		if th.ID == te.prevThemeID {
			te.selected = i
			break
		}
	}
}

// Close closes the Theme Editor.
func (te *ThemeEditorState) Close() {
	te.Active = false
	te.pane = nil
	te.query = ""
}

func (te *ThemeEditorState) rebuild() {
	q := strings.ToLower(strings.TrimSpace(te.query))
	all := theme.DefaultRegistry.List()
	te.themes = te.themes[:0]
	for _, th := range all {
		if q == "" || strings.Contains(strings.ToLower(th.ID+" "+th.Name+" "+th.Description), q) {
			te.themes = append(te.themes, th)
		}
	}
	if te.selected >= len(te.themes) {
		te.selected = len(te.themes) - 1
	}
	if te.selected < 0 {
		te.selected = 0
	}
}

func (te *ThemeEditorState) previewSelected() {
	if te.selected < 0 || te.selected >= len(te.themes) {
		return
	}
	th := te.themes[te.selected]
	_, _ = theme.DefaultRegistry.SetActive(th.ID)
	applyThemeEverywhere(th)
}

func applyThemeEverywhere(th *theme.Theme) {
	if th == nil {
		return
	}
	opts := theme.DefaultRegistry.Options()
	th.ApplyWithOptions(config.Colorscheme, &config.DefStyle, opts)
	// Clear cached docs highlighting so DocsExplorer re-renders in the new theme
	if DocsExplorer != nil && DocsExplorer.parsedDoc != nil {
		DocsExplorer.renderedLines = BuildRenderedDocLines(DocsExplorer.parsedDoc, CurrentDocRenderOptions())
	}
}

// HandleEvent processes keyboard input in the Theme Editor.
func (te *ThemeEditorState) HandleEvent(event tcell.Event) bool {
	if !te.Active {
		return false
	}
	ke, ok := event.(*tcell.EventKey)
	if !ok {
		return false
	}

	switch ke.Key() {
	case tcell.KeyEsc, tcell.KeyCtrlC, tcell.KeyCtrlQ:
		// Revert live preview back to previous theme
		if prev, err := theme.DefaultRegistry.SetActive(te.prevThemeID); err == nil {
			applyThemeEverywhere(prev)
		}
		te.Close()
		return true
	case tcell.KeyEnter:
		if te.selected >= 0 && te.selected < len(te.themes) {
			th := te.themes[te.selected]
			_, _ = theme.DefaultRegistry.SetActive(th.ID)
			applyThemeEverywhere(th)
			config.GlobalSettings["configura.theme"] = th.ID
			IDEShell.Log("Theme applied: " + th.Name)
			if InfoBar != nil {
				InfoBar.Message("Theme applied: ", th.Name)
			}
		}
		te.Close()
		return true
	case tcell.KeyUp:
		if len(te.themes) > 0 {
			te.selected = (te.selected - 1 + len(te.themes)) % len(te.themes)
			te.previewSelected()
		}
		return true
	case tcell.KeyDown, tcell.KeyTab:
		if len(te.themes) > 0 {
			te.selected = (te.selected + 1) % len(te.themes)
			te.previewSelected()
		}
		return true
	case tcell.KeyCtrlB:
		te.boldEnabled = !te.boldEnabled
		theme.DefaultRegistry.SetOptions(theme.StyleOptions{BoldEnabled: te.boldEnabled, ItalicEnabled: te.italicEnable})
		te.previewSelected()
		return true
	case tcell.KeyCtrlT:
		te.italicEnable = !te.italicEnable
		theme.DefaultRegistry.SetOptions(theme.StyleOptions{BoldEnabled: te.boldEnabled, ItalicEnabled: te.italicEnable})
		te.previewSelected()
		return true
	case tcell.KeyCtrlX:
		if te.selected >= 0 && te.selected < len(te.themes) && config.ConfigDir != "" {
			th := te.themes[te.selected]
			dir := filepath.Join(config.ConfigDir, "themes")
			_ = os.MkdirAll(dir, 0o755)
			outPath := filepath.Join(dir, th.ID+".toml")
			if err := os.WriteFile(outPath, []byte(theme.ExportThemeTOML(th)), 0o644); err == nil && InfoBar != nil {
				InfoBar.Message("Exported theme to ", outPath)
			}
		}
		return true
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if len(te.query) > 0 {
			r := []rune(te.query)
			te.query = string(r[:len(r)-1])
			te.rebuild()
			te.previewSelected()
		}
		return true
	case tcell.KeyRune:
		te.query += string(ke.Rune())
		te.rebuild()
		te.previewSelected()
		return true
	}
	return true
}

// Display renders the Theme Editor modal with live color swatches.
func (te *ThemeEditorState) Display() {
	if !te.Active || screen.Screen == nil {
		return
	}
	sw, sh := screen.Screen.Size()
	if sw < 36 || sh < 12 {
		return
	}
	boxW := 66
	if sw-4 < boxW {
		boxW = sw - 4
	}
	boxH := 18
	if sh-4 < boxH {
		boxH = sh - 4
	}
	startX := (sw - boxW) / 2
	startY := (sh - boxH) / 2

	th := theme.DefaultRegistry.Active()
	gl := theme.DefaultRegistry.Glyphs()
	fillRect(startX, startY, boxW, boxH, ' ', th.StylePanel())
	for x := 0; x < boxW; x++ {
		screen.SetContent(startX+x, startY, gl.BorderH, nil, th.StyleBorder(true))
		screen.SetContent(startX+x, startY+boxH-1, gl.BorderH, nil, th.StyleBorder(true))
	}
	for y := 0; y < boxH; y++ {
		screen.SetContent(startX, startY+y, gl.BorderV, nil, th.StyleBorder(true))
		screen.SetContent(startX+boxW-1, startY+y, gl.BorderV, nil, th.StyleBorder(true))
	}
	drawClippedText(startX+2, startY, boxW-4, fmt.Sprintf(" %s CONFIGURA THEME STUDIO [Bold:%v Italic:%v] ", gl.Brand, te.boldEnabled, te.italicEnable), th.StyleHeader())
	drawClippedText(startX+2, startY+1, boxW-4, "Filter: "+te.query+"_", th.StyleCyan())

	listH := boxH - 4
	if te.selected < te.scroll {
		te.scroll = te.selected
	} else if te.selected >= te.scroll+listH {
		te.scroll = te.selected - listH + 1
	}

	for r := 0; r < listH && te.scroll+r < len(te.themes); r++ {
		idx := te.scroll + r
		item := te.themes[idx]
		st := th.StylePanel()
		if idx == te.selected {
			st = th.StyleSelection()
			fillRect(startX+1, startY+2+r, boxW-2, 1, ' ', st)
		}
		tag := "  "
		if item.ID == te.prevThemeID {
			tag = "* "
		}
		drawClippedText(startX+2, startY+2+r, boxW-4, fmt.Sprintf("%s%-24s %s", tag, item.Name, item.Description), st)
	}

	// Swatch preview row
	sy := startY + boxH - 2
	drawClippedText(startX+2, sy, 10, "Keyword ", tcell.StyleDefault.Background(th.Palette.BgPanel).Foreground(th.Syntax.Keyword).Bold(te.boldEnabled))
	drawClippedText(startX+11, sy, 10, "\"String\" ", tcell.StyleDefault.Background(th.Palette.BgPanel).Foreground(th.Syntax.String))
	drawClippedText(startX+21, sy, 10, "#Comment ", tcell.StyleDefault.Background(th.Palette.BgPanel).Foreground(th.Syntax.Comment).Italic(te.italicEnable))
	drawClippedText(startX+31, sy, 10, "12345 ", tcell.StyleDefault.Background(th.Palette.BgPanel).Foreground(th.Syntax.Number))
	drawClippedText(startX+38, sy, 10, "Error", tcell.StyleDefault.Background(th.Palette.BgPanel).Foreground(th.Syntax.Error).Bold(te.boldEnabled))

	drawClippedText(startX+2, startY+boxH-1, boxW-4, " ↑/↓ Preview │ Enter Apply │ Ctrl-b Bold │ Ctrl-t Italic │ Ctrl-x Export │ Esc Revert ", th.StyleHeader())
}
