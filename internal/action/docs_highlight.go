package action

import (
	"fmt"
	"strings"
	"sync"

	"github.com/micro-editor/micro/v2/internal/config"
	"github.com/micro-editor/micro/v2/internal/configura/docs"
	"github.com/micro-editor/micro/v2/internal/configura/theme"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/micro-editor/micro/v2/pkg/highlight"
	"github.com/micro-editor/tcell/v2"
)

// DocRenderOptions controls documentation syntax highlighting and visual features.
type DocRenderOptions struct {
	SyntaxHighlighting bool
	LineNumbers        bool
	CodeFolding        bool
	InlineCode         bool
	AutoDetect         bool
}

// CurrentDocRenderOptions reads documentation rendering settings from GlobalSettings.
func CurrentDocRenderOptions() DocRenderOptions {
	opts := DocRenderOptions{
		SyntaxHighlighting: true,
		LineNumbers:        true,
		CodeFolding:        true,
		InlineCode:         true,
		AutoDetect:         true,
	}
	if v, ok := config.GetGlobalOption("configura.docs.syntax").(bool); ok {
		opts.SyntaxHighlighting = v
	}
	if v, ok := config.GetGlobalOption("configura.docs.linenumbers").(bool); ok {
		opts.LineNumbers = v
	}
	if v, ok := config.GetGlobalOption("configura.docs.folding").(bool); ok {
		opts.CodeFolding = v
	}
	if v, ok := config.GetGlobalOption("configura.docs.inlinecode").(bool); ok {
		opts.InlineCode = v
	}
	if v, ok := config.GetGlobalOption("configura.docs.autodetect").(bool); ok {
		opts.AutoDetect = v
	}
	return opts
}

type docLineStates struct {
	mu      sync.Mutex
	lines   [][]byte
	states  []highlight.State
	matches []highlight.LineMatch
}

func newDocLineStates(lines []string) *docLineStates {
	b := make([][]byte, len(lines))
	for i, l := range lines {
		b[i] = []byte(l)
	}
	return &docLineStates{
		lines:   b,
		states:  make([]highlight.State, len(lines)),
		matches: make([]highlight.LineMatch, len(lines)),
	}
}

func (d *docLineStates) LineBytes(n int) []byte {
	if n < 0 || n >= len(d.lines) {
		return nil
	}
	return d.lines[n]
}
func (d *docLineStates) LinesNum() int                     { return len(d.lines) }
func (d *docLineStates) State(n int) highlight.State       { return d.states[n] }
func (d *docLineStates) SetState(n int, s highlight.State) { d.states[n] = s }
func (d *docLineStates) SetMatch(n int, m highlight.LineMatch) {
	d.matches[n] = m
}
func (d *docLineStates) Lock()   { d.mu.Lock() }
func (d *docLineStates) Unlock() { d.mu.Unlock() }

var (
	syntaxDefCacheMu sync.RWMutex
	syntaxDefCache   = make(map[string]*highlight.Def)
)

func loadCachedSyntaxDef(name string) *highlight.Def {
	if name == "" || name == "default" {
		return nil
	}
	syntaxDefCacheMu.RLock()
	if def, ok := syntaxDefCache[name]; ok {
		syntaxDefCacheMu.RUnlock()
		return def
	}
	syntaxDefCacheMu.RUnlock()

	var found *highlight.Def
	for _, f := range config.ListRuntimeFiles(config.RTSyntax) {
		if f.Name() != name {
			continue
		}
		data, err := f.Data()
		if err != nil {
			continue
		}
		header, err := highlight.MakeHeaderYaml(data)
		if err != nil {
			continue
		}
		file, err := highlight.ParseFile(data)
		if err != nil {
			continue
		}
		def, err := highlight.ParseDef(file, header)
		if err == nil {
			found = def
		}
		break
	}

	syntaxDefCacheMu.Lock()
	syntaxDefCache[name] = found
	syntaxDefCacheMu.Unlock()
	return found
}

// HighlightCodeLines highlights a slice of code lines using Micro's shared pkg/highlight engine.
func HighlightCodeLines(syntaxName string, lines []string) []highlight.LineMatch {
	if len(lines) == 0 {
		return nil
	}
	def := loadCachedSyntaxDef(syntaxName)
	if def == nil {
		return nil
	}
	ds := newDocLineStates(lines)
	hl := highlight.NewHighlighter(def)
	hl.HighlightStates(ds)
	hl.HighlightMatches(ds, 0, len(lines)-1)
	return ds.matches
}

// StyleForHighlightGroup maps a Micro highlight.Group to a theme-aware tcell.Style.
func StyleForHighlightGroup(g highlight.Group, base tcell.Style) tcell.Style {
	name := g.String()
	if name == "" || name == "default" {
		return base
	}
	if st, ok := config.Colorscheme[name]; ok {
		return st
	}

	th := theme.DefaultRegistry.Active()
	switch {
	case strings.HasPrefix(name, "comment"):
		return th.StyleMuted()
	case strings.HasPrefix(name, "constant.string"):
		return th.StyleSuccess()
	case strings.HasPrefix(name, "constant.number"), strings.HasPrefix(name, "constant.bool"):
		return th.StyleWarning()
	case strings.HasPrefix(name, "constant"), strings.HasPrefix(name, "statement"), strings.HasPrefix(name, "preproc"), strings.HasPrefix(name, "type"):
		return th.StyleCyan()
	case strings.HasPrefix(name, "identifier"), strings.HasPrefix(name, "special"):
		return th.StylePurple()
	case strings.HasPrefix(name, "symbol"):
		return th.StyleMagenta()
	case strings.HasPrefix(name, "error"):
		return th.StyleError()
	default:
		return base
	}
}

