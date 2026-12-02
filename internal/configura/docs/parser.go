package docs

import "strings"

// BlockKind classifies a parsed documentation block.
type BlockKind int

const (
	BlockProse BlockKind = iota
	BlockHeading
	BlockCode
	BlockList
	BlockManSection
)

// InlineSpan represents a segment of a prose line, either plain text or inline code.
type InlineSpan struct {
	Text   string
	IsCode bool
}

// Block represents a parsed structural section of a documentation file.
type Block struct {
	Kind      BlockKind
	Level     int
	LangHint  string
	Detected  DetectResult
	Lines     []string
	StartLine int
	Folded    bool
}

// ParsedDocument holds the cached block model of a documentation entry.
type ParsedDocument struct {
	Format DocFormat
	Blocks []Block
}

// ParseDocument parses documentation content into structured blocks without executing anything.
func ParseDocument(content string, entry DocEntry) *ParsedDocument {
	doc := &ParsedDocument{
		Format: entry.Format,
	}
	if content == "" {
		return doc
	}

	lines := strings.Split(content, "\n")

	// Pure example or config files are treated as a single highlighted code block.
	if entry.IsExample || isConfigFilename(entry.Title) {
		det := DetectLanguage("", lines, entry)
		doc.Blocks = []Block{{
			Kind:      BlockCode,
			LangHint:  det.SyntaxName,
			Detected:  det,
			Lines:     lines,
			StartLine: 0,
		}}
		return doc
	}

	if entry.Format == FormatMan {
		doc.Blocks = parseManBlocks(lines, entry)
		return doc
	}

	doc.Blocks = parseMarkdownAndProseBlocks(lines, entry)
	return doc
}

func isConfigFilename(name string) bool {
	l := strings.ToLower(strings.TrimSuffix(name, ".gz"))
	for _, ext := range []string{".conf", ".nft", ".yaml", ".yml", ".json", ".toml", ".ini", ".cf", ".service", ".timer", ".socket", ".sh", ".py", ".go", ".ldif"} {
		if strings.HasSuffix(l, ext) {
			return true
		}
	}
	return false
}

func parseMarkdownAndProseBlocks(lines []string, entry DocEntry) []Block {
	var blocks []Block
	inFence := false
	fenceMarker := ""
	fenceLang := ""
	fenceStart := 0
	var fenceLines []string
	var proseLines []string
	proseStart := 0

	flushProse := func() {
		if len(proseLines) == 0 {
			return
		}
		blocks = append(blocks, Block{
			Kind:      BlockProse,
			Lines:     proseLines,
			StartLine: proseStart,
		})
		proseLines = nil
	}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		if inFence {
			if strings.HasPrefix(trimmed, fenceMarker) {
				det := DetectLanguage(fenceLang, fenceLines, entry)
				blocks = append(blocks, Block{
					Kind:      BlockCode,
					LangHint:  fenceLang,
					Detected:  det,
					Lines:     fenceLines,
					StartLine: fenceStart,
				})
				inFence = false
				fenceMarker = ""
				fenceLang = ""
				fenceLines = nil
				proseStart = i + 1
			} else {
				fenceLines = append(fenceLines, line)
			}
			continue
		}

		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			flushProse()
			marker := trimmed[:3]
			lang := strings.TrimSpace(trimmed[3:])
			if idx := strings.IndexAny(lang, " \t"); idx >= 0 {
				lang = lang[:idx]
			}
			inFence = true
			fenceMarker = marker
			fenceLang = lang
			fenceStart = i + 1
			fenceLines = nil
			continue
		}

		if m := mdHeadingRe.FindStringSubmatch(trimmed); len(m) == 3 {
			flushProse()
			blocks = append(blocks, Block{
				Kind:      BlockHeading,
				Level:     len(m[1]),
				Lines:     []string{line},
				StartLine: i,
			})
			proseStart = i + 1
			continue
		}

		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			flushProse()
			blocks = append(blocks, Block{
				Kind:      BlockList,
				Lines:     []string{line},
				StartLine: i,
			})
			proseStart = i + 1
			continue
		}

		if len(proseLines) == 0 {
			proseStart = i
		}
		proseLines = append(proseLines, line)
	}

	// Gracefully close unclosed/malformed code fence at EOF
	if inFence {
		det := DetectLanguage(fenceLang, fenceLines, entry)
		blocks = append(blocks, Block{
			Kind:      BlockCode,
			LangHint:  fenceLang,
			Detected:  det,
			Lines:     fenceLines,
			StartLine: fenceStart,
		})
	} else {
		flushProse()
	}

	return blocks
}

func parseManBlocks(lines []string, entry DocEntry) []Block {
	var blocks []Block
	inExamples := false
	var codeLines []string
	codeStart := 0

	flushCode := func() {
		if len(codeLines) == 0 {
			return
		}
		det := DetectLanguage("", codeLines, entry)
		blocks = append(blocks, Block{
			Kind:      BlockCode,
			LangHint:  det.SyntaxName,
			Detected:  det,
			Lines:     codeLines,
			StartLine: codeStart,
		})
		codeLines = nil
	}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if manSecRe.MatchString(trimmed) && !strings.HasPrefix(line, " ") {
			flushCode()
			inExamples = strings.Contains(trimmed, "EXAMPLE")
			blocks = append(blocks, Block{
				Kind:      BlockManSection,
				Level:     1,
				Lines:     []string{line},
				StartLine: i,
			})
			continue
		}

		// Indented example lines inside EXAMPLES section
		if inExamples && (strings.HasPrefix(line, "       ") || strings.HasPrefix(line, "\t") || strings.HasPrefix(trimmed, "$ ") || strings.HasPrefix(trimmed, "# ")) && trimmed != "" {
			if len(codeLines) == 0 {
				codeStart = i
			}
			codeLines = append(codeLines, line)
			continue
		}

		flushCode()
		blocks = append(blocks, Block{
			Kind:      BlockProse,
			Lines:     []string{line},
			StartLine: i,
		})
	}
	flushCode()
	return blocks
}

// ParseInlineSpans splits a line into prose and `inline code` spans.
func ParseInlineSpans(line string) []InlineSpan {
	if !strings.Contains(line, "`") {
		return []InlineSpan{{Text: line, IsCode: false}}
	}

	var spans []InlineSpan
	rest := line
	for len(rest) > 0 {
		start := strings.IndexByte(rest, '`')
		if start < 0 {
			spans = append(spans, InlineSpan{Text: rest, IsCode: false})
			break
		}
		if start > 0 {
			spans = append(spans, InlineSpan{Text: rest[:start], IsCode: false})
		}
		after := rest[start+1:]
		end := strings.IndexByte(after, '`')
		if end < 0 {
			// Unclosed backtick: treat remainder as plain prose
			spans = append(spans, InlineSpan{Text: rest[start:], IsCode: false})
			break
		}
		spans = append(spans, InlineSpan{Text: after[:end], IsCode: true})
		rest = after[end+1:]
	}
	return spans
}
