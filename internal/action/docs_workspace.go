package action

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/config"
	"github.com/micro-editor/micro/v2/internal/configura/docs"
	"github.com/micro-editor/micro/v2/internal/configura/theme"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/micro-editor/tcell/v2"
)

// DocWorkspaceState manages dedicated DOC: tabs, navigation history, and outline UI.
type DocWorkspaceState struct {
	Manager *docs.TabManager
	// bufToCID maps a buffer's AbsPath or Name to its canonical doc ID.
	bufToCID map[string]string
}

// DocWorkspace is the global Documentation Workspace manager.
var DocWorkspace = &DocWorkspaceState{
	Manager:  docs.NewTabManager(),
	bufToCID: make(map[string]string),
}

func (dw *DocWorkspaceState) sessionFilePath() string {
	if config.ConfigDir == "" {
		return ""
	}
	return filepath.Join(config.ConfigDir, "configura_docs_session.json")
}

func (dw *DocWorkspaceState) saveIfEnabled() {
	if v, ok := config.GetGlobalOption("configura.docs.persist").(bool); ok && !v {
		return
	}
	if p := dw.sessionFilePath(); p != "" {
		_ = docs.SaveSession(p, dw.Manager)
	}
}

// OpenDocTab opens entry in a dedicated DOC: tab (or activates an existing duplicate tab).
func (dw *DocWorkspaceState) OpenDocTab(bp *BufPane, entry docs.DocEntry, split bool) bool {
	if bp == nil {
		return false
	}

	cid := docs.CanonicalIDFor(entry)
	if !split && Tabs != nil {
		for i, tab := range Tabs.List {
			if len(tab.Panes) == 0 {
				continue
			}
			if pane, ok := tab.Panes[0].(*BufPane); ok && pane.Buf != nil {
				if dw.bufToCID[pane.Buf.GetName()] == cid {
					Tabs.SetActive(i)
					dw.Manager.SetActive(cid)
					return true
				}
			}
		}
	}

	txt, err := docs.ReadEntry(context.Background(), entry, 2<<20)
	if err != nil {
		if InfoBar != nil {
			InfoBar.Error("Cannot open documentation: ", err)
		}
		return false
	}

	meta, _ := dw.Manager.Open(entry, txt)
	buf := buffer.NewBufferFromString(txt, meta.Title, buffer.BTHelp)
	buf.Type.Readonly = true
	if ft := docs.SyntaxHintForEntry(entry); ft != "" {
		buf.Settings["filetype"] = ft
		buf.UpdateRules()
	}
	dw.bufToCID[meta.Title] = meta.CanonicalID

	if split {
		bp.VSplitIndex(buf, true)
	} else {
		bp.AddTab()
		MainTab().CurPane().OpenBuffer(buf)
	}
	dw.saveIfEnabled()
	IDEShell.Log("Opened " + meta.Title + " [" + entry.Path + "]")
	return true
}

// ActiveDocMeta returns the DocTabMeta for bp if bp is displaying a DOC: tab.
func (dw *DocWorkspaceState) ActiveDocMeta(bp *BufPane) (*docs.DocTabMeta, bool) {
	if bp == nil || bp.Buf == nil {
		return nil, false
	}
	cid, ok := dw.bufToCID[bp.Buf.GetName()]
	if !ok {
		return nil, false
	}
	return dw.Manager.Get(cid)
}

func (dw *DocWorkspaceState) reloadDocPane(bp *BufPane, meta *docs.DocTabMeta, entry docs.DocEntry) bool {
	txt, err := docs.ReadEntry(context.Background(), entry, 2<<20)
	if err != nil {
		if InfoBar != nil {
			InfoBar.Error("Cannot load documentation: ", err)
		}
		return false
	}
	buf := buffer.NewBufferFromString(txt, meta.Title, buffer.BTHelp)
	buf.Type.Readonly = true
	if ft := docs.SyntaxHintForEntry(entry); ft != "" {
		buf.Settings["filetype"] = ft
		buf.UpdateRules()
	}
	dw.bufToCID[meta.Title] = meta.CanonicalID
	bp.OpenBuffer(buf)
	dw.saveIfEnabled()
	return true
}