// RenderedDocSpan represents a styled text segment on a rendered preview line.
type RenderedDocSpan struct {
	Text  string
	Style tcell.Style
}

// RenderedDocLine represents a single line ready for terminal rendering.
type RenderedDocLine struct {
	BlockIdx int
	Spans    []RenderedDocSpan
}

// BuildRenderedDocLines converts a ParsedDocument into cached, syntax-highlighted lines.
func BuildRenderedDocLines(doc *docs.ParsedDocument, opts DocRenderOptions) []RenderedDocLine {
	if doc == nil {
		return nil
	}
	th := theme.DefaultRegistry.Active()
	gl := theme.DefaultRegistry.Glyphs()
	baseSt := th.StylePanel()

	var out []RenderedDocLine
	for bi, blk := range doc.Blocks {
		switch blk.Kind {
		case docs.BlockHeading, docs.BlockManSection:
			for _, l := range blk.Lines {
				out = append(out, RenderedDocLine{
					BlockIdx: bi,
					Spans:    []RenderedDocSpan{{Text: l, Style: th.StyleCyan().Bold(true)}},
				})
			}
		case docs.BlockList:
			for _, l := range blk.Lines {
				out = append(out, RenderedDocLine{
					BlockIdx: bi,
					Spans:    renderProseSpans(l, opts.InlineCode, th.StylePurple(), th),
				})
			}
		case docs.BlockProse:
			for _, l := range blk.Lines {
				out = append(out, RenderedDocLine{
					BlockIdx: bi,
					Spans:    renderProseSpans(l, opts.InlineCode, baseSt, th),
				})
			}
		case docs.BlockCode:
			langLabel := blk.Detected.SyntaxName
			if blk.Detected.ProfileID != "" {
				langLabel = blk.Detected.ProfileID
			}
			if langLabel == "" || langLabel == "default" {
				langLabel = "code"
			}
			if opts.CodeFolding && blk.Folded {
				out = append(out, RenderedDocLine{
					BlockIdx: bi,
					Spans: []RenderedDocSpan{{
						Text:  fmt.Sprintf("%s [folded %d lines: %s] (press 'z' to expand)", gl.FolderClose, len(blk.Lines), langLabel),
						Style: th.StyleWarning(),
					}},
				})
				continue
			}

			out = append(out, RenderedDocLine{
				BlockIdx: bi,
				Spans: []RenderedDocSpan{{
					Text:  fmt.Sprintf("%c─ [%s] (%s)", gl.CornerTL, langLabel, blk.Detected.Source),
					Style: th.StylePurple(),
				}},
			})

			var matches []highlight.LineMatch
			if opts.SyntaxHighlighting {
				syn := blk.Detected.SyntaxName
				if !opts.AutoDetect && blk.LangHint == "" {
					syn = "default"
				}
				matches = HighlightCodeLines(syn, blk.Lines)
			}

			numW := len(fmt.Sprintf("%d", len(blk.Lines)))
			if numW < 2 {
				numW = 2
			}

			for li, line := range blk.Lines {
				var spans []RenderedDocSpan
				if opts.LineNumbers {
					spans = append(spans, RenderedDocSpan{
						Text:  fmt.Sprintf("%*d %c ", numW, li+1, gl.BorderV),
						Style: th.StyleMuted(),
					})
				}
				if matches != nil && li < len(matches) && len(matches[li]) > 0 {
					spans = append(spans, lineMatchToSpans(line, matches[li], baseSt)...)
				} else {
					spans = append(spans, RenderedDocSpan{Text: line, Style: baseSt})
				}
				out = append(out, RenderedDocLine{BlockIdx: bi, Spans: spans})
			}
		}
	}
	return out
}

func renderProseSpans(line string, highlightInline bool, baseSt tcell.Style, th *theme.Theme) []RenderedDocSpan {
	if !highlightInline {
		return []RenderedDocSpan{{Text: line, Style: baseSt}}
	}
	inlineSpans := docs.ParseInlineSpans(line)
	out := make([]RenderedDocSpan, 0, len(inlineSpans))
	for _, s := range inlineSpans {
		st := baseSt
		text := s.Text
		if s.IsCode {
			st = th.StyleCyan()
			text = "`" + s.Text + "`"
		}
		out = append(out, RenderedDocSpan{Text: text, Style: st})
	}
	return out
}

func lineMatchToSpans(line string, m highlight.LineMatch, baseSt tcell.Style) []RenderedDocSpan {
	runes := []rune(line)
	if len(runes) == 0 {
		return []RenderedDocSpan{{Text: "", Style: baseSt}}
	}
	var spans []RenderedDocSpan
	curStyle := baseSt
	var buf strings.Builder
	for i, r := range runes {
		if g, ok := m[i]; ok {
			if buf.Len() > 0 {
				spans = append(spans, RenderedDocSpan{Text: buf.String(), Style: curStyle})
				buf.Reset()
			}
			curStyle = StyleForHighlightGroup(g, baseSt)
		}
		buf.WriteRune(r)
	}
	if buf.Len() > 0 {
		spans = append(spans, RenderedDocSpan{Text: buf.String(), Style: curStyle})
	}
	return spans
}

func drawRenderedDocLine(x, y, maxW int, rline RenderedDocLine) {
	col := 0
	for _, sp := range rline.Spans {
		for _, r := range sp.Text {
			if col >= maxW {
				return
			}
			screen.SetContent(x+col, y, r, nil, sp.Style)
			col++
		}
	}
}
