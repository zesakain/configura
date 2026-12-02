package action

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/configura/completion"
	"github.com/micro-editor/micro/v2/internal/configura/theme"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/micro-editor/tcell/v2"
)

// CompletionPopupState manages the native inline completion popup and documentation preview.
type CompletionPopupState struct {
	Active       bool
	manual       bool
	navigated    bool
	pane         *BufPane
	items        []completion.Item
	selected     int
	scroll       int
	maxVisible   int
	showDocs     bool
	replaceStart buffer.Loc
	replaceEnd   buffer.Loc
}

// CompletionPopup is the global inline completion popup overlay instance.
var CompletionPopup = &CompletionPopupState{}

// Open triggers context-aware completion manually at the active cursor.
func (cp *CompletionPopupState) Open(bp *BufPane, notifyEmpty bool) bool {
	return cp.openWithMode(bp, true, notifyEmpty)
}

// AutoTrigger opens or updates inline completion automatically while typing.
func (cp *CompletionPopupState) AutoTrigger(bp *BufPane) bool {
	if bp == nil || bp.Buf == nil {
		return false
	}
	if auto, ok := bp.Buf.Settings["configura.autocompletion"].(bool); ok && !auto {
		return false
	}
	return cp.openWithMode(bp, false, false)
}

// AutoTriggerAfterDelimiter opens inline completion after a space, '=', or ':'
// only when the provider returns parameter/value suggestions for the preceding keyword.
func (cp *CompletionPopupState) AutoTriggerAfterDelimiter(bp *BufPane, r rune) bool {
	if bp == nil || bp.Buf == nil || !completion.IsValueDelimiter(r) {
		cp.Close()
		return false
	}
	if auto, ok := bp.Buf.Settings["configura.autocompletion"].(bool); ok && !auto {
		cp.Close()
		return false
	}
	opts := bp.Buf.CompletionOptions()
	if !opts.Enabled {
		cp.Close()
		return false
	}
	opts.MinPrefix = 0
	ctx, res := bp.Buf.CompleteAtCursorWithOptions(opts)
	if strings.TrimSpace(ctx.BeforeCursor) == "" || !isContextualValueResult(res) {
		cp.Close()
		return false
	}
	cp.activate(bp, ctx, res, opts, false)
	return true
}

func isContextualValueResult(res completion.Result) bool {
	for _, it := range res.Items {
		switch it.Kind {
		case completion.KindValue, completion.KindType, completion.KindHook, completion.KindPolicy, completion.KindVerdict, completion.KindProperty:
			return true
		}
	}
	return false
}

func (cp *CompletionPopupState) openWithMode(bp *BufPane, manual, notifyEmpty bool) bool {
	if bp == nil || bp.Buf == nil {
		return false
	}

	opts := bp.Buf.CompletionOptions()
	if !opts.Enabled {
		if notifyEmpty && InfoBar != nil {
			InfoBar.Message("Configura completion is disabled")
		}
		return false
	}
	if manual {
		opts.MinPrefix = 0
	}

	ctx, res := bp.Buf.CompleteAtCursorWithOptions(opts)
	if !manual && opts.MinPrefix > 0 && len([]rune(ctx.Prefix)) < opts.MinPrefix {
		if strings.TrimSpace(ctx.BeforeCursor) != "" {
			valOpts := opts
			valOpts.MinPrefix = 0
			vCtx, vRes := bp.Buf.CompleteAtCursorWithOptions(valOpts)
			if isContextualValueResult(vRes) {
				ctx, res = vCtx, vRes
			} else {
				cp.Close()
				return false
			}
		} else {
			cp.Close()
			return false
		}
	}
	if len(res.Items) == 0 {
		cp.Close()
		if notifyEmpty && InfoBar != nil {
			InfoBar.Message("No completions for ", bp.Buf.ProfileDisplay())
		}
		return false
	}

	cp.activate(bp, ctx, res, opts, manual)
	return true
}

