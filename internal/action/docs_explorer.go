package action

import (
	"context"
	"fmt"
	"strings"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/configura/docs"
	"github.com/micro-editor/micro/v2/internal/configura/theme"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/micro-editor/tcell/v2"
	"github.com/sergi/go-diff/diffmatchpatch"
)

// DocsExplorerState manages the interactive Local System Documentation Explorer.
type DocsExplorerState struct {
	Active        bool
	pane          *BufPane
	catalog       *docs.Catalog
	initialized   bool
	cancelScan    context.CancelFunc
	query         string
	searchMode    bool
	catIndex      int
	pkgs          []*docs.SoftwareDoc
	selectedPkg   int
	pkgScroll     int
	inPkg         bool
	selectedEnt   int
	entScroll     int
	previewLines  []string
	parsedDoc     *docs.ParsedDocument
	renderedLines []RenderedDocLine
	previewScroll int
	previewTitle  string
	previewErr    string
}

// DocsExplorer is the global documentation explorer instance.
var DocsExplorer = NewDocsExplorerState(docs.NewCatalog(docs.DefaultConfig()))

// NewDocsExplorerState creates a DocsExplorerState backed by the given catalog.
func NewDocsExplorerState(cat *docs.Catalog) *DocsExplorerState {
	return &DocsExplorerState{
		catalog: cat,
	}
}

// Open opens the Documentation Explorer, optionally pre-seeding a search query.
func (de *DocsExplorerState) Open(bp *BufPane, initialQuery string) {
	de.Active = true
	de.pane = bp
	de.searchMode = false
	if initialQuery != "" {
		de.query = initialQuery
		de.inPkg = false
	} else {
		de.query = ""
	}

	if !de.initialized {
		de.initialized = true
		de.StartRefresh()
	}
	de.rebuildResults()
	de.loadPreview()
}

// Close closes the Documentation Explorer.
func (de *DocsExplorerState) Close() {
	de.Active = false
	de.searchMode = false
	de.pane = nil
}

// StartRefresh triggers an asynchronous catalog refresh, canceling any in-flight scan.
func (de *DocsExplorerState) StartRefresh() {
	if de.cancelScan != nil {
		de.cancelScan()
	}
	ctx, cancel := context.WithCancel(context.Background())
	de.cancelScan = cancel
	de.catalog.RefreshAsync(ctx, func(_ error) {
		de.rebuildResults()
		de.loadPreview()
		screen.Redraw()
	})
}

func (de *DocsExplorerState) currentCategory() docs.Category {
	if de.catIndex < 0 || de.catIndex >= len(docs.CategoryOrder) {
		return docs.CatAll
	}
	return docs.CategoryOrder[de.catIndex]
}

func (de *DocsExplorerState) rebuildResults() {
	de.pkgs = de.catalog.Search(de.query, de.currentCategory())
	if de.selectedPkg >= len(de.pkgs) {
		de.selectedPkg = len(de.pkgs) - 1
	}
	if de.selectedPkg < 0 {
		de.selectedPkg = 0
	}
	de.pkgScroll = 0
	if de.inPkg && de.selectedPkg < len(de.pkgs) {
		if de.selectedEnt >= len(de.pkgs[de.selectedPkg].Entries) {
			de.selectedEnt = len(de.pkgs[de.selectedPkg].Entries) - 1
		}
		if de.selectedEnt < 0 {
			de.selectedEnt = 0
		}
	}
}

func (de *DocsExplorerState) currentEntry() (docs.DocEntry, bool) {
	if len(de.pkgs) == 0 || de.selectedPkg < 0 || de.selectedPkg >= len(de.pkgs) {
		return docs.DocEntry{}, false
	}
	pkg := de.pkgs[de.selectedPkg]
	if len(pkg.Entries) == 0 {
		return docs.DocEntry{}, false
	}
	idx := 0
	if de.inPkg {
		idx = de.selectedEnt
	}
	if idx < 0 || idx >= len(pkg.Entries) {
		idx = 0
	}
	return pkg.Entries[idx], true
}

