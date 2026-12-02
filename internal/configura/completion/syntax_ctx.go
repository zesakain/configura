package completion

import (
	"strings"
	"unicode"

	"github.com/micro-editor/micro/v2/internal/configura/intelligence"
)

// TokenRole describes what grammatical element is expected at the cursor.
type TokenRole int

const (
	RoleTopLevel TokenRole = iota
	RoleBlockHeader
	RoleDirective
	RoleParameter
	RoleValue
	RoleExpression
	RoleVerdict
	RoleComment
)

// SyntaxContext holds parsed structural and grammatical context at the cursor.
type SyntaxContext struct {
	ProfileID      string
	BlockPath      []string
	NestingLevel   int
	CurrentSection string
	CurrentBlock   string
	InComment      bool
	PrevTokens     []string
	PreviousToken  string
	CurrentParam   string
	AssignmentOp   string // "=", ":", or ""
	ExpectedRole   TokenRole
	TargetVersion  string
}

const maxLookbackLines = 400

// AnalyzeContext performs fast, error-tolerant, bounded-window context analysis
// for incomplete or valid configuration documents.
func AnalyzeContext(ctx Context) SyntaxContext {
	sc := SyntaxContext{
		ProfileID:     strings.ToLower(ctx.ProfileID),
		TargetVersion: intelligence.DefaultCatalog.TargetVersion(ctx.ProfileID),
	}

	lineIdx := ctx.LineNumber
	if lineIdx < 0 {
		lineIdx = 0
	}
	if lineIdx >= len(ctx.Lines) && len(ctx.Lines) > 0 {
		lineIdx = len(ctx.Lines) - 1
	}

	// Detect comment on current line before cursor.
	if isInLineComment(ctx.BeforeCursor, sc.ProfileID) {
		sc.InComment = true
		sc.ExpectedRole = RoleComment
		return sc
	}

	// Bounded lookback for large documents so keystroke latency stays sub-millisecond.
	startLine := 0
	if lineIdx > maxLookbackLines {
		startLine = lineIdx - maxLookbackLines
	}

	var blockStack []string
	var lastSection string
	var pendingHeader string
	for i := startLine; i <= lineIdx && i < len(ctx.Lines); i++ {
		line := ctx.Lines[i]
		if i == ctx.LineNumber {
			line = ctx.BeforeCursor
		}
		trimmed := strings.TrimSpace(stripLineComment(line, sc.ProfileID))
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") && len(trimmed) > 2 {
			lastSection = strings.TrimSpace(trimmed[1 : len(trimmed)-1])
		} else if strings.HasSuffix(trimmed, ":") && !strings.ContainsAny(trimmed[:len(trimmed)-1], " \t") {
			lastSection = strings.TrimSuffix(trimmed, ":")
		}

		// Handle multiple '{' or '}' on the same line segment-by-segment.
		hasBrace := false
		for _, ch := range []byte(trimmed) {
			switch ch {
			case '{':
				hasBrace = true
				src := trimmed
				if strings.HasPrefix(src, "{") && pendingHeader != "" {
					src = pendingHeader + " {"
				}
				pendingHeader = ""
				name := extractBlockNameBeforeBrace(src, blockStack)
				blockStack = append(blockStack, name)
			case '}':
				hasBrace = true
				pendingHeader = ""
				if len(blockStack) > 0 {
					blockStack = blockStack[:len(blockStack)-1]
				}
			}
		}
		if !hasBrace && i < lineIdx && !strings.HasSuffix(trimmed, ";") {
			pendingHeader = trimmed
		} else if hasBrace {
			pendingHeader = ""
		}
	}

	sc.BlockPath = blockStack
	sc.NestingLevel = len(blockStack)
	if len(blockStack) > 0 {
		sc.CurrentBlock = blockStack[len(blockStack)-1]
	}
	sc.CurrentSection = lastSection
	if sc.CurrentSection == "" {
		sc.CurrentSection = sc.CurrentBlock
	}

	// Analyze tokens on the current statement (after last ';', '{', '}').
	beforePrefix := strings.TrimRightFunc(ctx.BeforeCursor, func(r rune) bool {
		return isTokenRune(r)
	})
	if ctx.Prefix == "" {
		beforePrefix = ctx.BeforeCursor
	}
	stmt := beforePrefix
	if idx := strings.LastIndexAny(stmt, ";{}"); idx >= 0 {
		stmt = stmt[idx+1:]
	}
	stmtTrimmed := strings.TrimSpace(stmt)

	// Check for assignment operator (= or :) indicating parameter -> value position.
	if eqIdx := strings.LastIndexAny(stmtTrimmed, "=:"); eqIdx >= 0 {
		op := string(stmtTrimmed[eqIdx])
		lhs := strings.TrimSpace(stmtTrimmed[:eqIdx])
		lhsFields := strings.Fields(lhs)
		if len(lhsFields) > 0 {
			sc.CurrentParam = lhsFields[len(lhsFields)-1]
			sc.AssignmentOp = op
			sc.ExpectedRole = RoleValue
		}
		sc.PrevTokens = strings.Fields(stmtTrimmed)
		if len(sc.PrevTokens) > 0 {
			sc.PreviousToken = sc.PrevTokens[len(sc.PrevTokens)-1]
		}
		return sc
	}

	fields := strings.Fields(stmtTrimmed)
	sc.PrevTokens = fields
	if len(fields) > 0 {
		sc.PreviousToken = fields[len(fields)-1]
		sc.CurrentParam = fields[0]
		sc.ExpectedRole = RoleParameter
	} else if sc.NestingLevel > 0 || sc.CurrentSection != "" {
		sc.ExpectedRole = RoleDirective
	} else {
		sc.ExpectedRole = RoleTopLevel
	}

	return sc
}

func extractBlockNameBeforeBrace(line string, stack []string) string {
	head := strings.TrimSpace(strings.SplitN(line, "{", 2)[0])
	fields := strings.Fields(head)
	if len(fields) > 0 {
		return fields[0]
	}
	if len(stack) > 0 {
		return stack[len(stack)-1]
	}
	return "block"
}

func stripLineComment(line, profileID string) string {
	inSingle, inDouble := false, false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '\'' && !inDouble {
			inSingle = !inSingle
		} else if c == '"' && !inSingle {
			inDouble = !inDouble
		} else if !inSingle && !inDouble {
			if c == '#' {
				return line[:i]
			}
			if c == ';' && (profileID == "ini" || profileID == "wireguard" || profileID == "systemd" || profileID == "networkmanager") {
				return line[:i]
			}
			if c == '/' && i+1 < len(line) && line[i+1] == '/' {
				return line[:i]
			}
		}
	}
	return line
}

func isInLineComment(beforeCursor, profileID string) bool {
	return len(stripLineComment(beforeCursor, profileID)) < len(beforeCursor)
}

// IsValueDelimiter returns true if r can transition the cursor into parameter/value position.
func IsValueDelimiter(r rune) bool {
	return r == ' ' || r == '=' || r == ':' || unicode.IsSpace(r)
}