func (cp *CompletionPopupState) activate(bp *BufPane, ctx completion.Context, res completion.Result, opts completion.Options, manual bool) {
	c := bp.Buf.GetActiveCursor()
	cp.Active = true
	cp.manual = manual
	cp.navigated = false
	cp.pane = bp
	cp.items = res.Items
	cp.selected = 0
	cp.scroll = 0
	cp.maxVisible = opts.MaxVisible
	if cp.maxVisible <= 0 {
		cp.maxVisible = 10
	}
	cp.showDocs = opts.ShowDocs
	cp.replaceStart = buffer.Loc{X: ctx.ReplaceStartCol, Y: c.Y}
	cp.replaceEnd = buffer.Loc{X: ctx.ReplaceEndCol, Y: c.Y}
}

// RefreshAfterEdit updates inline suggestions after the user types or deletes characters.
func (cp *CompletionPopupState) RefreshAfterEdit(bp *BufPane) {
	if !cp.Active || bp == nil || bp.Buf == nil {
		return
	}
	opts := bp.Buf.CompletionOptions()
	opts.MinPrefix = 0
	ctx, res := bp.Buf.CompleteAtCursorWithOptions(opts)
	keepEmptyPrefix := cp.manual || (strings.TrimSpace(ctx.BeforeCursor) != "" && isContextualValueResult(res))
	if (!keepEmptyPrefix && ctx.Prefix == "") || len(res.Items) == 0 {
		cp.Close()
		return
	}
	c := bp.Buf.GetActiveCursor()
	cp.items = res.Items
	cp.selected = 0
	cp.scroll = 0
	cp.navigated = false
	cp.replaceStart = buffer.Loc{X: ctx.ReplaceStartCol, Y: c.Y}
	cp.replaceEnd = buffer.Loc{X: ctx.ReplaceEndCol, Y: c.Y}
}

// Close dismisses the completion popup without modifying the buffer.
func (cp *CompletionPopupState) Close() {
	cp.Active = false
	cp.manual = false
	cp.navigated = false
	cp.pane = nil
	cp.items = nil
	cp.selected = 0
	cp.scroll = 0
}

func (cp *CompletionPopupState) move(delta int) {
	if len(cp.items) == 0 {
		cp.selected = 0
		return
	}
	cp.navigated = true
	cp.selected = (cp.selected + delta) % len(cp.items)
	if cp.selected < 0 {
		cp.selected += len(cp.items)
	}
}

// Accept inserts the currently selected completion item into the buffer (undo-safe).
func (cp *CompletionPopupState) Accept() bool {
	if !cp.Active || cp.pane == nil || cp.pane.Buf == nil {
		cp.Close()
		return false
	}
	if cp.selected < 0 || cp.selected >= len(cp.items) {
		cp.Close()
		return false
	}

	item := cp.items[cp.selected]
	start := cp.replaceStart
	end := cp.replaceEnd
	if item.ReplaceStartCol > 0 {
		start.X = item.ReplaceStartCol
	}
	if item.ReplaceEndCol > 0 {
		end.X = item.ReplaceEndCol
	}

	insert := item.InsertText
	if insert == "" {
		insert = item.Label
	}

	bp := cp.pane
	bp.Buf.Replace(start, end, insert)
	bp.Relocate()
	cp.Close()
	if !item.IsSnippet && (strings.HasSuffix(insert, " ") || strings.HasSuffix(insert, "=") || strings.HasSuffix(insert, ":")) {
		cp.AutoTriggerAfterDelimiter(bp, ' ')
	}
	return true
}

