package completion

import (
	"strings"

	"github.com/micro-editor/micro/v2/internal/configura/intelligence"
)

// KnowledgeProvider bridges declarative YAML SoftwareKnowledge packs into completion.Engine.
type KnowledgeProvider struct {
	id string
}

// NewKnowledgeProvider creates a completion provider backed by intelligence.DefaultCatalog.
func NewKnowledgeProvider(id string) *KnowledgeProvider {
	return &KnowledgeProvider{id: id}
}

// ID returns the provider identifier.
func (p *KnowledgeProvider) ID() string { return p.id }

// Complete returns context-, parameter-, and version-filtered directives, values, and snippets.
func (p *KnowledgeProvider) Complete(ctx Context) Result {
	sk, ok := intelligence.DefaultCatalog.Get(p.id)
	if !ok {
		return Result{ProviderID: p.id}
	}
	sc := AnalyzeContext(ctx)
	if sc.InComment {
		return Result{ProviderID: p.id}
	}

	activeCtx := sc.CurrentSection
	if activeCtx == "" {
		activeCtx = detectKnowledgeContext(ctx.Lines, ctx.LineNumber)
	}
	targetVer := sc.TargetVersion

	// Parameter / value position: suggest accepted values & defaults for CurrentParam.
	if (sc.ExpectedRole == RoleValue || (sc.ExpectedRole == RoleParameter && len(sc.PrevTokens) == 1)) && sc.CurrentParam != "" {
		if d, found := lookupDirectiveInContext(sk, activeCtx, sc.CurrentParam); found {
			if valItems := itemsForDirectiveValues(d, sc.AssignmentOp); len(valItems) > 0 {
				return Result{Items: valItems, ProviderID: p.id}
			}
		}
	}

	directives := sk.DirectivesForContext(activeCtx)
	if len(directives) == 0 {
		directives = sk.Directives
	}

	items := make([]Item, 0, len(directives)+len(sk.Snippets))
	for _, d := range directives {
		avail, dep, reason := intelligence.DirectiveAvailability(d, targetVer)
		if !avail {
			continue
		}
		doc := d.Description
		if d.DefaultValue != "" {
			doc += " (default: " + d.DefaultValue + ")"
		}
		if dep {
			if reason != "" {
				doc += " [DEPRECATED: " + reason + "]"
			} else if d.DeprecatedIn != "" {
				doc += " [DEPRECATED in " + d.DeprecatedIn + "]"
			}
		}
		prio := 85
		if dep {
			prio = 40
		}
		insert := d.Name + " "
		if strings.HasSuffix(d.Name, ":") {
			insert = d.Name + " "
		}
		items = append(items, Item{
			Label:         d.Name,
			InsertText:    insert,
			Detail:        d.ArgType,
			Documentation: doc,
			Kind:          KindDirective,
			Priority:      prio,
		})
	}
	for _, s := range sk.Snippets {
		if s.MinVersion != "" && targetVer != "" && intelligence.CompareVersions(targetVer, s.MinVersion) < 0 {
			continue
		}
		items = append(items, Item{
			Label:         s.Trigger,
			InsertText:    s.Body,
			Detail:        "snippet: " + s.Label,
			Documentation: s.Description,
			Kind:          KindSnippet,
			Priority:      80,
			IsSnippet:     true,
		})
	}
	return Result{Items: items, ProviderID: p.id}
}

func lookupDirectiveInContext(sk *intelligence.SoftwareKnowledge, activeCtx, param string) (intelligence.DirectiveSpec, bool) {
	pLower := strings.ToLower(strings.TrimSpace(param))
	if pLower == "" {
		return intelligence.DirectiveSpec{}, false
	}
	for _, d := range sk.DirectivesForContext(activeCtx) {
		if strings.ToLower(strings.TrimSuffix(d.Name, ":")) == strings.TrimSuffix(pLower, ":") {
			return d, true
		}
	}
	for _, d := range sk.Directives {
		if strings.ToLower(strings.TrimSuffix(d.Name, ":")) == strings.TrimSuffix(pLower, ":") {
			return d, true
		}
	}
	return intelligence.DirectiveSpec{}, false
}

