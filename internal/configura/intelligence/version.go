package intelligence

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var nonDigitSepRe = regexp.MustCompile(`[^0-9]+`)

// parseVersionSegments extracts numeric version components from strings like "1.24+", "v2.6.1", "core 2.16".
func parseVersionSegments(v string) []int {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	parts := nonDigitSepRe.Split(v, -1)
	var nums []int
	for _, p := range parts {
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			continue
		}
		nums = append(nums, n)
	}
	return nums
}

// CompareVersions compares two version strings numerically by segment.
// Returns -1 if a < b, 0 if a == b, and 1 if a > b.
func CompareVersions(a, b string) int {
	sa := parseVersionSegments(a)
	sb := parseVersionSegments(b)
	n := len(sa)
	if len(sb) > n {
		n = len(sb)
	}
	for i := 0; i < n; i++ {
		var va, vb int
		if i < len(sa) {
			va = sa[i]
		}
		if i < len(sb) {
			vb = sb[i]
		}
		if va < vb {
			return -1
		}
		if va > vb {
			return 1
		}
	}
	return 0
}

// DirectiveAvailability evaluates whether d is available and/or deprecated for targetVersion.
func DirectiveAvailability(d DirectiveSpec, targetVersion string) (available bool, deprecated bool, reason string) {
	if targetVersion == "" {
		return true, d.DeprecatedIn != "", ""
	}
	if d.RemovedIn != "" && CompareVersions(targetVersion, d.RemovedIn) >= 0 {
		return false, true, fmt.Sprintf("%s was removed in %s (target %s)", d.Name, d.RemovedIn, targetVersion)
	}
	if d.IntroducedIn != "" && CompareVersions(targetVersion, d.IntroducedIn) < 0 {
		return false, false, fmt.Sprintf("%s requires version %s+ (target %s)", d.Name, d.IntroducedIn, targetVersion)
	}
	if d.DeprecatedIn != "" && CompareVersions(targetVersion, d.DeprecatedIn) >= 0 {
		return true, true, fmt.Sprintf("%s was deprecated in %s", d.Name, d.DeprecatedIn)
	}
	return true, false, ""
}

// KnowledgeDiagnostic represents a version or deprecation issue derived from SoftwareKnowledge.
type KnowledgeDiagnostic struct {
	Line     int
	Column   int
	EndCol   int
	Severity string // "error", "warning", "info"
	Code     string
	Message  string
}

// AnalyzeKnowledge checks buffer lines against a SoftwareKnowledge pack for removed,
// deprecated, or version-gated directives.
func AnalyzeKnowledge(sk *SoftwareKnowledge, lines []string, targetVersion string) []KnowledgeDiagnostic {
	if sk == nil || len(lines) == 0 {
		return nil
	}
	if targetVersion == "" {
		targetVersion = sk.Provenance.TargetVersion
	}
	var out []KnowledgeDiagnostic
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "[") {
			continue
		}
		token := extractDirectiveToken(trimmed)
		if token == "" {
			continue
		}
		d, ok := sk.byName[strings.ToLower(token)]
		if !ok {
			continue
		}
		col := strings.Index(line, token)
		if col < 0 {
			col = 0
		}
		avail, dep, reason := DirectiveAvailability(d, targetVersion)
		if !avail {
			out = append(out, KnowledgeDiagnostic{
				Line:     i,
				Column:   col,
				EndCol:   col + len(token),
				Severity: "error",
				Code:     sk.ID + "-version-unsupported",
				Message:  reason,
			})
			continue
		}
		if dep {
			msg := reason
			if msg == "" {
				msg = fmt.Sprintf("%s is deprecated", d.Name)
			}
			if d.CommonMistake != "" {
				msg += " — " + d.CommonMistake
			}
			out = append(out, KnowledgeDiagnostic{
				Line:     i,
				Column:   col,
				EndCol:   col + len(token),
				Severity: "warning",
				Code:     sk.ID + "-deprecated",
				Message:  msg,
			})
		}
	}
	return out
}

func extractDirectiveToken(trimmed string) string {
	for i, r := range trimmed {
		if r == ' ' || r == '\t' || r == '=' || r == ':' || r == '{' || r == ';' {
			return trimmed[:i]
		}
	}
	return trimmed
}