func (de *DocsExplorerState) loadPreview() {
	de.previewLines = nil
	de.parsedDoc = nil
	de.renderedLines = nil
	de.previewScroll = 0
	de.previewErr = ""
	de.previewTitle = ""

	entry, ok := de.currentEntry()
	if !ok {
		return
	}
	de.previewTitle = fmt.Sprintf("%s [%s] %s", entry.Package, entry.Format, entry.Path)
	txt, err := docs.ReadEntry(context.Background(), entry, 256*1024)
	if err != nil {
		de.previewErr = err.Error()
		return
	}
	de.previewLines = strings.Split(txt, "\n")
	de.parsedDoc = docs.ParseDocument(txt, entry)
	de.renderedLines = BuildRenderedDocLines(de.parsedDoc, CurrentDocRenderOptions())
}

// HandleEvent processes keyboard and mouse input while Documentation Explorer is active.
func (de *DocsExplorerState) HandleEvent(event tcell.Event) bool {
	if !de.Active {
		return false
	}
	if mouse, ok := event.(*tcell.EventMouse); ok {
		return de.handleMouse(mouse)
	}
	ke, ok := event.(*tcell.EventKey)
	if !ok {
		return false
	}

	if de.searchMode {
		switch ke.Key() {
		case tcell.KeyEsc, tcell.KeyEnter:
			de.searchMode = false
			return true
		case tcell.KeyBackspace, tcell.KeyBackspace2:
			if len(de.query) > 0 {
				r := []rune(de.query)
				de.query = string(r[:len(r)-1])
				de.inPkg = false
				de.rebuildResults()
				de.loadPreview()
			}
			return true
		case tcell.KeyRune:
			de.query += string(ke.Rune())
			de.inPkg = false
			de.rebuildResults()
			de.loadPreview()
			return true
		}
		return true
	}

	switch ke.Key() {
	case tcell.KeyEsc:
		if de.inPkg {
			de.inPkg = false
			de.selectedEnt = 0
			de.entScroll = 0
			de.loadPreview()
		} else {
			de.Close()
		}
		return true
	case tcell.KeyCtrlC, tcell.KeyCtrlQ:
		de.Close()
		return true
	case tcell.KeyTab:
		de.catIndex = (de.catIndex + 1) % len(docs.CategoryOrder)
		de.inPkg = false
		de.rebuildResults()
		de.loadPreview()
		return true
	case tcell.KeyUp:
		de.moveSelection(-1)
		return true
	case tcell.KeyDown:
		de.moveSelection(1)
		return true
	case tcell.KeyPgDn:
		de.previewScroll += 10
		if de.previewScroll >= len(de.previewLines) && len(de.previewLines) > 0 {
			de.previewScroll = len(de.previewLines) - 1
		}
		return true
	case tcell.KeyPgUp:
		de.previewScroll -= 10
		if de.previewScroll < 0 {
			de.previewScroll = 0
		}
		return true
	case tcell.KeyEnter, tcell.KeyRight:
		if !de.inPkg && len(de.pkgs) > 0 {
			de.inPkg = true
			de.selectedEnt = 0
			de.entScroll = 0
			de.loadPreview()
		} else {
			de.openCurrentEntry(true, false)
		}
		return true
	case tcell.KeyLeft:
		if de.inPkg {
			de.inPkg = false
			de.loadPreview()
		}
		return true
	case tcell.KeyRune:
		switch ke.Rune() {
		case '/':
			de.searchMode = true
		case 'r':
			de.StartRefresh()
		case 'o':
			de.openCurrentEntry(true, false)
		case 'c':
			de.openCurrentEntry(false, false)
		case 'v':
			de.openCurrentEntry(true, true)
		case 'd':
			de.compareCurrentEntry()
		case 'z':
			de.toggleCodeFold()
		case 'y':
			de.copyCodeBlockToBuffer()
		case 'p':
			de.inspectDetectedProfile()
		}
		return true
	}
	return true
}