func itemsForDirectiveValues(d intelligence.DirectiveSpec, op string) []Item {
	var out []Item
	seen := make(map[string]bool)
	for i, v := range d.AcceptedValues {
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, Item{
			Label:         v,
			InsertText:    v,
			Detail:        d.Name + " value (" + d.ArgType + ")",
			Documentation: d.Description,
			Kind:          KindValue,
			Priority:      95 - i,
		})
	}
	if d.DefaultValue != "" && !seen[d.DefaultValue] && !strings.ContainsAny(d.DefaultValue, " \t") {
		out = append(out, Item{
			Label:         d.DefaultValue,
			InsertText:    d.DefaultValue,
			Detail:        "default for " + d.Name,
			Documentation: d.Description,
			Kind:          KindValue,
			Priority:      75,
		})
	}
	_ = op
	return out
}

// detectKnowledgeContext infers the active INI section, colon-section, or brace block above lineIdx.
func detectKnowledgeContext(lines []string, lineIdx int) string {
	if lineIdx < 0 || len(lines) == 0 {
		return ""
	}
	if lineIdx >= len(lines) {
		lineIdx = len(lines) - 1
	}
	braceDepth := 0
	for i := lineIdx; i >= 0; i-- {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "//") {
			continue
		}
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") && len(trimmed) > 2 {
			return strings.TrimSpace(trimmed[1 : len(trimmed)-1])
		}
		if strings.HasSuffix(trimmed, ":") && !strings.ContainsAny(trimmed[:len(trimmed)-1], " \t") {
			return strings.TrimSuffix(trimmed, ":")
		}
		if i < lineIdx {
			braceDepth += strings.Count(trimmed, "}")
			braceDepth -= strings.Count(trimmed, "{")
			if braceDepth < 0 && strings.Contains(trimmed, "{") {
				head := strings.TrimSpace(strings.SplitN(trimmed, "{", 2)[0])
				fields := strings.Fields(head)
				if len(fields) > 0 {
					return fields[0]
				}
			}
		}
	}
	return ""
}

type haproxySection int

const (
	haTop haproxySection = iota
	haGlobal
	haDefaults
	haFrontend
	haBackend
	haListen
)

// HAProxyProvider provides section-aware completion for haproxy.cfg.
type HAProxyProvider struct{}

// NewHAProxyProvider creates a new HAProxyProvider.
func NewHAProxyProvider() *HAProxyProvider { return &HAProxyProvider{} }

// ID returns the provider identifier.
func (p *HAProxyProvider) ID() string { return "haproxy" }

// Complete suggests HAProxy directives valid in the active section.
func (p *HAProxyProvider) Complete(ctx Context) Result {
	sec := detectHAProxySection(ctx.Lines, ctx.LineNumber)
	before := strings.TrimSpace(strings.TrimSuffix(ctx.BeforeCursor, ctx.Prefix))
	fields := strings.Fields(strings.ToLower(before))
	if len(fields) > 0 {
		switch fields[len(fields)-1] {
		case "mode":
			return Result{ProviderID: p.ID(), Items: []Item{
				{Label: "http", Detail: "Layer 7 HTTP mode", Kind: KindValue, Priority: 95},
				{Label: "tcp", Detail: "Layer 4 TCP mode", Kind: KindValue, Priority: 90},
			}}
		case "balance":
			return Result{ProviderID: p.ID(), Items: []Item{
				{Label: "roundrobin", Detail: "Rotate through servers sequentially", Kind: KindValue, Priority: 95},
				{Label: "leastconn", Detail: "Lowest active connections first", Kind: KindValue, Priority: 90},
				{Label: "source", Detail: "Hash client IP for persistence", Kind: KindValue, Priority: 85},
			}}
		}
	}

	var items []Item
	switch sec {
	case haTop:
		items = haSectionHeaders
	case haGlobal:
		items = append(append([]Item{}, haGlobalItems...), haSectionHeaders...)
	case haDefaults:
		items = append(append([]Item{}, haDefaultsItems...), haSectionHeaders...)
	case haFrontend:
		items = append(append([]Item{}, haFrontendItems...), haSectionHeaders...)
	case haBackend:
		items = append(append([]Item{}, haBackendItems...), haSectionHeaders...)
	case haListen:
		items = append(append([]Item{}, haFrontendItems...), haBackendItems...)
	}
	return Result{Items: items, ProviderID: p.ID()}
}

