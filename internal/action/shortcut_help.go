package action

import (
	"fmt"
	"sort"
	"strings"

	"github.com/micro-editor/micro/v2/internal/configura/theme"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/micro-editor/tcell/v2"
)

// ShortcutInfo describes one dynamically discovered keybinding entry.
type ShortcutInfo struct {
	Shortcut  string
	Command   string
	Desc      string
	Context   string
	Conflict  string
	NoVNCSafe bool
}

// ShortcutHelpState manages the searchable dynamic shortcut reference overlay.
type ShortcutHelpState struct {
	Active   bool
	pane     *BufPane
	query    string
	entries  []ShortcutInfo
	selected int
	scroll   int
}

// ShortcutHelp is the global dynamic shortcut reference instance.
var ShortcutHelp = &ShortcutHelpState{}

// CollectDynamicShortcuts inspects actual registered nav prefix commands and bufdefaults.
func CollectDynamicShortcuts() []ShortcutInfo {
	var out []ShortcutInfo
	keyCounts := make(map[string]int)

	prefix := NavController.PrefixLabel()
	if NavController.IsNoVNCEnabled() {
		for _, nc := range NavPrefixCommands {
			k := nc.Key
			if k == " " {
				k = "Space"
			}
			sc := prefix + " " + k
			keyCounts[sc]++
			out = append(out, ShortcutInfo{
				Shortcut:  sc,
				Command:   nc.Action,
				Desc:      nc.Desc,
				Context:   "Global (Nav Prefix)",
				NoVNCSafe: true,
			})
		}
	}

	keys := make([]string, 0, len(bufdefaults))
	for k := range bufdefaults {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		act := bufdefaults[k]
		keyCounts[k]++
		out = append(out, ShortcutInfo{
			Shortcut:  k,
			Command:   act,
			Desc:      "Editor binding: " + act,
			Context:   "Editor",
			NoVNCSafe: isNoVNCSafeKey(k),
		})
	}

	for i := range out {
		if keyCounts[out[i].Shortcut] > 1 {
			out[i].Conflict = "duplicate-key"
		}
	}
	return out
}

func isNoVNCSafeKey(key string) bool {
	if strings.HasPrefix(key, "Alt") || strings.HasPrefix(key, "F") {
		return false
	}
	switch key {
	case "CtrlBackslash", "CtrlRightSq", "CtrlCarat", "CtrlUnderscore", "CtrlSpace":
		return false
	}
	return true
}

// Open opens the dynamic shortcut reference overlay.
func (sh *ShortcutHelpState) Open(bp *BufPane) {
	if bp == nil {
		return
	}
	sh.Active = true
	sh.pane = bp
	sh.query = ""
	sh.selected = 0
	sh.scroll = 0
	sh.rebuild()
}

// Close closes the shortcut reference overlay.
func (sh *ShortcutHelpState) Close() {
	sh.Active = false
	sh.pane = nil
	sh.query = ""
	sh.entries = nil
	sh.selected = 0
	sh.scroll = 0
}

func (sh *ShortcutHelpState) rebuild() {
	q := strings.ToLower(strings.TrimSpace(sh.query))
	all := CollectDynamicShortcuts()
	sh.entries = sh.entries[:0]
	for _, it := range all {
		if q == "" || strings.Contains(strings.ToLower(it.Shortcut), q) ||
			strings.Contains(strings.ToLower(it.Command), q) ||
			strings.Contains(strings.ToLower(it.Desc), q) ||
			strings.Contains(strings.ToLower(it.Context), q) {
			sh.entries = append(sh.entries, it)
		}
	}
	if sh.selected >= len(sh.entries) {
		sh.selected = len(sh.entries) - 1
	}
	if sh.selected < 0 {
		sh.selected = 0
	}
}

// HandleEvent processes keyboard navigation inside ShortcutHelp.
func (sh *ShortcutHelpState) HandleEvent(event tcell.Event) bool {
	if !sh.Active {
		return false
	}
	ke, ok := event.(*tcell.EventKey)
	if !ok {
		return true
	}
	switch ke.Key() {
	case tcell.KeyEsc, tcell.KeyCtrlC, tcell.KeyCtrlQ:
		sh.Close()
		return true
	case tcell.KeyUp:
		if sh.selected > 0 {
			sh.selected--
		}
		return true
	case tcell.KeyDown:
		if sh.selected < len(sh.entries)-1 {
			sh.selected++
		}
		return true
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if len(sh.query) > 0 {
			r := []rune(sh.query)
			sh.query = string(r[:len(r)-1])
			sh.rebuild()
		}
		return true
	case tcell.KeyRune:
		sh.query += string(ke.Rune())
		sh.rebuild()
		return true
	}
	return true
}

// Display renders the centered dynamic shortcut reference overlay.
func (sh *ShortcutHelpState) Display() {
	if !sh.Active || screen.Screen == nil {
		return
	}
	sw, shH := screen.Screen.Size()
	w := sw - 4
	if w > 84 {
		w = 84
	}
	h := shH - 4
	if h > 20 {
		h = 20
	}
	if w < 40 || h < 8 {
		return
	}
	x := (sw - w) / 2
	y := (shH - h) / 2

	th := theme.DefaultRegistry.Active()
	bg := th.StylePanel()
	selSt := th.StyleSelection()
	borderSt := th.StyleHeader()

	for row := 0; row < h; row++ {
		fillRect(x, y+row, w, 1, ' ', bg)
	}
	drawClippedText(x+2, y, w-4, fmt.Sprintf(" SHORTCUT REFERENCE (noVNC=%v  Esc:Close) ", NavController.IsNoVNCEnabled()), borderSt)
	drawClippedText(x+2, y+1, w-4, fmt.Sprintf("Search: %s_", sh.query), bg)

	listH := h - 3
	if sh.selected < sh.scroll {
		sh.scroll = sh.selected
	} else if sh.selected >= sh.scroll+listH {
		sh.scroll = sh.selected - listH + 1
	}

	for i := 0; i < listH; i++ {
		idx := sh.scroll + i
		if idx >= len(sh.entries) {
			break
		}
		it := sh.entries[idx]
		st := bg
		if idx == sh.selected {
			st = selSt
			fillRect(x+1, y+2+i, w-2, 1, ' ', selSt)
		}
		tag := "STD"
		if it.NoVNCSafe {
			tag = "noVNC"
		}
		if it.Conflict != "" {
			tag += "!"
		}
		line := fmt.Sprintf("%-14s %-22s [%-6s] %s", it.Shortcut, it.Command, tag, it.Desc)
		drawClippedText(x+2, y+2+i, w-4, line, st)
	}
}

// ShortcutHelpCmd implements `:keys` / `:shortcuts`.
func (h *BufPane) ShortcutHelpCmd(args []string) {
	ShortcutHelp.Open(h)
}