func (de *DocsExplorerState) activeCodeBlockIndex() int {
	if de.parsedDoc == nil {
		return -1
	}
	if de.previewScroll >= 0 && de.previewScroll < len(de.renderedLines) {
		bi := de.renderedLines[de.previewScroll].BlockIdx
		if bi >= 0 && bi < len(de.parsedDoc.Blocks) && de.parsedDoc.Blocks[bi].Kind == docs.BlockCode {
			return bi
		}
	}
	for i, b := range de.parsedDoc.Blocks {
		if b.Kind == docs.BlockCode {
			return i
		}
	}
	return -1
}

func (de *DocsExplorerState) toggleCodeFold() {
	opts := CurrentDocRenderOptions()
	if !opts.CodeFolding || de.parsedDoc == nil {
		return
	}
	bi := de.activeCodeBlockIndex()
	if bi < 0 {
		return
	}
	de.parsedDoc.Blocks[bi].Folded = !de.parsedDoc.Blocks[bi].Folded
	de.renderedLines = BuildRenderedDocLines(de.parsedDoc, opts)
}

func (de *DocsExplorerState) copyCodeBlockToBuffer() {
	if de.pane == nil || de.parsedDoc == nil {
		return
	}
	bi := de.activeCodeBlockIndex()
	if bi < 0 {
		de.openCurrentEntry(false, false)
		return
	}
	blk := de.parsedDoc.Blocks[bi]
	name := "snippet"
	if blk.Detected.ProfileID != "" {
		name = "snippet-" + blk.Detected.ProfileID
	}
	buf := buffer.NewBufferFromString(strings.Join(blk.Lines, "\n")+"\n", name, buffer.BTDefault)
	if blk.Detected.ProfileID != "" {
		_ = buf.SetProfile(blk.Detected.ProfileID)
	} else if blk.Detected.SyntaxName != "" && blk.Detected.SyntaxName != "default" {
		buf.Settings["filetype"] = blk.Detected.SyntaxName
		buf.UpdateRules()
	}
	de.pane.AddTab()
	MainTab().CurPane().OpenBuffer(buf)
	de.Close()
}

func (de *DocsExplorerState) inspectDetectedProfile() {
	if InfoBar == nil || de.parsedDoc == nil {
		return
	}
	bi := de.activeCodeBlockIndex()
	if bi < 0 {
		InfoBar.Message("No code block in current document")
		return
	}
	det := de.parsedDoc.Blocks[bi].Detected
	InfoBar.Message(fmt.Sprintf("Detected: profile=%q syntax=%q source=%s confidence=%d",
		det.ProfileID, det.SyntaxName, det.Source, det.Confidence))
}

func (de *DocsExplorerState) handleMouse(mouse *tcell.EventMouse) bool {
	if screen.Screen == nil {
		return true
	}
	sw, sh := screen.Screen.Size()
	boxW := sw - 4
	listW := 34
	if boxW < 70 {
		listW = boxW / 3
	}
	divX := 3 + listW
	bodyY := 3
	bodyEndY := sh - 2

	mx, my := mouse.Position()
	btns := mouse.Buttons()

	if btns == tcell.WheelUp || btns == tcell.WheelDown {
		delta := -1
		if btns == tcell.WheelDown {
			delta = 1
		}
		if mx < divX {
			de.moveSelection(delta)
		} else {
			de.previewScroll += delta * 3
			if de.previewScroll < 0 {
				de.previewScroll = 0
			} else if len(de.previewLines) > 0 && de.previewScroll >= len(de.previewLines) {
				de.previewScroll = len(de.previewLines) - 1
			}
		}
		return true
	}

	if btns == tcell.Button1 && mx >= 2 && mx < divX && my >= bodyY && my < bodyEndY {
		row := my - bodyY
		if !de.inPkg {
			idx := de.pkgScroll + row
			if idx >= 0 && idx < len(de.pkgs) {
				if de.selectedPkg == idx {
					de.inPkg = true
					de.selectedEnt = 0
					de.entScroll = 0
				} else {
					de.selectedPkg = idx
				}
				de.loadPreview()
			}
		} else {
			if row == 0 {
				de.inPkg = false
				de.loadPreview()
				return true
			}
			idx := de.entScroll + (row - 1)
			if de.selectedPkg < len(de.pkgs) && idx >= 0 && idx < len(de.pkgs[de.selectedPkg].Entries) {
				if de.selectedEnt == idx {
					de.openCurrentEntry(true, false)
				} else {
					de.selectedEnt = idx
					de.loadPreview()
				}
			}
		}
	}
	return true
}

