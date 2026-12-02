package action

import (
	"fmt"
	"strings"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/configura/correction"
	"github.com/micro-editor/micro/v2/internal/configura/diagnostics"
	"github.com/micro-editor/micro/v2/internal/configura/theme"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/micro-editor/tcell/v2"
)

type quickFixOption struct {
	title    string
	detail   string
	line     int
	startCol int
	endCol   int
	newText  string
}

// QuickFixPopupState manages the inline quick-fix / typo-correction popup.
type QuickFixPopupState struct {
	Active   bool
	pane     *BufPane
	options  []quickFixOption
	selected int
}

// QuickFixPopup is the global quick-fix overlay instance.
var QuickFixPopup = &QuickFixPopupState{}

// Open collects quick fixes and typo corrections near the cursor and opens the popup.
func (qf *QuickFixPopupState) Open(bp *BufPane) bool {
	if bp == nil || bp.Buf == nil {
		return false
	}

	c := bp.Buf.GetActiveCursor()
	var opts []quickFixOption

	if corr, ok := bp.Buf.CheckCorrectionAtCursor(); ok {
		opts = append(opts, quickFixOption{
			title:    fmt.Sprintf("Replace %q -> %q", corr.Original, corr.Replacement),
			detail:   corr.Reason,
			line:     corr.Line,
			startCol: corr.StartCol,
			endCol:   corr.EndCol,
			newText:  corr.Replacement,
		})
	}

	for _, d := range bp.Buf.Diagnostics() {
		if d.Line == c.Y && d.Fix != nil {
			opts = append(opts, quickFixOption{
				title:    d.Fix.Title,
				detail:   d.Message,
				line:     d.Fix.Line,
				startCol: d.Fix.StartCol,
				endCol:   d.Fix.EndCol,
				newText:  d.Fix.NewText,
			})
		}
	}

	if len(opts) == 0 {
		if InfoBar != nil {
			InfoBar.Message("No quick fixes available at cursor")
		}
		return false
	}

	qf.Active = true
	qf.pane = bp
	qf.options = opts
	qf.selected = 0
	return true
}

// Close dismisses the quick-fix popup.
func (qf *QuickFixPopupState) Close() {
	qf.Active = false
	qf.pane = nil
	qf.options = nil
	qf.selected = 0
}

// Apply applies the selected quick fix (undo-safe via Buffer.Replace).
func (qf *QuickFixPopupState) Apply() bool {
	if !qf.Active || qf.pane == nil || qf.pane.Buf == nil || qf.selected < 0 || qf.selected >= len(qf.options) {
		qf.Close()
		return false
	}
	opt := qf.options[qf.selected]
	start := buffer.Loc{X: opt.startCol, Y: opt.line}
	end := buffer.Loc{X: opt.endCol, Y: opt.line}
	qf.pane.Buf.Replace(start, end, opt.newText)
	qf.pane.Relocate()
	IDEShell.Log("Applied quick fix: " + opt.title)
	qf.Close()
	return true
}

// HandleEvent processes keyboard events while the quick-fix popup is open.
func (qf *QuickFixPopupState) HandleEvent(event tcell.Event) bool {
	if !qf.Active {
		return false
	}
	ke, ok := event.(*tcell.EventKey)
	if !ok {
		return false
	}
	switch ke.Key() {
	case tcell.KeyEsc, tcell.KeyCtrlC, tcell.KeyCtrlQ:
		qf.Close()
		return true
	case tcell.KeyEnter, tcell.KeyTab:
		qf.Apply()
		return true
	case tcell.KeyUp:
		if len(qf.options) > 0 {
			qf.selected = (qf.selected - 1 + len(qf.options)) % len(qf.options)
		}
		return true
	case tcell.KeyDown:
		if len(qf.options) > 0 {
			qf.selected = (qf.selected + 1) % len(qf.options)
		}
		return true
	default:
		qf.Close()
		return false
	}
}