// HandleEvent processes keyboard events while the completion popup is visible.
// Returns true if the event was consumed by the popup, false if it should pass to the buffer.
func (cp *CompletionPopupState) HandleEvent(event tcell.Event) bool {
	if !cp.Active {
		return false
	}
	ke, ok := event.(*tcell.EventKey)
	if !ok {
		return false
	}

	switch ke.Key() {
	case tcell.KeyEsc, tcell.KeyCtrlC, tcell.KeyCtrlQ:
		cp.Close()
		return true
	case tcell.KeyTab:
		cp.Accept()
		return true
	case tcell.KeyEnter:
		if cp.navigated || cp.manual {
			cp.Accept()
			return true
		}
		// Preserve normal newline behavior when user did not explicitly pick an auto-suggestion.
		cp.Close()
		return false
	case tcell.KeyDown:
		cp.move(1)
		return true
	case tcell.KeyUp, tcell.KeyBacktab:
		cp.move(-1)
		return true
	case tcell.KeyPgDn:
		cp.move(5)
		return true
	case tcell.KeyPgUp:
		cp.move(-5)
		return true
	case tcell.KeyCtrlD:
		cp.showDocs = !cp.showDocs
		return true
	case tcell.KeyRune:
		r := ke.Rune()
		if !isCompletionTokenRune(r) {
			cp.Close()
		}
		return false
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		return false
	default:
		cp.Close()
		return false
	}
}

func isCompletionTokenRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' || r == '.'
}

// Display renders the cyberpunk inline completion popup and optional documentation near the cursor.
func (cp *CompletionPopupState) Display() {
	if !cp.Active || cp.pane == nil || cp.pane.Buf == nil || screen.Screen == nil || len(cp.items) == 0 {
		return
	}

	sw, sh := screen.Screen.Size()
	if sw < 20 || sh < 8 {
		return
	}

	view := cp.pane.BufView()
	maxPaneW := view.Width
	if maxPaneW <= 12 {
		maxPaneW = sw
	}

	visible := len(cp.items)
	if visible > cp.maxVisible {
		visible = cp.maxVisible
	}
	if visible > sh-5 {
		visible = sh - 5
	}
	if visible < 1 {
		visible = 1
	}

	if cp.selected < cp.scroll {
		cp.scroll = cp.selected
	} else if cp.selected >= cp.scroll+visible {
		cp.scroll = cp.selected - visible + 1
	}

	boxW := 54
	if maxPaneW-2 < boxW {
		boxW = maxPaneW - 2
	}
	if sw-4 < boxW {
		boxW = sw - 4
	}
	if boxW < 24 {
		boxW = 24
	}

	curItem := cp.items[cp.selected]
	hasDoc := cp.showDocs && curItem.Documentation != ""
	docLines := 0
	if hasDoc {
		docLines = 2
	}
	boxH := visible + 2 + docLines

	// Position near cursor, clamped to active pane and terminal bounds
	vloc := cp.pane.VLocFromLoc(cp.pane.Buf.GetActiveCursor().Loc)
	curScreenX := view.X + vloc.VisualX - view.StartCol
	curScreenY := view.Y + vloc.Row - view.StartLine.Row

	startX := curScreenX
	paneRight := view.X + view.Width
	if paneRight <= 0 || paneRight > sw {
		paneRight = sw
	}
	if startX+boxW >= paneRight {
		startX = paneRight - boxW - 1
	}
	if startX < view.X {
		startX = view.X
	}
	if startX < 0 {
		startX = 0
	}

	startY := curScreenY + 1
	if startY+boxH >= sh-1 {
		aboveY := curScreenY - boxH
		if aboveY >= view.Y && aboveY >= 0 {
			startY = aboveY
		} else {
			startY = sh - boxH - 1
			if startY < 0 {
				startY = 0
			}
		}
	}

	th := theme.DefaultRegistry.Active()
	gl := theme.DefaultRegistry.Glyphs()
	baseStyle := th.StylePanel()
	borderStyle := th.StyleBorder(true)
	headerStyle := th.StyleHeader()
	selStyle := th.StyleSelection()
	docStyle := th.StyleMuted()

	for y := 0; y < boxH; y++ {
		for x := 0; x < boxW; x++ {
			ch := ' '
			st := baseStyle
			if y == 0 || y == boxH-1 {
				ch = gl.BorderH
				st = borderStyle
			} else if x == 0 || x == boxW-1 {
				ch = gl.BorderV
				st = borderStyle
			}
			if x == 0 && y == 0 {
				ch = gl.CornerTL
			} else if x == boxW-1 && y == 0 {
				ch = gl.CornerTR
			} else if x == 0 && y == boxH-1 {
				ch = gl.CornerBL
			} else if x == boxW-1 && y == boxH-1 {
				ch = gl.CornerBR
			}
			screen.SetContent(startX+x, startY+y, ch, nil, st)
		}
	}

	title := fmt.Sprintf(" %s %s (%d/%d) ", gl.Brand, cp.pane.Buf.ProfileDisplay(), cp.selected+1, len(cp.items))
	drawClippedText(startX+2, startY, boxW-4, title, headerStyle)

	for row := 0; row < visible; row++ {
		idx := cp.scroll + row
		if idx >= len(cp.items) {
			break
		}
		it := cp.items[idx]
		y := startY + 1 + row
		st := baseStyle
		if idx == cp.selected {
			st = selStyle
			for x := 1; x < boxW-1; x++ {
				screen.SetContent(startX+x, y, ' ', nil, st)
			}
		}
		line := fmt.Sprintf("[%-4s] %-18s %s", shortKind(it.Kind), it.Label, it.Detail)
		drawClippedText(startX+2, y, boxW-4, line, st)
	}

	if hasDoc {
		sepY := startY + 1 + visible
		for x := 1; x < boxW-1; x++ {
			screen.SetContent(startX+x, sepY, gl.BorderH, nil, borderStyle)
		}
		drawClippedText(startX+2, sepY+1, boxW-4, curItem.Documentation, docStyle)
	}

	hint := " ↑/↓ Nav │ Tab Accept │ Esc Close │ Ctrl-d Docs "
	drawClippedText(startX+2, startY+boxH-1, boxW-4, hint, headerStyle)
}

