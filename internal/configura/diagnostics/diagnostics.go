package diagnostics

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v2"

	"github.com/micro-editor/micro/v2/internal/configura/intelligence"
)

// Severity indicates the severity of a diagnostic.
type Severity int

const (
	SeverityError Severity = iota
	SeverityWarning
	SeverityInfo
	SeverityHint
)

// Tag returns an ASCII-safe severity label.
func (s Severity) Tag() string {
	switch s {
	case SeverityError:
		return "ERR"
	case SeverityWarning:
		return "WRN"
	case SeverityInfo:
		return "INF"
	default:
		return "HNT"
	}
}

// Fix represents an undo-safe quick fix for a diagnostic.
type Fix struct {
	Title    string
	Line     int
	StartCol int
	EndCol   int
	NewText  string
}

// Diagnostic represents a configuration issue at a 0-based line and column.
type Diagnostic struct {
	Line     int
	Column   int
	EndCol   int
	Severity Severity
	Code     string
	Message  string
	Source   string
	Fix      *Fix
}

// Analyze runs lightweight profile-aware static diagnostics on buffer lines.
func Analyze(profileID string, lines []string) []Diagnostic {
	id := strings.ToLower(profileID)
	var diags []Diagnostic
	switch id {
	case "yaml":
		diags = analyzeYAML(lines)
	case "docker-compose", "ansible":
		diags = analyzeYAML(lines)
	case "json":
		diags = analyzeJSON(lines)
	case "nftables":
		diags = analyzeNftables(lines)
	case "nginx":
		diags = analyzeNginx(lines)
	case "wireguard":
		diags = analyzeWireGuard(lines)
	case "sieve":
		diags = analyzeSieve(lines)
	case "ldif":
		diags = analyzeLDIF(lines)
	case "roundcube":
		diags = analyzeRoundcube(lines)
	}
	if sk, ok := intelligence.DefaultCatalog.Get(id); ok {
		kDiags := intelligence.AnalyzeKnowledge(sk, lines, intelligence.DefaultCatalog.TargetVersion(id))
		for _, kd := range kDiags {
			sev := SeverityWarning
			switch kd.Severity {
			case "error":
				sev = SeverityError
			case "info":
				sev = SeverityInfo
			}
			diags = append(diags, Diagnostic{
				Line:     kd.Line,
				Column:   kd.Column,
				EndCol:   kd.EndCol,
				Severity: sev,
				Code:     kd.Code,
				Message:  kd.Message,
				Source:   "intelligence",
			})
		}
	}
	return diags
}

var yamlLineErrRe = regexp.MustCompile(`line (\d+):`)

func analyzeYAML(lines []string) []Diagnostic {
	var diags []Diagnostic

	// Tab indentation check (YAML forbids tabs for indentation)
	for i, l := range lines {
		if strings.HasPrefix(l, "\t") {
			diags = append(diags, Diagnostic{
				Line:     i,
				Column:   0,
				EndCol:   1,
				Severity: SeverityError,
				Code:     "yaml-tab-indent",
				Message:  "Tabs are not allowed for YAML indentation; use spaces",
				Source:   "yaml-static",
				Fix: &Fix{
					Title:    "Replace leading tab with 2 spaces",
					Line:     i,
					StartCol: 0,
					EndCol:   1,
					NewText:  "  ",
				},
			})
		}
	}

	text := strings.Join(lines, "\n")
	var root yaml.MapSlice
	if err := yaml.Unmarshal([]byte(text), &root); err != nil {
		lineNum := 0
		if m := yamlLineErrRe.FindStringSubmatch(err.Error()); len(m) == 2 {
			if n, convErr := strconv.Atoi(m[1]); convErr == nil && n > 0 {
				lineNum = n - 1
			}
		}
		diags = append(diags, Diagnostic{
			Line:     lineNum,
			Column:   0,
			EndCol:   0,
			Severity: SeverityError,
			Code:     "yaml-syntax",
			Message:  err.Error(),
			Source:   "yaml-parser",
		})
		return diags
	}

	diags = append(diags, checkYAMLDuplicates(root, "")...)
	return diags
}

func checkYAMLDuplicates(ms yaml.MapSlice, prefix string) []Diagnostic {
	var diags []Diagnostic
	seen := make(map[string]bool, len(ms))
	for _, item := range ms {
		k := fmt.Sprint(item.Key)
		full := k
		if prefix != "" {
			full = prefix + "." + k
		}
		if seen[k] {
			diags = append(diags, Diagnostic{
				Line:     0,
				Column:   0,
				Severity: SeverityWarning,
				Code:     "yaml-duplicate-key",
				Message:  "Duplicate YAML key: " + full,
				Source:   "yaml-static",
			})
		}
		seen[k] = true
		if child, ok := item.Value.(yaml.MapSlice); ok {
			diags = append(diags, checkYAMLDuplicates(child, full)...)
		}
	}
	return diags
}

