package intelligence

import (
	"regexp"
	"strings"
)

// Relationship represents a referenced file, include, certificate, or unit dependency.
type Relationship struct {
	Kind      string // "include", "zone", "certificate", "private_key", "unit"
	Target    string
	Line      int
	Sensitive bool
}

var (
	includeLineRe = regexp.MustCompile(`(?i)^\s*(?:!include(?:_try)?|include)\s+["']?([^"';\s]+)["']?`)
	bindFileRe    = regexp.MustCompile(`(?i)^\s*file\s+"([^"]+)"`)
	tlsCertRe     = regexp.MustCompile(`(?i)^\s*(?:ssl_certificate|smtpd_tls_cert_file|SSLCertificateFile|cert|ca)\s*[=\s]\s*<?([^\s;]+)`)
	tlsKeyRe      = regexp.MustCompile(`(?i)^\s*(?:ssl_certificate_key|smtpd_tls_key_file|SSLCertificateKeyFile|ssl_key|key)\s*[=\s]\s*<?([^\s;]+)`)
	systemdDepRe  = regexp.MustCompile(`^\s*(?:After|Wants|Requires|BindsTo)=(.+)$`)
)

// ExtractRelationships discovers referenced files and unit dependencies in configuration lines.
// Private key paths are marked Sensitive=true so callers never leak secret contents.
func ExtractRelationships(profileID string, lines []string) []Relationship {
	var out []Relationship
	seen := make(map[string]bool)

	add := func(kind, target string, line int, sensitive bool) {
		target = strings.TrimSpace(target)
		if target == "" || seen[kind+":"+target] {
			return
		}
		seen[kind+":"+target] = true
		out = append(out, Relationship{
			Kind:      kind,
			Target:    target,
			Line:      line,
			Sensitive: sensitive,
		})
	}

	for i, raw := range lines {
		if m := includeLineRe.FindStringSubmatch(raw); len(m) == 2 {
			add("include", m[1], i, false)
		}
		if profileID == "bind9" {
			if m := bindFileRe.FindStringSubmatch(raw); len(m) == 2 {
				add("zone", m[1], i, false)
			}
		}
		if m := tlsKeyRe.FindStringSubmatch(raw); len(m) == 2 {
			add("private_key", m[1], i, true)
		} else if m := tlsCertRe.FindStringSubmatch(raw); len(m) == 2 {
			add("certificate", m[1], i, false)
		}
		if profileID == "systemd" {
			if m := systemdDepRe.FindStringSubmatch(raw); len(m) == 2 {
				for _, unit := range strings.Fields(m[1]) {
					add("unit", unit, i, false)
				}
			}
		}
	}
	return out
}