func (de *DocsExplorerState) moveSelection(delta int) {
	if de.inPkg {
		if len(de.pkgs) == 0 || de.selectedPkg >= len(de.pkgs) {
			return
		}
		n := len(de.pkgs[de.selectedPkg].Entries)
		if n == 0 {
			return
		}
		de.selectedEnt = (de.selectedEnt + delta + n) % n
		de.loadPreview()
		return
	}
	if len(de.pkgs) == 0 {
		return
	}
	n := len(de.pkgs)
	de.selectedPkg = (de.selectedPkg + delta + n) % n
	de.loadPreview()
}

func (de *DocsExplorerState) openCurrentEntry(readOnly, split bool) {
	entry, ok := de.currentEntry()
	if !ok || de.pane == nil {
		return
	}
	if readOnly {
		DocWorkspace.OpenDocTab(de.pane, entry, split)
		de.Close()
		return
	}
	txt, err := docs.ReadEntry(context.Background(), entry, 2<<20)
	if err != nil {
		if InfoBar != nil {
			InfoBar.Error(err)
		}
		return
	}
	name := "copy-" + strings.TrimSuffix(entry.Title, ".gz")
	buf := buffer.NewBufferFromString(txt, name, buffer.BTDefault)
	if ft := docs.SyntaxHintForEntry(entry); ft != "" {
		buf.Settings["filetype"] = ft
		buf.UpdateRules()
	}
	de.pane.AddTab()
	MainTab().CurPane().OpenBuffer(buf)
	de.Close()
}

func (de *DocsExplorerState) compareCurrentEntry() {
	entry, ok := de.currentEntry()
	if !ok || de.pane == nil || de.pane.Buf == nil {
		return
	}
	txt, err := docs.ReadEntry(context.Background(), entry, 2<<20)
	if err != nil {
		if InfoBar != nil {
			InfoBar.Error(err)
		}
		return
	}

	curLines := make([]string, de.pane.Buf.LinesNum())
	for i := 0; i < de.pane.Buf.LinesNum(); i++ {
		curLines[i] = string(de.pane.Buf.LineBytes(i))
	}
	dmp := diffmatchpatch.New()
	a, b, lineArr := dmp.DiffLinesToChars(strings.Join(curLines, "\n"), txt)
	diffs := dmp.DiffMain(a, b, false)
	diffs = dmp.DiffCharsToLines(diffs, lineArr)
	report := fmt.Sprintf("--- Current: %s\n+++ Reference: %s\n\n%s",
		de.pane.Buf.GetName(), entry.Path, dmp.DiffPrettyText(diffs))

	diffBuf := buffer.NewBufferFromString(report, "diff-"+entry.Title, buffer.BTHelp)
	de.pane.VSplitIndex(diffBuf, true)
	de.Close()
}