func analyzeJSON(lines []string) []Diagnostic {
	text := strings.Join(lines, "\n")
	if strings.TrimSpace(text) == "" {
		return nil
	}
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		line, col := 0, 0
		if synErr, ok := err.(*json.SyntaxError); ok {
			line, col = offsetToLineCol(text, int(synErr.Offset))
		}
		return []Diagnostic{{
			Line:     line,
			Column:   col,
			EndCol:   col + 1,
			Severity: SeverityError,
			Code:     "json-syntax",
			Message:  err.Error(),
			Source:   "json-parser",
		}}
	}
	return nil
}

func offsetToLineCol(text string, offset int) (int, int) {
	if offset < 0 {
		return 0, 0
	}
	if offset > len(text) {
		offset = len(text)
	}
	line, col := 0, 0
	for i := 0; i < offset; i++ {
		if text[i] == '\n' {
			line++
			col = 0
		} else {
			col++
		}
	}
	return line, col
}

func analyzeNftables(lines []string) []Diagnostic {
	diags := checkBraceBalance(lines, "nftables-static")

	typos := map[string]string{
		"accpet":  "accept",
		"acccpt":  "accept",
		"dorp":    "drop",
		"rejcet":  "reject",
		"polciy":  "policy",
		"flsuh":   "flush",
		"protcol": "protocol",
		"countre": "counter",
	}

	for i, l := range lines {
		if idx := strings.Index(l, "#"); idx >= 0 {
			l = l[:idx]
		}
		for wrong, right := range typos {
			if col := findWordIndex(l, wrong); col >= 0 {
				diags = append(diags, Diagnostic{
					Line:     i,
					Column:   col,
					EndCol:   col + len(wrong),
					Severity: SeverityError,
					Code:     "nft-typo",
					Message:  fmt.Sprintf("Possible typo %q; did you mean %q?", wrong, right),
					Source:   "nftables-static",
					Fix: &Fix{
						Title:    fmt.Sprintf("Replace %q with %q", wrong, right),
						Line:     i,
						StartCol: col,
						EndCol:   col + len(wrong),
						NewText:  right,
					},
				})
			}
		}
	}
	return diags
}

func analyzeNginx(lines []string) []Diagnostic {
	diags := checkBraceBalance(lines, "nginx-static")

	typos := map[string]string{
		"proxy_pas":   "proxy_pass",
		"listne":      "listen",
		"server_nam":  "server_name",
		"locatoin":    "location",
		"serer":       "server",
		"return_code": "return",
	}

	for i, raw := range lines {
		l := raw
		if idx := strings.Index(l, "#"); idx >= 0 {
			l = l[:idx]
		}
		trimmed := strings.TrimSpace(l)
		if trimmed == "" {
			continue
		}
		for wrong, right := range typos {
			if col := findWordIndex(l, wrong); col >= 0 {
				diags = append(diags, Diagnostic{
					Line:     i,
					Column:   col,
					EndCol:   col + len(wrong),
					Severity: SeverityWarning,
					Code:     "nginx-typo",
					Message:  fmt.Sprintf("Possible typo %q; did you mean %q?", wrong, right),
					Source:   "nginx-static",
					Fix: &Fix{
						Title:    fmt.Sprintf("Replace %q with %q", wrong, right),
						Line:     i,
						StartCol: col,
						EndCol:   col + len(wrong),
						NewText:  right,
					},
				})
			}
		}
		if !strings.HasSuffix(trimmed, "{") && !strings.HasSuffix(trimmed, "}") && !strings.HasSuffix(trimmed, ";") {
			diags = append(diags, Diagnostic{
				Line:     i,
				Column:   len(raw),
				EndCol:   len(raw),
				Severity: SeverityWarning,
				Code:     "nginx-missing-semicolon",
				Message:  "Nginx directive may be missing trailing ';'",
				Source:   "nginx-static",
				Fix: &Fix{
					Title:    "Append missing ';'",
					Line:     i,
					StartCol: len(raw),
					EndCol:   len(raw),
					NewText:  ";",
				},
			})
		}
	}
	return diags
}

func analyzeWireGuard(lines []string) []Diagnostic {
	var diags []Diagnostic
	section := ""
	ifaceKeys := map[string]bool{
		"privatekey": true, "address": true, "listenport": true, "dns": true,
		"mtu": true, "table": true, "preup": true, "postup": true,
		"predown": true, "postdown": true, "saveconfig": true, "fwmark": true,
	}
	peerKeys := map[string]bool{
		"publickey": true, "presharedkey": true, "allowedips": true,
		"endpoint": true, "persistentkeepalive": true,
	}

	for i, raw := range lines {
		l := raw
		if idx := strings.IndexAny(l, "#;"); idx >= 0 {
			l = l[:idx]
		}
		trimmed := strings.TrimSpace(l)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			section = strings.ToLower(trimmed)
			continue
		}
		eq := strings.Index(trimmed, "=")
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:eq])
		lk := strings.ToLower(key)
		if section == "[interface]" && !ifaceKeys[lk] {
			diags = append(diags, Diagnostic{
				Line:     i,
				Column:   strings.Index(raw, key),
				EndCol:   strings.Index(raw, key) + len(key),
				Severity: SeverityWarning,
				Code:     "wg-unknown-key",
				Message:  fmt.Sprintf("Unrecognized [Interface] key %q", key),
				Source:   "wireguard-static",
			})
		} else if section == "[peer]" && !peerKeys[lk] {
			diags = append(diags, Diagnostic{
				Line:     i,
				Column:   strings.Index(raw, key),
				EndCol:   strings.Index(raw, key) + len(key),
				Severity: SeverityWarning,
				Code:     "wg-unknown-key",
				Message:  fmt.Sprintf("Unrecognized [Peer] key %q", key),
				Source:   "wireguard-static",
			})
		}
	}
	return diags
}