func detectHAProxySection(lines []string, curLine int) haproxySection {
	sec := haTop
	limit := curLine
	if limit >= len(lines) {
		limit = len(lines) - 1
	}
	for i := 0; i <= limit; i++ {
		if i >= len(lines) {
			break
		}
		l := strings.ToLower(strings.TrimSpace(lines[i]))
		switch {
		case l == "global":
			sec = haGlobal
		case l == "defaults":
			sec = haDefaults
		case strings.HasPrefix(l, "frontend "):
			sec = haFrontend
		case strings.HasPrefix(l, "backend "):
			sec = haBackend
		case strings.HasPrefix(l, "listen "):
			sec = haListen
		}
	}
	return sec
}

var haSectionHeaders = []Item{
	{Label: "global", InsertText: "global\n\t", Detail: "Process-wide parameters", Documentation: "Defines process-wide HAProxy daemon settings.", Kind: KindBlock, Priority: 90},
	{Label: "defaults", InsertText: "defaults\n\t", Detail: "Default section parameters", Documentation: "Sets inherited defaults for frontend/backend/listen.", Kind: KindBlock, Priority: 88},
	{Label: "frontend", InsertText: "frontend ", Detail: "Incoming listener section", Documentation: "Defines listening sockets and request routing rules.", Kind: KindBlock, Priority: 92},
	{Label: "backend", InsertText: "backend ", Detail: "Backend server pool", Documentation: "Defines target servers and load balancing policy.", Kind: KindBlock, Priority: 92},
	{Label: "listen", InsertText: "listen ", Detail: "Combined frontend + backend", Documentation: "Defines a combined proxy/stats listener.", Kind: KindBlock, Priority: 84},
}

var haGlobalItems = []Item{
	{Label: "log", InsertText: "log /dev/log local0", Detail: "Syslog destination", Kind: KindDirective, Priority: 95},
	{Label: "chroot", InsertText: "chroot /var/lib/haproxy", Detail: "Chroot jail directory", Kind: KindDirective, Priority: 90},
	{Label: "stats socket", InsertText: "stats socket /run/haproxy/admin.sock mode 660 level admin", Detail: "Runtime admin UNIX socket", Kind: KindDirective, Priority: 88},
	{Label: "user", InsertText: "user haproxy", Detail: "Drop privileges to user", Kind: KindDirective, Priority: 86},
	{Label: "group", InsertText: "group haproxy", Detail: "Drop privileges to group", Kind: KindDirective, Priority: 85},
	{Label: "daemon", Detail: "Run in background", Kind: KindDirective, Priority: 84},
	{Label: "ssl-default-bind-ciphersuites", InsertText: "ssl-default-bind-ciphersuites ", Detail: "TLS 1.3 cipher suites", Kind: KindDirective, Priority: 82},
	{Label: "ssl-default-bind-options", InsertText: "ssl-default-bind-options ssl-min-ver TLSv1.2 no-tls-tickets", Detail: "Default TLS bind options", Kind: KindDirective, Priority: 81},
}

var haDefaultsItems = []Item{
	{Label: "log global", Detail: "Inherit global log settings", Kind: KindDirective, Priority: 94},
	{Label: "mode", InsertText: "mode http", Detail: "Protocol mode (http/tcp)", Kind: KindDirective, Priority: 95},
	{Label: "option httplog", Detail: "Enable detailed HTTP logs", Kind: KindDirective, Priority: 90},
	{Label: "option dontlognull", Detail: "Ignore empty probe connections", Kind: KindDirective, Priority: 88},
	{Label: "timeout connect", InsertText: "timeout connect 5000ms", Detail: "Backend connect timeout", Kind: KindDirective, Priority: 92},
	{Label: "timeout client", InsertText: "timeout client 50000ms", Detail: "Client inactivity timeout", Kind: KindDirective, Priority: 91},
	{Label: "timeout server", InsertText: "timeout server 50000ms", Detail: "Server inactivity timeout", Kind: KindDirective, Priority: 90},
	{Label: "retries", InsertText: "retries 3", Detail: "Connection retry count", Kind: KindDirective, Priority: 80},
}

