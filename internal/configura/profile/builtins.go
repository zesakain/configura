package profile

import "regexp"

func mustRe(pattern string) *regexp.Regexp {
	return regexp.MustCompile(pattern)
}

func registerBuiltinProfiles(r *Registry) {
	builtins := []*Profile{
		// NETWORKING
		{
			ID:           "nftables",
			Aliases:      []string{"nft"},
			Name:         "nftables",
			Category:     CategoryNetworking,
			Description:  "Linux nftables firewall ruleset configuration",
			SyntaxFile:   "nftables",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion, CapDiagnostics, CapDocumentation, CapQuickFix},
			FilePatterns: []string{"*.nft", "nftables.conf"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^\s*flush\s+ruleset\b`), Weight: 20},
				{Pattern: mustRe(`(?m)^\s*table\s+(inet|ip|ip6|arp|bridge|netdev)\s+\S+\s*\{`), Weight: 20},
				{Pattern: mustRe(`(?m)^\s*chain\s+\S+\s*\{`), Weight: 12},
				{Pattern: mustRe(`(?m)\btype\s+(filter|nat|route)\s+hook\s+(input|output|forward|prerouting|postrouting|ingress)\b`), Weight: 20},
				{Pattern: mustRe(`(?m)\b(ct\s+state|counter\s+packets|iifname|oifname)\b`), Weight: 8},
			},
		},
		{
			ID:           "iptables",
			Aliases:      []string{"ip6tables"},
			Name:         "iptables",
			Category:     CategoryNetworking,
			Description:  "Linux iptables/ip6tables save & restore rules",
			SyntaxFile:   "sh",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion, CapDocumentation, CapQuickFix},
			FilePatterns: []string{"iptables*", "ip6tables*", "rules.v4", "rules.v6"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^\*(filter|nat|mangle|raw|security)\s*$`), Weight: 18},
				{Pattern: mustRe(`(?m)^:(INPUT|FORWARD|OUTPUT|PREROUTING|POSTROUTING)\s+(ACCEPT|DROP|-)`), Weight: 18},
				{Pattern: mustRe(`(?m)^-[AI]\s+\S+.*-j\s+(ACCEPT|DROP|REJECT|MASQUERADE|SNAT|DNAT|LOG|RETURN)\b`), Weight: 16},
				{Pattern: mustRe(`(?m)^COMMIT\s*$`), Weight: 8},
			},
		},
		{
			ID:           "openvpn",
			Aliases:      []string{"ovpn"},
			Name:         "OpenVPN",
			Category:     CategoryNetworking,
			Description:  "OpenVPN client and server configuration",
			SyntaxFile:   "ini",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion, CapDocumentation, CapQuickFix},
			FilePatterns: []string{"*.ovpn", "openvpn*.conf"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^\s*dev\s+(tun|tap)\d*\b`), Weight: 15},
				{Pattern: mustRe(`(?m)^\s*proto\s+(udp|tcp|udp4|tcp4|udp6|tcp6)\b`), Weight: 12},
				{Pattern: mustRe(`(?m)^\s*(tls-auth|tls-crypt|remote-cert-tls|cipher|data-ciphers)\b`), Weight: 15},
				{Pattern: mustRe(`(?m)^\s*(remote\s+\S+\s+\d+|server\s+\d+\.\d+\.\d+\.\d+\s+\d+\.\d+\.\d+\.\d+)\b`), Weight: 12},
				{Pattern: mustRe(`(?m)^\s*push\s+"`), Weight: 10},
			},
		},
		{
			ID:           "wireguard",
			Aliases:      []string{"wg"},
			Name:         "WireGuard",
			Category:     CategoryNetworking,
			Description:  "WireGuard VPN tunnel interface configuration",
			SyntaxFile:   "ini",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion, CapDiagnostics, CapDocumentation, CapQuickFix},
			FilePatterns: []string{"wg*.conf"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^\s*\[Interface\]\s*$`), Weight: 14},
				{Pattern: mustRe(`(?m)^\s*\[Peer\]\s*$`), Weight: 14},
				{Pattern: mustRe(`(?m)^\s*(PrivateKey|PublicKey|PresharedKey|AllowedIPs|PersistentKeepalive)\s*=`), Weight: 16},
				{Pattern: mustRe(`(?m)^\s*ListenPort\s*=\s*\d+`), Weight: 10},
			},
		},

		// DNS
		{
			ID:           "bind9",
			Aliases:      []string{"bind", "named"},
			Name:         "BIND9",
			Category:     CategoryDNS,
			Description:  "ISC BIND9 named.conf and zone configuration",
			SyntaxFile:   "default",
			Capabilities: []Capability{CapDetection, CapCompletion, CapDocumentation, CapQuickFix},
			FilePatterns: []string{"named.conf*", "*.zone"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^\s*options\s*\{`), Weight: 12},
				{Pattern: mustRe(`(?m)^\s*zone\s+"[^"]+"\s+(IN\s+)?\{`), Weight: 20},
				{Pattern: mustRe(`(?m)^\s*(allow-query|allow-transfer|allow-recursion|listen-on|forwarders)\s*[{\s]`), Weight: 16},
				{Pattern: mustRe(`(?m)^\s*type\s+(master|slave|primary|secondary|hint|forward|stub)\s*;`), Weight: 15},
				{Pattern: mustRe(`(?m)\$TTL\s+\d+`), Weight: 15},
			},
		},
		{
			ID:           "unbound",
			Name:         "Unbound",
			Category:     CategoryDNS,
			Description:  "NLnet Labs Unbound DNS resolver configuration",
			SyntaxFile:   "yaml",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion, CapDocumentation, CapQuickFix},
			FilePatterns: []string{"unbound.conf*"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^\s*(server|forward-zone|stub-zone|remote-control):\s*$`), Weight: 16},
				{Pattern: mustRe(`(?m)^\s*(access-control|do-ip4|do-ip6|do-udp|do-tcp|prefetch|qname-minimisation):`), Weight: 16},
				{Pattern: mustRe(`(?m)^\s*forward-addr:\s*`), Weight: 12},
			},
		},

		// MAIL
		{
			ID:           "postfix",
			Name:         "Postfix",
			Category:     CategoryMail,
			Description:  "Postfix MTA main.cf and master.cf configuration",
			SyntaxFile:   "ini",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion, CapDocumentation, CapQuickFix},
			FilePatterns: []string{"main.cf", "master.cf"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^\s*(myhostname|mydomain|myorigin|mydestination|mynetworks|inet_interfaces)\s*=`), Weight: 18},
				{Pattern: mustRe(`(?m)^\s*(smtpd_recipient_restrictions|smtpd_tls_cert_file|relayhost|virtual_mailbox_domains)\s*=`), Weight: 18},
				{Pattern: mustRe(`(?m)^\s*(smtp|smtps|submission|pickup|cleanup|qmgr)\s+(inet|unix)\s+`), Weight: 16},
			},
		},
		{
			ID:           "dovecot",
			Name:         "Dovecot",
			Category:     CategoryMail,
			Description:  "Dovecot IMAP/POP3 server configuration",
			SyntaxFile:   "ini",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion, CapDocumentation, CapQuickFix},
			FilePatterns: []string{"dovecot.conf", "10-*.conf", "20-*.conf", "90-*.conf"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^\s*(mail_location|protocols|auth_mechanisms|ssl_cert|ssl_key)\s*=`), Weight: 16},
				{Pattern: mustRe(`(?m)^\s*(passdb|userdb|namespace\s+inbox|service\s+imap-login|service\s+auth)\s*\{`), Weight: 18},
				{Pattern: mustRe(`(?m)^\s*!include(_try)?\s+`), Weight: 12},
			},
		},

		// DIRECTORY
		{
			ID:           "openldap",
			Aliases:      []string{"slapd", "ldap"},
			Name:         "OpenLDAP",
			Category:     CategoryDirectory,
			Description:  "OpenLDAP slapd.conf and ldap.conf configuration",
			SyntaxFile:   "ini",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion, CapDocumentation, CapQuickFix},
			FilePatterns: []string{"slapd.conf", "ldap.conf"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^\s*(olcDatabase|olcSuffix|olcRootDN|olcRootPW|olcAccess):`), Weight: 20},
				{Pattern: mustRe(`(?m)^\s*(database\s+(mdb|bdb|hdb|config)|suffix\s+"|rootdn\s+"|moduleload\s+)`), Weight: 16},
				{Pattern: mustRe(`(?m)^\s*(BASE|URI|TLS_CACERT)\s+`), Weight: 12},
			},
		},
		{
			ID:           "ldif",
			Name:         "LDAP LDIF",
			Category:     CategoryDirectory,
			Description:  "LDAP Data Interchange Format (LDIF) directory entries",
			SyntaxFile:   "ini",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion, CapDocumentation, CapQuickFix},
			FilePatterns: []string{"*.ldif"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^dn:\s*`), Weight: 8},
				{Pattern: mustRe(`(?m)^dn:\s*.+=.+`), Weight: 16},
				{Pattern: mustRe(`(?m)^objectClass:\s*\S+`), Weight: 16},
				{Pattern: mustRe(`(?m)^changetype:\s*(add|modify|delete|modrdn)\b`), Weight: 16},
			},
		},

		// WEB
		{
			ID:           "nginx",
			Name:         "Nginx",
			Category:     CategoryWeb,
			Description:  "Nginx HTTP/reverse-proxy server configuration",
			SyntaxFile:   "nginx",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion, CapDiagnostics, CapDocumentation, CapQuickFix},
			FilePatterns: []string{"nginx.conf", "*.nginx"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^\s*(server|http|events|upstream)\s*\{`), Weight: 14},
				{Pattern: mustRe(`(?m)^\s*location\s+\S+.*\{`), Weight: 18},
				{Pattern: mustRe(`(?m)^\s*(proxy_pass|fastcgi_pass|server_name|listen|root|ssl_certificate)\s+.*;`), Weight: 14},
			},
		},
		{
			ID:           "apache",
			Aliases:      []string{"httpd", "apache2"},
			Name:         "Apache",
			Category:     CategoryWeb,
			Description:  "Apache HTTP Server (httpd/apache2) configuration",
			SyntaxFile:   "apacheconf",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion, CapDocumentation, CapQuickFix},
			FilePatterns: []string{"httpd.conf", "apache2.conf", "*.vhost"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?im)^\s*<(VirtualHost|Directory|Location|IfModule)\b`), Weight: 20},
				{Pattern: mustRe(`(?m)^\s*(ServerName|DocumentRoot|LoadModule|ProxyPass|ErrorLog|CustomLog)\s+`), Weight: 14},
			},
		},

		// GENERAL
		{
			ID:           "yaml",
			Aliases:      []string{"yml"},
			Name:         "YAML",
			Category:     CategoryGeneral,
			Description:  "YAML structured configuration (Ansible, Netplan, Docker Compose, etc.)",
			SyntaxFile:   "yaml",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion, CapDiagnostics, CapDocumentation},
			FilePatterns: []string{"*.yaml", "*.yml"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^---\s*$`), Weight: 10},
				{Pattern: mustRe(`(?m)^[a-zA-Z0-9_-]+:\s*(\S.*)?$`), Weight: 6},
				{Pattern: mustRe(`(?m)^\s{2,}-\s+\S+`), Weight: 6},
			},
		},
		{
			ID:           "json",
			Aliases:      []string{"json5"},
			Name:         "JSON",
			Category:     CategoryGeneral,
			Description:  "JSON / JSON5 structured configuration",
			SyntaxFile:   "json",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion, CapDiagnostics},
			FilePatterns: []string{"*.json", "*.json5"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`^\s*[\{\[]`), Weight: 6},
				{Pattern: mustRe(`(?m)^\s*"[^"]+"\s*:\s*`), Weight: 12},
			},
		},
		{
			ID:           "toml",
			Name:         "TOML",
			Category:     CategoryGeneral,
			Description:  "TOML configuration format",
			SyntaxFile:   "toml",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion},
			FilePatterns: []string{"*.toml"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^\s*\[[a-zA-Z0-9_.-]+\]\s*$`), Weight: 7},
				{Pattern: mustRe(`(?m)^\s*[a-zA-Z0-9_-]+\s*=\s*(".*"|true|false|\[.*\]|\d+)\s*$`), Weight: 9},
			},
		},
		{
			ID:           "ini",
			Aliases:      []string{"cfg"},
			Name:         "INI",
			Category:     CategoryGeneral,
			Description:  "Generic INI key-value configuration",
			SyntaxFile:   "ini",
			Capabilities: []Capability{CapDetection, CapSyntax, CapCompletion},
			FilePatterns: []string{"*.ini", "*.cfg"},
			Heuristics: []Heuristic{
				{Pattern: mustRe(`(?m)^\s*\[[a-zA-Z0-9_ .-]+\]\s*$`), Weight: 6},
				{Pattern: mustRe(`(?m)^\s*[a-zA-Z0-9_.-]+\s*=\s*[^"{}\[\]]+\s*$`), Weight: 5},
			},
		},
	}

	for _, p := range builtins {
		_ = r.Register(p)
	}
}