func checkBraceBalance(lines []string, source string) []Diagnostic {
	type bracePos struct{ line, col int }
	var stack []bracePos
	var diags []Diagnostic

	for i, l := range lines {
		if idx := strings.Index(l, "#"); idx >= 0 {
			l = l[:idx]
		}
		for col, r := range l {
			if r == '{' {
				stack = append(stack, bracePos{i, col})
			} else if r == '}' {
				if len(stack) == 0 {
					diags = append(diags, Diagnostic{
						Line:     i,
						Column:   col,
						EndCol:   col + 1,
						Severity: SeverityError,
						Code:     "unmatched-close-brace",
						Message:  "Unexpected closing '}' without matching '{'",
						Source:   source,
					})
				} else {
					stack = stack[:len(stack)-1]
				}
			}
		}
	}
	for _, unclosed := range stack {
		diags = append(diags, Diagnostic{
			Line:     unclosed.line,
			Column:   unclosed.col,
			EndCol:   unclosed.col + 1,
			Severity: SeverityError,
			Code:     "unclosed-brace",
			Message:  "Unclosed '{' block",
			Source:   source,
		})
	}
	return diags
}

func findWordIndex(line, word string) int {
	lower := strings.ToLower(line)
	idx := strings.Index(lower, word)
	if idx < 0 {
		return -1
	}
	if idx > 0 && isIdentChar(lower[idx-1]) {
		return -1
	}
	end := idx + len(word)
	if end < len(lower) && isIdentChar(lower[end]) {
		return -1
	}
	return idx
}

func isIdentChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_' || b == '-'
}

var sieveRequireRe = regexp.MustCompile(`"([a-zA-Z0-9_-]+)"`)
var roundcubeDesKeyRe = regexp.MustCompile(`\$config\[['"]des_key['"]\]\s*=\s*['"]([^'"]*)['"]`)

func analyzeSieve(lines []string) []Diagnostic {
	diags := checkBraceBalance(lines, "sieve")
	declared := make(map[string]bool)
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "/*") {
			continue
		}
		if strings.HasPrefix(trimmed, "require ") {
			for _, m := range sieveRequireRe.FindAllStringSubmatch(trimmed, -1) {
				declared[m[1]] = true
			}
			continue
		}
		for _, ext := range []string{"fileinto", "reject"} {
			if idx := findWordIndex(trimmed, ext); idx >= 0 && !declared[ext] {
				diags = append(diags, Diagnostic{
					Line:     i,
					Column:   strings.Index(line, ext),
					EndCol:   strings.Index(line, ext) + len(ext),
					Severity: SeverityError,
					Code:     "sieve-missing-require",
					Message:  fmt.Sprintf("Sieve extension %q used without prior require [\"%s\"];", ext, ext),
					Source:   "sieve",
				})
			}
		}
	}
	return diags
}

func analyzeLDIF(lines []string) []Diagnostic {
	var diags []Diagnostic
	inRecord := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			inRecord = false
			continue
		}
		if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(line, " ") || trimmed == "-" {
			continue
		}
		if !inRecord {
			inRecord = true
			if !strings.HasPrefix(strings.ToLower(trimmed), "dn:") && !strings.HasPrefix(strings.ToLower(trimmed), "version:") {
				diags = append(diags, Diagnostic{
					Line:     i,
					Column:   0,
					EndCol:   len(trimmed),
					Severity: SeverityError,
					Code:     "ldif-missing-dn",
					Message:  "LDIF record must begin with a 'dn:' attribute",
					Source:   "ldif",
				})
			}
		}
	}
	return diags
}

func analyzeRoundcube(lines []string) []Diagnostic {
	var diags []Diagnostic
	for i, line := range lines {
		if m := roundcubeDesKeyRe.FindStringSubmatch(line); len(m) == 2 {
			if len(m[1]) != 24 {
				col := strings.Index(line, m[1])
				if col < 0 {
					col = 0
				}
				diags = append(diags, Diagnostic{
					Line:     i,
					Column:   col,
					EndCol:   col + len(m[1]),
					Severity: SeverityWarning,
					Code:     "roundcube-des-key-length",
					Message:  fmt.Sprintf("Roundcube des_key should be exactly 24 characters (got %d)", len(m[1])),
					Source:   "roundcube",
				})
			}
		}
	}
	return diags
}
