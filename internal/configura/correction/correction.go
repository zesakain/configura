package correction

import (
	"net"
	"strings"
)

// Mode controls how Configura handles detected keyword/directive typos.
type Mode string

const (
	ModeOff       Mode = "off"
	ModeSuggest   Mode = "suggest"
	ModeSmartAuto Mode = "smart_auto"
)

// Correction describes a safe keyword/directive correction candidate.
type Correction struct {
	Original    string
	Replacement string
	Line        int
	StartCol    int
	EndCol      int
	Confidence  int // 0..100
	Reason      string
}

var profileKeywords = map[string][]string{
	"nftables": {
		"flush", "ruleset", "table", "inet", "chain", "set", "map", "flowtable",
		"type", "filter", "nat", "route", "hook", "input", "output", "forward",
		"prerouting", "postrouting", "priority", "policy", "accept", "drop",
		"reject", "return", "jump", "goto", "counter", "limit", "protocol",
		"saddr", "daddr", "dport", "sport", "established", "related", "invalid",
	},
	"nginx": {
		"server", "location", "http", "events", "upstream", "listen", "server_name",
		"root", "index", "proxy_pass", "proxy_set_header", "proxy_http_version",
		"proxy_protocol", "try_files", "ssl_certificate", "ssl_certificate_key",
		"access_log", "error_log", "gzip", "return", "include", "worker_processes",
	},
	"wireguard": {
		"PrivateKey", "PublicKey", "PresharedKey", "Address", "ListenPort",
		"AllowedIPs", "Endpoint", "PersistentKeepalive", "DNS", "MTU", "Table",
		"PostUp", "PostDown", "SaveConfig",
	},
	"postfix": {
		"myhostname", "mydomain", "myorigin", "mydestination", "mynetworks",
		"inet_interfaces", "relayhost", "smtpd_tls_cert_file", "smtpd_tls_key_file",
		"smtpd_recipient_restrictions", "virtual_mailbox_domains",
	},
	"dovecot": {
		"protocols", "mail_location", "auth_mechanisms", "ssl", "ssl_cert",
		"ssl_key", "passdb", "userdb",
	},
	"openvpn": {
		"remote", "proto", "port", "dev", "server", "ca", "cert", "key",
		"tls-crypt", "tls-auth", "data-ciphers", "cipher", "push",
		"persist-key", "persist-tun",
	},
	"bind9": {
		"options", "zone", "type", "file", "allow-query", "recursion",
		"forwarders", "listen-on", "directory", "primary", "secondary",
	},
	"ldif": {
		"objectClass", "changetype", "cn", "sn", "uid", "ou", "dc", "mail",
		"userPassword", "uidNumber", "gidNumber", "homeDirectory", "loginShell",
		"memberUid", "member", "description", "add", "replace", "delete",
	},
	"openldap": {
		"olcDatabase", "olcSuffix", "olcRootDN", "olcRootPW", "olcAccess",
		"olcDbDirectory", "olcDbIndex", "database", "suffix", "rootdn",
		"rootpw", "directory", "moduleload", "include",
	},
	"unbound": {
		"server", "forward-zone", "stub-zone", "remote-control", "interface",
		"port", "access-control", "do-ip4", "do-ip6", "prefetch",
		"qname-minimisation", "forward-addr",
	},
	"apache": {
		"VirtualHost", "Directory", "IfModule", "ServerName", "ServerAlias",
		"DocumentRoot", "LoadModule", "ProxyPass", "ProxyPassReverse",
		"Require", "SSLEngine", "SSLCertificateFile", "ErrorLog", "CustomLog",
	},
	"iptables": {
		"INPUT", "FORWARD", "OUTPUT", "PREROUTING", "POSTROUTING",
		"ACCEPT", "DROP", "REJECT", "MASQUERADE", "COMMIT",
	},
	"haproxy": {
		"global", "defaults", "frontend", "backend", "listen", "bind", "mode",
		"option", "timeout", "default_backend", "balance", "roundrobin",
		"leastconn", "http-request", "http-response", "server", "stats",
		"ssl-default-bind-ciphersuites", "ssl-default-bind-options",
	},
	"ifupdown": {
		"auto", "iface", "inet", "static", "dhcp", "loopback", "address",
		"gateway", "netmask", "dns-nameservers", "dns-search", "bridge_ports",
		"pre-up", "post-up",
	},
	"openssl": {
		"distinguished_name", "x509_extensions", "req_extensions",
		"subjectAltName", "extendedKeyUsage", "basicConstraints", "keyUsage",
		"subjectKeyIdentifier", "authorityKeyIdentifier", "default_bits", "default_md",
	},
}

// CheckToken inspects a single token and returns a safe correction candidate if it
// closely resembles a known keyword for profileID without touching IPs, paths, or values.
func CheckToken(profileID, token string, line, startCol, endCol int) (*Correction, bool) {
	if len(token) < 4 || isUnsafeToCorrect(token) {
		return nil, false
	}
	words, ok := profileKeywords[strings.ToLower(profileID)]
	if !ok {
		return nil, false
	}

	lowerTok := strings.ToLower(token)
	for _, w := range words {
		if strings.ToLower(w) == lowerTok {
			if w == token {
				return nil, false // exact match
			}
			// Exact case mismatch (e.g., WireGuard key casing)
			return &Correction{
				Original:    token,
				Replacement: w,
				Line:        line,
				StartCol:    startCol,
				EndCol:      endCol,
				Confidence:  95,
				Reason:      "casing mismatch for " + profileID + " directive",
			}, true
		}
	}

	bestWord := ""
	bestDist := 3
	ties := 0
	for _, w := range words {
		d := levenshtein(lowerTok, strings.ToLower(w))
		if d > 0 && d < bestDist {
			bestDist = d
			bestWord = w
			ties = 1
		} else if d == bestDist {
			ties++
		}
	}

	if bestWord == "" || bestDist > 2 {
		return nil, false
	}

	conf := 75
	if bestDist == 1 && ties == 1 {
		conf = 92
	} else if bestDist == 1 {
		conf = 82
	}

	return &Correction{
		Original:    token,
		Replacement: bestWord,
		Line:        line,
		StartCol:    startCol,
		EndCol:      endCol,
		Confidence:  conf,
		Reason:      "possible typo in " + profileID + " directive",
	}, true
}

// ShouldAutoApply reports whether SmartAuto mode should apply corr automatically.
func ShouldAutoApply(mode Mode, corr *Correction) bool {
	return mode == ModeSmartAuto && corr != nil && corr.Confidence >= 90
}

func isUnsafeToCorrect(tok string) bool {
	if strings.ContainsAny(tok, "/\\:@\"'$") {
		return true
	}
	if net.ParseIP(tok) != nil {
		return true
	}
	allDigits := true
	for _, r := range tok {
		if r < '0' || r > '9' {
			allDigits = false
			break
		}
	}
	return allDigits
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	d := make([][]int, la+1)
	for i := range d {
		d[i] = make([]int, lb+1)
		d[i][0] = i
	}
	for j := 0; j <= lb; j++ {
		d[0][j] = j
	}
	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			cost := 0
			if ra[i-1] != rb[j-1] {
				cost = 1
			}
			m := d[i-1][j] + 1
			if ins := d[i][j-1] + 1; ins < m {
				m = ins
			}
			if sub := d[i-1][j-1] + cost; sub < m {
				m = sub
			}
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				if trans := d[i-2][j-2] + 1; trans < m {
					m = trans
				}
			}
			d[i][j] = m
		}
	}
	return d[la][lb]
}