// Back navigates backward in the active DOC: tab's history.
func (dw *DocWorkspaceState) Back(bp *BufPane) bool {
	meta, ok := dw.ActiveDocMeta(bp)
	if !ok {
		return false
	}
	prev, ok := dw.Manager.Back(meta.CanonicalID)
	if !ok {
		if InfoBar != nil {
			InfoBar.Message("At beginning of documentation history")
		}
		return false
	}
	return dw.reloadDocPane(bp, meta, prev)
}

// Forward navigates forward in the active DOC: tab's history.
func (dw *DocWorkspaceState) Forward(bp *BufPane) bool {
	meta, ok := dw.ActiveDocMeta(bp)
	if !ok {
		return false
	}
	next, ok := dw.Manager.Forward(meta.CanonicalID)
	if !ok {
		if InfoBar != nil {
			InfoBar.Message("At end of documentation history")
		}
		return false
	}
	return dw.reloadDocPane(bp, meta, next)
}

// CloseActive closes the active DOC: tab.
func (dw *DocWorkspaceState) CloseActive(bp *BufPane) bool {
	meta, ok := dw.ActiveDocMeta(bp)
	if !ok {
		return false
	}
	dw.Manager.Close(meta.CanonicalID)
	delete(dw.bufToCID, meta.Title)
	bp.Quit()
	dw.saveIfEnabled()
	return true
}

// OpenFileSafe validates that path resides inside configured documentation roots before opening.
func (dw *DocWorkspaceState) OpenFileSafe(bp *BufPane, path string) bool {
	abs, err := filepath.Abs(path)
	if err != nil {
		if InfoBar != nil {
			InfoBar.Error(err)
		}
		return false
	}
	allowed := false
	for _, root := range docs.DefaultConfig().Roots {
		rAbs, rErr := filepath.Abs(root)
		if rErr != nil {
			continue
		}
		rel, relErr := filepath.Rel(rAbs, abs)
		if relErr == nil && !strings.HasPrefix(rel, "..") {
			allowed = true
			break
		}
	}
	if !allowed {
		if InfoBar != nil {
			InfoBar.Error("Path is outside configured documentation roots: ", path)
		}
		return false
	}
	entry := docs.DocEntry{
		Package: filepath.Base(filepath.Dir(abs)),
		Title:   filepath.Base(abs),
		Path:    abs,
		Format:  docs.FormatText,
	}
	return dw.OpenDocTab(bp, entry, false)
}

// --- Interactive Table of Contents Overlay ---

// DocOutlinePopupState renders the interactive outline for the active DOC: tab.
type DocOutlinePopupState struct {
	Active   bool
	pane     *BufPane
	nodes    []docs.OutlineNode
	selected int
	scroll   int
}

// DocOutlinePopup is the global documentation outline overlay.
var DocOutlinePopup = &DocOutlinePopupState{}

// Open opens the outline for the active DOC: tab (or extracts headings from the active buffer).
func (do *DocOutlinePopupState) Open(bp *BufPane) bool {
	if bp == nil || bp.Buf == nil {
		return false
	}
	var nodes []docs.OutlineNode
	if meta, ok := DocWorkspace.ActiveDocMeta(bp); ok {
		nodes = meta.Outline
	} else {
		lines := make([]string, bp.Buf.LinesNum())
		for i := 0; i < bp.Buf.LinesNum(); i++ {
			lines[i] = string(bp.Buf.LineBytes(i))
		}
		nodes = docs.ExtractOutline(strings.Join(lines, "\n"), docs.FormatMarkdown)
	}
	if len(nodes) == 0 {
		if InfoBar != nil {
			InfoBar.Message("No headings found in current document")
		}
		return false
	}
	do.Active = true
	do.pane = bp
	do.nodes = nodes
	do.selected = 0
	do.scroll = 0
	curY := bp.Buf.GetActiveCursor().Y
	for i, n := range nodes {
		if n.Line <= curY {
			do.selected = i
		}
	}
	return true
}