var haFrontendItems = []Item{
	{Label: "bind", InsertText: "bind *:80", Detail: "Listening address:port [ssl crt ...]", Kind: KindDirective, Priority: 96},
	{Label: "http-request", InsertText: "http-request redirect scheme https code 301", Detail: "Request manipulation/redirect", Kind: KindDirective, Priority: 92},
	{Label: "http-response", InsertText: "http-response set-header ", Detail: "Response header rule", Kind: KindDirective, Priority: 88},
	{Label: "acl", InsertText: "acl ", Detail: "Access Control List rule", Kind: KindDirective, Priority: 86},
	{Label: "use_backend", InsertText: "use_backend ", Detail: "Conditional backend routing", Kind: KindDirective, Priority: 89},
	{Label: "default_backend", InsertText: "default_backend ", Detail: "Default backend pool", Kind: KindDirective, Priority: 95},
	{Label: "stats enable", Detail: "Enable stats UI", Kind: KindDirective, Priority: 80},
	{Label: "stats uri", InsertText: "stats uri /stats", Detail: "Stats HTTP path", Kind: KindDirective, Priority: 79},
	{Label: "stats refresh", InsertText: "stats refresh 10s", Detail: "Stats auto-refresh interval", Kind: KindDirective, Priority: 78},
}

var haBackendItems = []Item{
	{Label: "balance", InsertText: "balance roundrobin", Detail: "Load balancing algorithm", Kind: KindDirective, Priority: 96},
	{Label: "option httpchk", InsertText: "option httpchk GET /", Detail: "HTTP health check request", Kind: KindDirective, Priority: 92},
	{Label: "server", InsertText: "server web-01 127.0.0.1:8080 check", Detail: "Backend server definition", Kind: KindDirective, Priority: 98},
}

var ifupdownItems = []Item{
	{Label: "auto", InsertText: "auto ", Detail: "Bring interface up at boot", Kind: KindDirective, Priority: 96},
	{Label: "allow-hotplug", InsertText: "allow-hotplug ", Detail: "Bring interface up on hotplug", Kind: KindDirective, Priority: 85},
	{Label: "iface", InsertText: "iface ens18 inet static\n\taddress \n\tgateway ", Detail: "Interface stanza declaration", Kind: KindBlock, Priority: 98, IsSnippet: true},
	{Label: "inet static", InsertText: "inet static", Detail: "Static IPv4 address family", Kind: KindValue, Priority: 92},
	{Label: "inet loopback", InsertText: "inet loopback", Detail: "Loopback interface", Kind: KindValue, Priority: 88},
	{Label: "inet dhcp", InsertText: "inet dhcp", Detail: "DHCP IPv4 configuration", Kind: KindValue, Priority: 86},
	{Label: "address", InsertText: "address ", Detail: "IPv4/IPv6 CIDR address", Kind: KindProperty, Priority: 95},
	{Label: "netmask", InsertText: "netmask ", Detail: "Subnet mask (optional if CIDR used)", Kind: KindProperty, Priority: 78},
	{Label: "gateway", InsertText: "gateway ", Detail: "Default gateway IP", Kind: KindProperty, Priority: 94},
	{Label: "dns-nameservers", InsertText: "dns-nameservers ", Detail: "DNS servers (requires resolvconf)", Kind: KindProperty, Priority: 91},
	{Label: "dns-search", InsertText: "dns-search ", Detail: "DNS search domain", Kind: KindProperty, Priority: 80},
	{Label: "post-up", InsertText: "post-up ", Detail: "Command after interface up", Kind: KindProperty, Priority: 74},
}

var sysctlItems = []Item{
	{Label: "net.ipv4.ip_forward", InsertText: "net.ipv4.ip_forward = 1", Detail: "Enable IPv4 packet forwarding", Kind: KindDirective, Priority: 98},
	{Label: "net.ipv6.conf.all.forwarding", InsertText: "net.ipv6.conf.all.forwarding = 1", Detail: "Enable IPv6 forwarding", Kind: KindDirective, Priority: 88},
	{Label: "net.ipv4.conf.all.rp_filter", InsertText: "net.ipv4.conf.all.rp_filter = 1", Detail: "Reverse path filtering", Kind: KindDirective, Priority: 82},
	{Label: "vm.swappiness", InsertText: "vm.swappiness = 10", Detail: "Swap aggressiveness", Kind: KindDirective, Priority: 75},
	{Label: "fs.file-max", InsertText: "fs.file-max = 2097152", Detail: "Max open file descriptors", Kind: KindDirective, Priority: 72},
}