func shortKind(k completion.Kind) string {
	switch k {
	case completion.KindKeyword:
		return "kw"
	case completion.KindDirective:
		return "dir"
	case completion.KindProperty:
		return "prop"
	case completion.KindValue:
		return "val"
	case completion.KindSnippet:
		return "snip"
	case completion.KindBlock:
		return "blk"
	case completion.KindType:
		return "type"
	case completion.KindHook:
		return "hook"
	case completion.KindPolicy:
		return "pol"
	case completion.KindVerdict:
		return "verd"
	case completion.KindSchema:
		return "schm"
	default:
		return "item"
	}
}

// ConfiguraComplete opens the Configura context-aware completion popup.
func (h *BufPane) ConfiguraComplete() bool {
	return CompletionPopup.Open(h, true)
}

// CompletionCmd implements `:completion [trigger|enable|disable|docs|status]`.
func (h *BufPane) CompletionCmd(args []string) {
	if len(args) == 0 {
		CompletionPopup.Open(h, true)
		return
	}

	switch strings.ToLower(args[0]) {
	case "trigger":
		CompletionPopup.Open(h, true)
	case "enable":
		h.Buf.Settings["configura.completion"] = true
		InfoBar.Message("Configura completion enabled")
	case "disable":
		h.Buf.Settings["configura.completion"] = false
		CompletionPopup.Close()
		InfoBar.Message("Configura completion disabled")
	case "docs":
		cur, _ := h.Buf.Settings["configura.completiondoc"].(bool)
		h.Buf.Settings["configura.completiondoc"] = !cur
		InfoBar.Message("Configura completion docs: ", !cur)
	case "status":
		opts := h.Buf.CompletionOptions()
		InfoBar.Message(fmt.Sprintf("Completion: enabled=%v max=%d fuzzy=%v docs=%v profile=%s",
			opts.Enabled, opts.MaxVisible, opts.Fuzzy, opts.ShowDocs, h.Buf.ProfileDisplay()))
	default:
		InfoBar.Error("Unknown completion subcommand: ", args[0])
	}
}

// CompletionComplete provides tab-completion for the `:completion` command.
func CompletionComplete(b *buffer.Buffer) ([]string, []string) {
	input, _ := b.GetArg()
	q := strings.ToLower(strings.TrimSpace(input))
	subcmds := []string{"trigger", "enable", "disable", "docs", "status"}
	var out []string
	for _, s := range subcmds {
		if q == "" || strings.HasPrefix(s, q) {
			out = append(out, s)
		}
	}
	return out, out
}
