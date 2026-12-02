package docs

import (
	"path/filepath"
	"strings"

	"github.com/micro-editor/micro/v2/internal/configura/profile"
)

// DetectResult describes the detected language/profile for a documentation code block.
type DetectResult struct {
	ProfileID  string
	SyntaxName string
	Source     string // "explicit", "filename", "heuristic", "package", "plain"
	Confidence int    // 0..100
}

var explicitLangMap = map[string]struct {
	profileID  string
	syntaxName string
}{
	"nginx":      {"nginx", "nginx"},
	"apache":     {"apache", "apacheconf"},
	"apacheconf": {"apache", "apacheconf"},
	"nft":        {"nftables", "nftables"},
	"nftables":   {"nftables", "nftables"},
	"iptables":   {"iptables", "sh"},
	"openvpn":    {"openvpn", "ini"},
	"ovpn":       {"openvpn", "ini"},
	"wireguard":  {"wireguard", "ini"},
	"wg":         {"wireguard", "ini"},
	"bind9":      {"bind9", "default"},
	"named":      {"bind9", "default"},
	"unbound":    {"unbound", "yaml"},
	"postfix":    {"postfix", "ini"},
	"dovecot":    {"dovecot", "ini"},
	"openldap":   {"openldap", "ini"},
	"ldap":       {"openldap", "ini"},
	"ldif":       {"ldif", "ini"},
	"yaml":       {"yaml", "yaml"},
	"yml":        {"yaml", "yaml"},
	"json":       {"json", "json"},
	"json5":      {"json", "json"},
	"toml":       {"toml", "toml"},
	"ini":        {"ini", "ini"},
	"cfg":        {"ini", "ini"},
	"sh":         {"", "sh"},
	"bash":       {"", "sh"},
	"shell":      {"", "sh"},
	"zsh":        {"", "zsh"},
	"python":     {"", "python3"},
	"py":         {"", "python3"},
	"python3":    {"", "python3"},
	"go":         {"", "go"},
	"golang":     {"", "go"},
	"systemd":    {"", "systemd"},
	"service":    {"", "systemd"},
	"xml":        {"", "xml"},
	"sql":        {"", "sql"},
	"dockerfile": {"", "dockerfile"},
	"terraform":  {"", "terraform"},
	"hcl":        {"", "terraform"},
	"markdown":   {"", "markdown"},
	"md":         {"", "markdown"},
}

var extSyntaxMap = map[string]string{
	".sh":      "sh",
	".bash":    "sh",
	".py":      "python3",
	".go":      "go",
	".service": "systemd",
	".socket":  "systemd",
	".timer":   "systemd",
	".target":  "systemd",
	".mount":   "systemd",
	".xml":     "xml",
	".sql":     "sql",
	".md":      "markdown",
}

// DetectLanguage resolves the best syntax definition and Configura profile for a code block.
// Priority: explicit fence annotation > filename/extension > Configura profile heuristics > plain fallback.
func DetectLanguage(langHint string, codeLines []string, entry DocEntry) DetectResult {
	// 1. Explicit annotation (e.g. ```nginx, ```nft, ```yaml)
	if hint := strings.ToLower(strings.TrimSpace(langHint)); hint != "" {
		if m, ok := explicitLangMap[hint]; ok {
			return DetectResult{
				ProfileID:  m.profileID,
				SyntaxName: m.syntaxName,
				Source:     "explicit",
				Confidence: 100,
			}
		}
		// Unknown explicit hint falls back gracefully to plain text
		return DetectResult{
			SyntaxName: "default",
			Source:     "plain",
			Confidence: 0,
		}
	}

	// 2. Filename / extension check
	cleanName := strings.TrimSuffix(entry.Title, ".gz")
	ext := strings.ToLower(filepath.Ext(cleanName))
	if syn, ok := extSyntaxMap[ext]; ok {
		return DetectResult{
			SyntaxName: syn,
			Source:     "filename",
			Confidence: 90,
		}
	}

	// 3. Reuse Configura's Profile Registry detection
	if p, score := profile.DefaultRegistry.Detect(cleanName, codeLines); p != nil && score >= 8 {
		syn := p.SyntaxFile
		if syn == "" {
			syn = "default"
		}
		return DetectResult{
			ProfileID:  p.ID,
			SyntaxName: syn,
			Source:     "heuristic",
			Confidence: score,
		}
	}

	// 4. Plain fallback (never guess with high confidence on ambiguous input)
	return DetectResult{
		SyntaxName: "default",
		Source:     "plain",
		Confidence: 0,
	}
}
