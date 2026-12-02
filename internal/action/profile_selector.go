package action

import (
	"fmt"
	"strings"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/config"
	"github.com/micro-editor/micro/v2/internal/configura/profile"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/micro-editor/tcell/v2"
)

type selectorEntry struct {
	isHeader    bool
	category    string
	id          string
	label       string
	description string
}

// ProfileSelectorState manages the interactive terminal UI for selecting a buffer profile.
type ProfileSelectorState struct {
	Active   bool
	pane     *BufPane
	query    string
	entries  []selectorEntry
	selected int
	scroll   int
}

// ProfileSelector is the global profile selector overlay instance.
var ProfileSelector = &ProfileSelectorState{}

// Open opens the profile selector for the given BufPane.
func (ps *ProfileSelectorState) Open(bp *BufPane) {
	if bp == nil || bp.Buf == nil {
		return
	}
	ps.Active = true
	ps.pane = bp
	ps.query = ""
	ps.scroll = 0
	ps.rebuildEntries()
	ps.selectCurrentActive()
}

// Close closes the profile selector without changing the buffer profile.
func (ps *ProfileSelectorState) Close() {
	ps.Active = false
	ps.pane = nil
	ps.query = ""
	ps.entries = nil
	ps.selected = 0
	ps.scroll = 0
}

func (ps *ProfileSelectorState) rebuildEntries() {
	q := strings.ToLower(strings.TrimSpace(ps.query))
	var entries []selectorEntry

	// Modes section
	modeItems := []selectorEntry{
		{id: string(profile.ModeAuto), label: "Auto-Detect", description: "Detect format from filename & content"},
		{id: profile.PlainProfileID, label: "Plain", description: "Disable configuration-specific intelligence"},
	}
	var filteredModes []selectorEntry
	for _, m := range modeItems {
		if q == "" || strings.Contains(strings.ToLower(m.id+" "+m.label+" "+m.description), q) {
			filteredModes = append(filteredModes, m)
		}
	}
	if len(filteredModes) > 0 {
		entries = append(entries, selectorEntry{isHeader: true, category: "MODE"})
		entries = append(entries, filteredModes...)
	}

	// Categorized profiles
	for _, group := range profile.DefaultRegistry.ListByCategory() {
		var matched []selectorEntry
		for _, p := range group.Profiles {
			if q == "" ||
				strings.Contains(strings.ToLower(p.ID), q) ||
				strings.Contains(strings.ToLower(p.Name), q) ||
				strings.Contains(strings.ToLower(string(p.Category)), q) ||
				strings.Contains(strings.ToLower(p.Description), q) {
				matched = append(matched, selectorEntry{
					id:          p.ID,
					label:       p.Name,
					description: p.Description,
				})
			}
		}
		if len(matched) > 0 {
			entries = append(entries, selectorEntry{isHeader: true, category: string(group.Category)})
			entries = append(entries, matched...)
		}
	}

	ps.entries = entries
	ps.selected = ps.firstSelectable()
	ps.scroll = 0
}

func (ps *ProfileSelectorState) firstSelectable() int {
	for i, e := range ps.entries {
		if !e.isHeader {
			return i
		}
	}
	return -1
}

func (ps *ProfileSelectorState) selectCurrentActive() {
	if ps.pane == nil || ps.pane.Buf == nil {
		return
	}
	state := ps.pane.Buf.EnsureProfileState()
	target := state.EffectiveProfileID()
	if state.Mode == profile.ModeAuto && target == "" {
		target = string(profile.ModeAuto)
	}
	for i, e := range ps.entries {
		if !e.isHeader && e.id == target {
			ps.selected = i
			return
		}
	}
}

func (ps *ProfileSelectorState) moveSelection(delta int) {
	if len(ps.entries) == 0 {
		ps.selected = -1
		return
	}
	idx := ps.selected
	if idx < 0 || idx >= len(ps.entries) {
		idx = ps.firstSelectable()
		ps.selected = idx
		return
	}

	step := 1
	if delta < 0 {
		step = -1
		delta = -delta
	}

	for count := 0; count < delta; count++ {
		next := idx + step
		for next >= 0 && next < len(ps.entries) && ps.entries[next].isHeader {
			next += step
		}
		if next >= 0 && next < len(ps.entries) {
			idx = next
		} else {
			break
		}
	}
	ps.selected = idx
}