var opensslItems = []Item{
	{Label: "[req]", InsertText: "[req]\ndistinguished_name = dn\nprompt = no\n", Detail: "OpenSSL req section", Kind: KindBlock, Priority: 96},
	{Label: "[dn]", InsertText: "[dn]\nC = ID\nO = \nCN = ", Detail: "Distinguished Name section", Kind: KindBlock, Priority: 94},
	{Label: "[v3_ca]", InsertText: "[v3_ca]\nbasicConstraints = critical, CA:TRUE\nkeyUsage = critical, cRLSign, keyCertSign\n", Detail: "Root CA v3 extensions", Kind: KindBlock, Priority: 92},
	{Label: "[req_ext]", InsertText: "[req_ext]\nsubjectAltName = @alt_names\nextendedKeyUsage = serverAuth\n", Detail: "Server CSR extensions", Kind: KindBlock, Priority: 91},
	{Label: "[alt_names]", InsertText: "[alt_names]\nDNS.1 = ", Detail: "Subject Alternative Names", Kind: KindBlock, Priority: 90},
	{Label: "distinguished_name", InsertText: "distinguished_name = dn", Detail: "DN section reference", Kind: KindProperty, Priority: 88},
	{Label: "x509_extensions", InsertText: "x509_extensions = v3_ca", Detail: "X.509 extensions section", Kind: KindProperty, Priority: 86},
	{Label: "req_extensions", InsertText: "req_extensions = req_ext", Detail: "CSR extensions section", Kind: KindProperty, Priority: 85},
	{Label: "default_bits", InsertText: "default_bits = 2048", Detail: "Default RSA key size", Kind: KindProperty, Priority: 84},
	{Label: "default_md", InsertText: "default_md = sha256", Detail: "Default hash digest", Kind: KindProperty, Priority: 83},
	{Label: "prompt", InsertText: "prompt = no", Detail: "Disable interactive prompts", Kind: KindProperty, Priority: 82},
	{Label: "basicConstraints", InsertText: "basicConstraints = critical, CA:TRUE", Detail: "CA basic constraints", Kind: KindProperty, Priority: 87},
	{Label: "keyUsage", InsertText: "keyUsage = critical, cRLSign, keyCertSign", Detail: "Key usage flags", Kind: KindProperty, Priority: 85},
	{Label: "extendedKeyUsage", InsertText: "extendedKeyUsage = serverAuth", Detail: "Extended key usage", Kind: KindProperty, Priority: 84},
	{Label: "subjectAltName", InsertText: "subjectAltName = @alt_names", Detail: "SAN extension reference", Kind: KindProperty, Priority: 89},
}

var roundcubeItems = []Item{
	{Label: "$config['db_dsnw']", InsertText: "$config['db_dsnw'] = 'sqlite:////var/lib/roundcube/db/roundcube.db?mode=0640';", Detail: "Database DSN", Kind: KindDirective, Priority: 96},
	{Label: "$config['imap_host']", InsertText: "$config['imap_host'] = 'tls://int-mail.nusantara.id:143';", Detail: "IMAP server URI", Kind: KindDirective, Priority: 95},
	{Label: "$config['smtp_host']", InsertText: "$config['smtp_host'] = 'tls://int-mail.nusantara.id:587';", Detail: "SMTP submission URI", Kind: KindDirective, Priority: 94},
	{Label: "$config['smtp_user']", InsertText: "$config['smtp_user'] = '%u';", Detail: "SMTP auth user (%u = logged-in user)", Kind: KindDirective, Priority: 90},
	{Label: "$config['smtp_pass']", InsertText: "$config['smtp_pass'] = '%p';", Detail: "SMTP auth password (%p = user pass)", Kind: KindDirective, Priority: 89},
	{Label: "$config['des_key']", InsertText: "$config['des_key'] = '';", Detail: "24-char session encryption key", Kind: KindDirective, Priority: 92},
	{Label: "$config['mail_domain']", InsertText: "$config['mail_domain'] = '';", Detail: "Default mail domain", Kind: KindDirective, Priority: 88},
	{Label: "$config['product_name']", InsertText: "$config['product_name'] = 'Webmail';", Detail: "Webmail UI title", Kind: KindDirective, Priority: 82},
}