// Close closes the outline overlay.
func (do *DocOutlinePopupState) Close() {
	do.Active = false
	do.pane = nil
	do.nodes = nil
	do.selected = 0
}

// HandleEvent processes keyboard input for the outline overlay.
func (do *DocOutlinePopupState) HandleEvent(event tcell.Event) bool {
	if !do.Active {
		return false
	}
	ke, ok := event.(*tcell.EventKey)
	if !ok {
		return false
	}
	switch ke.Key() {
	case tcell.KeyEsc, tcell.KeyCtrlC, tcell.KeyCtrlQ:
		do.Close()
		return true
	case tcell.KeyUp:
		if len(do.nodes) > 0 {
			do.selected = (do.selected - 1 + len(do.nodes)) % len(do.nodes)
		}
		return true
	case tcell.KeyDown:
		if len(do.nodes) > 0 {
			do.selected = (do.selected + 1) % len(do.nodes)
		}
		return true
	case tcell.KeyEnter:
		if do.pane != nil && do.pane.Buf != nil && do.selected >= 0 && do.selected < len(do.nodes) {
			target := do.nodes[do.selected].Line
			do.pane.Buf.GetActiveCursor().GotoLoc(buffer.Loc{X: 0, Y: target})
			do.pane.Relocate()
		}
		do.Close()
		return true
	}
	return true
}

// Display renders the documentation outline overlay.
func (do *DocOutlinePopupState) Display() {
	if !do.Active || screen.Screen == nil || len(do.nodes) == 0 {
		return
	}
	sw, sh := screen.Screen.Size()
	if sw < 28 || sh < 10 {
		return
	}
	boxW := 46
	if sw-6 < boxW {
		boxW = sw - 6
	}
	boxH := len(do.nodes) + 2
	if boxH > sh-4 {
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
	drawClippedText(startX+2, startY, boxW-4, " "+gl.Brand+" DOCUMENT OUTLINE ", th.StyleHeader())

	vis := boxH - 2
	if do.selected < do.scroll {
		do.scroll = do.selected
	} else if do.selected >= do.scroll+vis {
		do.scroll = do.selected - vis + 1
	}
	for r := 0; r < vis && do.scroll+r < len(do.nodes); r++ {
		idx := do.scroll + r
		n := do.nodes[idx]
		indent := strings.Repeat("  ", n.Level-1)
		st := th.StylePanel()
		if idx == do.selected {
			st = th.StyleSelection()
			fillRect(startX+1, startY+1+r, boxW-2, 1, ' ', st)
		}
		drawClippedText(startX+2, startY+1+r, boxW-4, fmt.Sprintf("%s%s (L%d)", indent, n.Title, n.Line+1), st)
	}
	drawClippedText(startX+2, startY+boxH-1, boxW-4, " Enter:Jump │ Esc:Close ", th.StyleHeader())
}

// --- Key Actions ---

// OpenContextualDocs opens documentation for the active buffer's profile in a DOC: tab or explorer.
func (h *BufPane) OpenContextualDocs() bool {
	if h.Buf != nil {
		if p := h.Buf.ActiveProfile(); p != nil {
			q := docs.PackageQueryForProfile(p.ID)
			if !DocsExplorer.initialized {
				DocsExplorer.initialized = true
				_ = DocsExplorer.catalog.Refresh(context.Background())
			}
			if pkg, ok := DocsExplorer.catalog.GetPackage(q); ok && len(pkg.Entries) > 0 {
				return DocWorkspace.OpenDocTab(h, pkg.Entries[0], true)
			}
		}
	}
	DocsExplorer.Open(h, "")
	return true
}

// DocsBack navigates backward in the active DOC: tab's history.
func (h *BufPane) DocsBack() bool {
	return DocWorkspace.Back(h)
}

// DocsForward navigates forward in the active DOC: tab's history.
func (h *BufPane) DocsForward() bool {
	return DocWorkspace.Forward(h)
}