func (ps *ProfileSelectorState) isEntryActive(e selectorEntry) bool {
	if ps.pane == nil || ps.pane.Buf == nil || e.isHeader {
		return false
	}
	state := ps.pane.Buf.EnsureProfileState()
	switch state.Mode {
	case profile.ModePlain:
		return e.id == profile.PlainProfileID
	case profile.ModeManual:
		return e.id == state.ProfileID
	default:
		if e.id == string(profile.ModeAuto) {
			return true
		}
		return state.ProfileID != "" && e.id == state.ProfileID
	}
}

// HandleEvent processes keyboard events while the profile selector is open.
func (ps *ProfileSelectorState) HandleEvent(event tcell.Event) {
	if !ps.Active {
		return
	}
	ke, ok := event.(*tcell.EventKey)
	if !ok {
		return
	}

	switch ke.Key() {
	case tcell.KeyEsc, tcell.KeyCtrlC, tcell.KeyCtrlQ:
		ps.Close()
	case tcell.KeyEnter:
		ps.confirmSelection()
	case tcell.KeyUp:
		ps.moveSelection(-1)
	case tcell.KeyDown, tcell.KeyTab:
		ps.moveSelection(1)
	case tcell.KeyBacktab:
		ps.moveSelection(-1)
	case tcell.KeyPgUp:
		ps.moveSelection(-5)
	case tcell.KeyPgDn:
		ps.moveSelection(5)
	case tcell.KeyHome:
		ps.selected = ps.firstSelectable()
	case tcell.KeyEnd:
		for i := len(ps.entries) - 1; i >= 0; i-- {
			if !ps.entries[i].isHeader {
				ps.selected = i
				break
			}
		}
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if len(ps.query) > 0 {
			runes := []rune(ps.query)
			ps.query = string(runes[:len(runes)-1])
			ps.rebuildEntries()
		}
	case tcell.KeyRune:
		ps.query += string(ke.Rune())
		ps.rebuildEntries()
	}
}

func (ps *ProfileSelectorState) confirmSelection() {
	if ps.pane == nil || ps.pane.Buf == nil {
		ps.Close()
		return
	}
	if ps.selected < 0 || ps.selected >= len(ps.entries) {
		ps.Close()
		return
	}
	entry := ps.entries[ps.selected]
	if entry.isHeader {
		return
	}

	buf := ps.pane.Buf
	if err := buf.SetProfile(entry.id); err != nil {
		if InfoBar != nil {
			InfoBar.Error(err)
		}
	} else {
		if InfoBar != nil {
			InfoBar.Message("Profile set to ", buf.ProfileDisplay())
		}
	}
	ps.Close()
}