// Display renders the cyberpunk Documentation Explorer modal overlay.
func (de *DocsExplorerState) Display() {
	if !de.Active || screen.Screen == nil {
		return
	}
	sw, sh := screen.Screen.Size()
	if sw < 40 || sh < 12 {
		return
	}

	boxW := sw - 4
	boxH := sh - 2
	startX := 2
	startY := 1

	th := theme.DefaultRegistry.Active()
	gl := theme.DefaultRegistry.Glyphs()
	panelSt := th.StylePanel()
	borderSt := th.StyleBorder(true)
	headerSt := th.StyleHeader()
	selSt := th.StyleSelection()

	fillRect(startX, startY, boxW, boxH, ' ', panelSt)
	for x := 0; x < boxW; x++ {
		screen.SetContent(startX+x, startY, gl.BorderH, nil, borderSt)
		screen.SetContent(startX+x, startY+boxH-1, gl.BorderH, nil, borderSt)
	}
	for y := 0; y < boxH; y++ {
		screen.SetContent(startX, startY+y, gl.BorderV, nil, borderSt)
		screen.SetContent(startX+boxW-1, startY+y, gl.BorderV, nil, borderSt)
	}
	screen.SetContent(startX, startY, gl.CornerTL, nil, borderSt)
	screen.SetContent(startX+boxW-1, startY, gl.CornerTR, nil, borderSt)
	screen.SetContent(startX, startY+boxH-1, gl.CornerBL, nil, borderSt)
	screen.SetContent(startX+boxW-1, startY+boxH-1, gl.CornerBR, nil, borderSt)

	pkgCount, entryCount, scanning := de.catalog.Stats()
	status := fmt.Sprintf("%d pkgs / %d docs", pkgCount, entryCount)
	if scanning {
		status = "indexing..."
	}
	title := fmt.Sprintf(" %s SYSTEM DOCUMENTATION EXPLORER [%s] (%s) ", gl.Brand, de.currentCategory(), status)
	drawClippedText(startX+2, startY, boxW-4, title, headerSt)

	// Search bar
	searchPrefix := " Search (/): "
	if de.searchMode {
		searchPrefix = " Search [typing]: "
	}
	fillRect(startX+1, startY+1, boxW-2, 1, ' ', th.StylePanelAlt())
	drawClippedText(startX+1, startY+1, boxW-2, searchPrefix+de.query+"_", th.StyleCyan())

	// Split list (left 34 cols) and preview (right)
	listW := 34
	if boxW < 70 {
		listW = boxW / 3
	}
	divX := startX + 1 + listW
	bodyY := startY + 2
	bodyH := boxH - 3
	for y := bodyY; y < startY+boxH-1; y++ {
		screen.SetContent(divX, y, gl.BorderV, nil, borderSt)
	}

	// Render left list
	if !de.inPkg {
		if len(de.pkgs) == 0 {
			drawClippedText(startX+2, bodyY, listW-1, "No matching docs", th.StyleMuted())
		} else {
			if de.selectedPkg < de.pkgScroll {
				de.pkgScroll = de.selectedPkg
			} else if de.selectedPkg >= de.pkgScroll+bodyH {
				de.pkgScroll = de.selectedPkg - bodyH + 1
			}
			for r := 0; r < bodyH && de.pkgScroll+r < len(de.pkgs); r++ {
				idx := de.pkgScroll + r
				p := de.pkgs[idx]
				st := panelSt
				if idx == de.selectedPkg {
					st = selSt
					fillRect(startX+1, bodyY+r, listW, 1, ' ', st)
				}
				exTag := ""
				if len(p.Examples) > 0 {
					exTag = fmt.Sprintf(" [%d ex]", len(p.Examples))
				}
				drawClippedText(startX+2, bodyY+r, listW-1, fmt.Sprintf("%s %s (%d)%s", gl.FolderClose, p.Name, len(p.Entries), exTag), st)
			}
		}
	} else if de.selectedPkg < len(de.pkgs) {
		pkg := de.pkgs[de.selectedPkg]
		drawClippedText(startX+2, bodyY, listW-1, gl.FolderOpen+" "+pkg.Name+" (Esc back)", th.StylePurple())
		viewH := bodyH - 1
		if de.selectedEnt < de.entScroll {
			de.entScroll = de.selectedEnt
		} else if de.selectedEnt >= de.entScroll+viewH {
			de.entScroll = de.selectedEnt - viewH + 1
		}
		for r := 0; r < viewH && de.entScroll+r < len(pkg.Entries); r++ {
			idx := de.entScroll + r
			e := pkg.Entries[idx]
			st := panelSt
			if idx == de.selectedEnt {
				st = selSt
				fillRect(startX+1, bodyY+1+r, listW, 1, ' ', st)
			}
			tag := ""
			if e.IsExample {
				tag = "[EX] "
			} else if e.Compressed {
				tag = "[GZ] "
			}
			drawClippedText(startX+2, bodyY+1+r, listW-1, tag+e.Title, st)
		}
	}

	// Render right preview
	prevX := divX + 2
	prevW := startX + boxW - 2 - prevX
	if prevW > 4 {
		if de.previewTitle != "" {
			drawClippedText(prevX, bodyY, prevW, de.previewTitle, th.StyleCyan())
		}
		if de.previewErr != "" {
			drawClippedText(prevX, bodyY+1, prevW, "Cannot preview: "+de.previewErr, th.StyleWarning())
		} else if len(de.renderedLines) > 0 {
			for r := 0; r < bodyH-1 && de.previewScroll+r < len(de.renderedLines); r++ {
				drawRenderedDocLine(prevX, bodyY+1+r, prevW, de.renderedLines[de.previewScroll+r])
			}
		} else {
			for r := 0; r < bodyH-1 && de.previewScroll+r < len(de.previewLines); r++ {
				drawClippedText(prevX, bodyY+1+r, prevW, de.previewLines[de.previewScroll+r], panelSt)
			}
		}
	}

	hint := " Enter:Open │ o:RefTab │ c:Copy │ y:CopyBlock │ z:Fold │ v:Split │ d:Diff │ p:Profile │ Esc:Close "
	drawClippedText(startX+2, startY+boxH-1, boxW-4, hint, headerSt)
}