// Display renders the quick-fix popup near the cursor.
func (qf *QuickFixPopupState) Display() {
	if !qf.Active || qf.pane == nil || qf.pane.Buf == nil || screen.Screen == nil || len(qf.options) == 0 {
		return
	}
	sw, sh := screen.Screen.Size()
	if sw < 24 || sh < 8 {
		return
	}

	boxW := 52
	if sw-4 < boxW {
		boxW = sw - 4
	}
	boxH := len(qf.options) + 3

	view := qf.pane.BufView()
	vloc := qf.pane.VLocFromLoc(qf.pane.Buf.GetActiveCursor().Loc)
	startX := view.X + vloc.VisualX - view.StartCol
	if startX+boxW >= sw {
		startX = sw - boxW - 1
	}
	if startX < 0 {
		startX = 0
	}
	startY := view.Y + vloc.Row - view.StartLine.Row + 1
	if startY+boxH >= sh-1 {
		startY = sh - boxH - 1
		if startY < 0 {
			startY = 0
		}
	}

	th := theme.DefaultRegistry.Active()
	gl := theme.DefaultRegistry.Glyphs()
	baseStyle := th.StylePanel()
	borderStyle := th.StyleBorder(true)
	headerStyle := th.StyleHeader()
	selStyle := th.StyleSelection()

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

	drawClippedText(startX+2, startY, boxW-4, " "+gl.Brand+" Quick Fix ", headerStyle)
	for i, opt := range qf.options {
		y := startY + 1 + i
		st := baseStyle
		if i == qf.selected {
			st = selStyle
			fillRect(startX+1, y, boxW-2, 1, ' ', st)
		}
		drawClippedText(startX+2, y, boxW-4, opt.title, st)
	}
	drawClippedText(startX+2, startY+boxH-2, boxW-4, qf.options[qf.selected].detail, th.StyleMuted())
	drawClippedText(startX+2, startY+boxH-1, boxW-4, " Enter/Tab Apply │ Esc Dismiss ", headerStyle)
}

// ConfiguraQuickFix opens the inline quick-fix popup.
func (h *BufPane) ConfiguraQuickFix() bool {
	return QuickFixPopup.Open(h)
}

// QuickFixCmd implements `:quickfix` / `:fix`.
func (h *BufPane) QuickFixCmd(args []string) {
	QuickFixPopup.Open(h)
}

// DiagnosticsCmd implements `:diagnostics` / `:problems`.
func (h *BufPane) DiagnosticsCmd(args []string) {
	diags := h.Buf.Diagnostics()
	IDEShell.Config.ShowBottomPanel = true
	IDEShell.BottomTab = 1
	if Tabs != nil {
		Tabs.Resize()
	}
	if len(diags) == 0 {
		InfoBar.Message("No diagnostics found for ", h.Buf.ProfileDisplay())
		return
	}
	errs, warns := 0, 0
	for _, d := range diags {
		if d.Severity == diagnostics.SeverityError {
			errs++
		} else if d.Severity == diagnostics.SeverityWarning {
			warns++
		}
	}
	InfoBar.Message(fmt.Sprintf("Diagnostics (%s): %d errors, %d warnings", h.Buf.ProfileDisplay(), errs, warns))
}

// CorrectionCmd implements `:correction [off|suggest|smart_auto]`.
func (h *BufPane) CorrectionCmd(args []string) {
	if len(args) == 0 {
		InfoBar.Message("Correction mode: ", string(h.Buf.CorrectionMode()))
		return
	}
	mode := correction.Mode(strings.ToLower(args[0]))
	switch mode {
	case correction.ModeOff, correction.ModeSuggest, correction.ModeSmartAuto:
		h.Buf.Settings["configura.correctionmode"] = string(mode)
		InfoBar.Message("Correction mode set to ", string(mode))
	default:
		InfoBar.Error("Invalid correction mode (use off, suggest, smart_auto)")
	}
}