// Display renders the profile selector modal overlay onto the terminal screen.
func (ps *ProfileSelectorState) Display() {
	if !ps.Active || screen.Screen == nil {
		return
	}

	sw, sh := screen.Screen.Size()
	if sw < 24 || sh < 10 {
		return
	}

	boxW := sw - 8
	if boxW > 76 {
		boxW = 76
	}
	boxH := sh - 4
	if boxH > 22 {
		boxH = 22
	}
	startX := (sw - boxW) / 2
	startY := (sh - boxH) / 2

	baseStyle := config.DefStyle
	headerStyle := baseStyle.Bold(true)
	if st, ok := config.Colorscheme["statusline"]; ok {
		headerStyle = st
	}
	selStyle := baseStyle.Reverse(true)
	if st, ok := config.Colorscheme["selection"]; ok {
		selStyle = st
	}
	catStyle := baseStyle.Bold(true)
	if st, ok := config.Colorscheme["identifier"]; ok {
		catStyle = st.Bold(true)
	}
	dimStyle := baseStyle
	if st, ok := config.Colorscheme["comment"]; ok {
		dimStyle = st
	}

	// Fill modal background and border
	for y := 0; y < boxH; y++ {
		for x := 0; x < boxW; x++ {
			ch := ' '
			st := baseStyle
			if y == 0 || y == boxH-1 {
				ch = '─'
			} else if x == 0 || x == boxW-1 {
				ch = '│'
			}
			if x == 0 && y == 0 {
				ch = '┌'
			} else if x == boxW-1 && y == 0 {
				ch = '┐'
			} else if x == 0 && y == boxH-1 {
				ch = '└'
			} else if x == boxW-1 && y == boxH-1 {
				ch = '┘'
			}
			screen.SetContent(startX+x, startY+y, ch, nil, st)
		}
	}

	// Title
	curProf := "auto"
	if ps.pane != nil && ps.pane.Buf != nil {
		curProf = ps.pane.Buf.ProfileDisplay()
	}
	title := fmt.Sprintf(" Configura Profile Selector [current: %s] ", curProf)
	drawClippedText(startX+2, startY, boxW-4, title, headerStyle)

	// Search bar
	searchLine := fmt.Sprintf("Filter: %s_", ps.query)
	drawClippedText(startX+2, startY+1, boxW-4, searchLine, baseStyle)

	// Separator
	for x := 1; x < boxW-1; x++ {
		screen.SetContent(startX+x, startY+2, '─', nil, baseStyle)
	}

	// List viewport
	listTop := startY + 3
	listHeight := boxH - 5
	if listHeight < 1 {
		listHeight = 1
	}

	if ps.selected >= 0 {
		if ps.selected < ps.scroll {
			ps.scroll = ps.selected
		} else if ps.selected >= ps.scroll+listHeight {
			ps.scroll = ps.selected - listHeight + 1
		}
	}

	if len(ps.entries) == 0 {
		drawClippedText(startX+2, listTop, boxW-4, "No matching profiles", dimStyle)
	} else {
		for row := 0; row < listHeight; row++ {
			idx := ps.scroll + row
			if idx >= len(ps.entries) {
				break
			}
			e := ps.entries[idx]
			y := listTop + row
			if e.isHeader {
				drawClippedText(startX+2, y, boxW-4, "── "+e.category+" ──", catStyle)
				continue
			}

			marker := "  "
			if ps.isEntryActive(e) {
				marker = "* "
			}
			line := fmt.Sprintf("%s%-12s %s", marker, e.id, e.description)
			st := baseStyle
			if idx == ps.selected {
				st = selStyle
				for x := 1; x < boxW-1; x++ {
					screen.SetContent(startX+x, y, ' ', nil, st)
				}
			}
			drawClippedText(startX+2, y, boxW-4, line, st)
		}
	}

	// Footer hints
	hint := " ↑/↓ Navigate │ Enter Select │ Esc Cancel │ Type to filter "
	drawClippedText(startX+2, startY+boxH-1, boxW-4, hint, headerStyle)
}

func drawClippedText(x, y, maxW int, text string, style tcell.Style) {
	col := 0
	for _, r := range text {
		if col >= maxW {
			break
		}
		screen.SetContent(x+col, y, r, nil, style)
		col++
	}
}

// ProfileCmd implements the `:profile [name]` command.
func (h *BufPane) ProfileCmd(args []string) {
	if len(args) == 0 {
		ProfileSelector.Open(h)
		return
	}

	if err := h.Buf.SetProfile(args[0]); err != nil {
		InfoBar.Error(err)
		return
	}
	InfoBar.Message("Profile set to ", h.Buf.ProfileDisplay())
}

// OpenProfileSelector opens the interactive profile selector UI.
func (h *BufPane) OpenProfileSelector() bool {
	ProfileSelector.Open(h)
	return true
}

// ProfileComplete provides tab-completion for the `:profile` command.
func ProfileComplete(b *buffer.Buffer) ([]string, []string) {
	input, _ := b.GetArg()
	q := strings.ToLower(strings.TrimSpace(input))

	candidates := []string{string(profile.ModeAuto), profile.PlainProfileID}
	for _, p := range profile.DefaultRegistry.List() {
		candidates = append(candidates, p.ID)
	}

	var suggestions []string
	for _, c := range candidates {
		if q == "" || strings.HasPrefix(c, q) {
			suggestions = append(suggestions, c)
		}
	}
	return suggestions, suggestions
}