// OpenDocsExplorer opens the System Documentation Explorer.
func (h *BufPane) OpenDocsExplorer() bool {
	DocsExplorer.Open(h, "")
	return true
}

// DocsCmd implements `:docs [search|open|open-file|refresh|tabs|close|outline|back|forward|split|search-current]`.
func (h *BufPane) DocsCmd(args []string) {
	if len(args) == 0 {
		DocsExplorer.Open(h, "")
		return
	}
	switch strings.ToLower(args[0]) {
	case "refresh":
		DocsExplorer.StartRefresh()
		InfoBar.Message("Refreshing local documentation catalog...")
	case "search":
		DocsExplorer.Open(h, strings.Join(args[1:], " "))
	case "open":
		q := strings.Join(args[1:], " ")
		DocsExplorer.Open(h, q)
		if len(DocsExplorer.pkgs) > 0 {
			DocsExplorer.inPkg = true
			DocsExplorer.loadPreview()
		}
	case "open-file":
		if len(args) < 2 {
			InfoBar.Error("usage: docs open-file <path>")
			return
		}
		DocWorkspace.OpenFileSafe(h, args[1])
	case "tabs":
		list := DocWorkspace.Manager.List()
		if len(list) == 0 {
			InfoBar.Message("No open documentation tabs")
			return
		}
		names := make([]string, len(list))
		for i, m := range list {
			names[i] = m.Title
		}
		InfoBar.Message("DOC tabs: ", strings.Join(names, " | "))
	case "close":
		if !DocWorkspace.CloseActive(h) {
			InfoBar.Message("Active tab is not a documentation tab")
		}
	case "outline":
		DocOutlinePopup.Open(h)
	case "back":
		DocWorkspace.Back(h)
	case "forward":
		DocWorkspace.Forward(h)
	case "split":
		h.OpenContextualDocs()
	case "search-current":
		q := strings.Join(args[1:], " ")
		if q == "" {
			h.Find()
			return
		}
		h.Buf.FindNext(q, h.Buf.Start(), h.Buf.End(), h.Buf.GetActiveCursor().Loc, true, false)
	default:
		DocsExplorer.Open(h, strings.Join(args, " "))
	}
}

// DocsComplete provides tab-completion for `:docs`.
func DocsComplete(b *buffer.Buffer) ([]string, []string) {
	input, _ := b.GetArg()
	q := strings.ToLower(strings.TrimSpace(input))
	subs := []string{"search", "open", "open-file", "refresh", "tabs", "close", "outline", "back", "forward", "split", "search-current"}
	var out []string
	for _, s := range subs {
		if q == "" || strings.HasPrefix(s, q) {
			out = append(out, s)
		}
	}
	return out, out
}
