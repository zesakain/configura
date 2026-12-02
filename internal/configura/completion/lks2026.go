package completion

import "strings"

var haproxyItems = []Item{
	{Label: "global", InsertText: "global\n\tlog /dev/log local0\n\tdaemon\n", Detail: "HAProxy global process settings", Documentation: "Process-wide parameters (logging, chroot, stats socket, TLS defaults).", Kind: KindBlock, Priority: 96, IsSnippet: true},
	{Label: "defaults", InsertText: "defaults\n\tmode http\n\toption httplog\n\ttimeout connect 5000ms\n\ttimeout client 50000ms\n\ttimeout server 50000ms\n", Detail: "HAProxy default section", Documentation: "Default timeouts, mode, and logging inherited by frontend/backend.", Kind: KindBlock, Priority: 95, IsSnippet: true},
	{Label: "frontend", InsertText: "frontend ", Detail: "Frontend listener section", Documentation: "Defines listening sockets and request routing rules.", Kind: KindBlock, Priority: 94},
	{Label: "backend", InsertText: "backend ", Detail: "Backend server pool", Documentation: "Defines a pool of upstream servers and load-balancing method.", Kind: KindBlock, Priority: 93},
	{Label: "listen", InsertText: "listen stats\n\tbind *:8404\n\tmode http\n\tstats enable\n\tstats uri /stats\n", Detail: "Combined frontend/backend section", Documentation: "Defines a complete proxy or stats listener.", Kind: KindBlock, Priority: 88, IsSnippet: true},
	{Label: "bind", InsertText: "bind *:443 ssl crt ", Detail: "Listening socket & TLS cert", Documentation: "Binds frontend to IP:port with optional SSL/TLS PEM bundle.", Kind: KindDirective, Priority: 92},
	{Label: "mode", InsertText: "mode http", Detail: "Proxy mode (http / tcp)", Documentation: "Sets protocol mode for frontend/backend.", Kind: KindDirective, Priority: 90},
	{Label: "default_backend", InsertText: "default_backend ", Detail: "Default backend pool", Documentation: "Routes requests to the named backend.", Kind: KindDirective, Priority: 91},
	{Label: "balance", InsertText: "balance roundrobin", Detail: "Load balancing algorithm", Documentation: "Selects load-balancing algorithm (roundrobin, leastconn, source).", Kind: KindDirective, Priority: 89},
	{Label: "option", InsertText: "option httpchk GET /", Detail: "Enable HAProxy option", Documentation: "Enables HTTP health checks, httplog, dontlognull, forwardfor, etc.", Kind: KindDirective, Priority: 87},
	{Label: "http-request", InsertText: "http-request redirect scheme https code 301", Detail: "HTTP request rule", Documentation: "Rewrites, redirects, or filters incoming HTTP requests.", Kind: KindDirective, Priority: 86},
	{Label: "http-response", InsertText: "http-response set-header ", Detail: "HTTP response rule", Documentation: "Modifies HTTP response headers.", Kind: KindDirective, Priority: 85},
	{Label: "server", InsertText: "server web-01 10.0.2.11:8080 check", Detail: "Backend server entry", Documentation: "Defines an upstream server with health checking.", Kind: KindDirective, Priority: 92},
	{Label: "timeout", InsertText: "timeout ", Detail: "Timeout setting", Documentation: "Sets connect, client, or server timeout (e.g. 5000ms, 50s).", Kind: KindDirective, Priority: 84},
	{Label: "ssl-default-bind-ciphersuites", InsertText: "ssl-default-bind-ciphersuites TLS_AES_128_GCM_SHA256:TLS_AES_256_GCM_SHA384:TLS_CHACHA20_POLY1305_SHA256", Detail: "TLS 1.3 cipher suites", Documentation: "Sets default TLS 1.3 ciphersuites for bind lines.", Kind: KindDirective, Priority: 80},
	{Label: "ssl-default-bind-options", InsertText: "ssl-default-bind-options ssl-min-ver TLSv1.2 no-tls-tickets", Detail: "Default TLS bind options", Documentation: "Enforces minimum TLS version and security flags.", Kind: KindDirective, Priority: 79},
	{Label: "stats", InsertText: "stats enable", Detail: "HAProxy statistics option", Documentation: "Configures HAProxy stats dashboard (enable, uri, refresh).", Kind: KindDirective, Priority: 78},
}

var ifupdownItems = []Item{
	{Label: "auto", InsertText: "auto ens18", Detail: "Bring interface up at boot", Documentation: "Starts the named interface automatically on boot/ifup -a.", Kind: KindDirective, Priority: 98},
	{Label: "iface", InsertText: "iface ens18 inet static\n\taddress ", Detail: "Interface configuration stanza", Documentation: "Defines IPv4/IPv6 method (static, dhcp, loopback, manual).", Kind: KindBlock, Priority: 97, IsSnippet: true},
	{Label: "address", InsertText: "address ", Detail: "IPv4/IPv6 CIDR address", Documentation: "Static IP address with CIDR prefix, e.g. 10.0.1.10/24.", Kind: KindProperty, Priority: 95},
	{Label: "gateway", InsertText: "gateway ", Detail: "Default gateway IP", Documentation: "Default IPv4/IPv6 gateway for this interface.", Kind: KindProperty, Priority: 94},
	{Label: "dns-nameservers", InsertText: "dns-nameservers 10.0.1.10", Detail: "DNS resolver IPs", Documentation: "Space-separated DNS nameserver IPs (used by resolvconf).", Kind: KindProperty, Priority: 90},
	{Label: "dns-search", InsertText: "dns-search nusantara.id", Detail: "DNS search domain", Documentation: "Default DNS search suffix.", Kind: KindProperty, Priority: 84},
	{Label: "netmask", InsertText: "netmask 255.255.255.0", Detail: "Subnet mask", Documentation: "IPv4 subnet mask (optional if CIDR used in address).", Kind: KindProperty, Priority: 80},
	{Label: "bridge_ports", InsertText: "bridge_ports none", Detail: "Linux bridge member ports", Documentation: "Physical interfaces attached to this bridge.", Kind: KindProperty, Priority: 78},
	{Label: "pre-up", InsertText: "pre-up ", Detail: "Command before interface up", Documentation: "Hook executed before bringing interface up.", Kind: KindProperty, Priority: 72},
	{Label: "post-up", InsertText: "post-up ", Detail: "Command after interface up", Documentation: "Hook executed after bringing interface up.", Kind: KindProperty, Priority: 71},
}

var opensslItems = []Item{
	{Label: "[req]", InsertText: "[req]\ndefault_bits = 2048\nprompt = no\ndefault_md = sha256\ndistinguished_name = dn\n", Detail: "Certificate request section", Documentation: "Main OpenSSL req configuration section.", Kind: KindBlock, Priority: 96, IsSnippet: true},
	{Label: "[dn]", InsertText: "[dn]\nC = ID\nO = \nCN = ", Detail: "Distinguished Name fields", Documentation: "Subject DN fields (C, ST, L, O, OU, CN).", Kind: KindBlock, Priority: 94, IsSnippet: true},
	{Label: "[v3_ca]", InsertText: "[v3_ca]\nsubjectKeyIdentifier = hash\nauthorityKeyIdentifier = keyid:always,issuer\nbasicConstraints = critical, CA:TRUE\nkeyUsage = critical, cRLSign, keyCertSign\n", Detail: "Root CA v3 extensions", Documentation: "X.509 v3 extensions for a Root Certificate Authority.", Kind: KindBlock, Priority: 92, IsSnippet: true},
	{Label: "[req_ext]", InsertText: "[req_ext]\nsubjectAltName = @alt_names\nextendedKeyUsage = serverAuth\n", Detail: "Server CSR/cert extensions", Documentation: "X.509 v3 extensions referencing SANs and EKU.", Kind: KindBlock, Priority: 91, IsSnippet: true},
	{Label: "[alt_names]", InsertText: "[alt_names]\nDNS.1 = ", Detail: "Subject Alternative Names", Documentation: "DNS.n and IP.n entries for modern TLS verification.", Kind: KindBlock, Priority: 90, IsSnippet: true},
	{Label: "distinguished_name", InsertText: "distinguished_name = dn", Detail: "DN section reference", Kind: KindProperty, Priority: 88},
	{Label: "x509_extensions", InsertText: "x509_extensions = v3_ca", Detail: "Self-signed v3 extensions", Kind: KindProperty, Priority: 87},
	{Label: "req_extensions", InsertText: "req_extensions = req_ext", Detail: "CSR v3 extensions", Kind: KindProperty, Priority: 86},
	{Label: "subjectAltName", InsertText: "subjectAltName = @alt_names", Detail: "SAN extension reference", Kind: KindProperty, Priority: 89},
	{Label: "extendedKeyUsage", InsertText: "extendedKeyUsage = serverAuth", Detail: "Extended Key Usage", Kind: KindProperty, Priority: 85},
	{Label: "basicConstraints", InsertText: "basicConstraints = critical, CA:TRUE", Detail: "CA basic constraints", Kind: KindProperty, Priority: 84},
	{Label: "keyUsage", InsertText: "keyUsage = critical, cRLSign, keyCertSign", Detail: "Key usage flags", Kind: KindProperty, Priority: 83},
}

var sysctlItems = []Item{
	{Label: "net.ipv4.ip_forward", InsertText: "net.ipv4.ip_forward = 1", Detail: "Enable IPv4 packet forwarding", Documentation: "Required on routers/firewalls (e.g. fw.nusantara.id) to forward packets between interfaces.", Kind: KindDirective, Priority: 98},
	{Label: "net.ipv6.conf.all.forwarding", InsertText: "net.ipv6.conf.all.forwarding = 1", Detail: "Enable IPv6 packet forwarding", Documentation: "Enables IPv6 routing across interfaces.", Kind: KindDirective, Priority: 88},
	{Label: "net.ipv4.conf.all.rp_filter", InsertText: "net.ipv4.conf.all.rp_filter = 1", Detail: "Reverse path filtering", Documentation: "Protects against IP spoofing on symmetric routes.", Kind: KindDirective, Priority: 82},
}

func initLKS2026Providers(e *Engine) {
	e.Register("haproxy", NewDictProvider("haproxy", haproxyItems))
	e.Register("ifupdown", NewDictProvider("ifupdown", ifupdownItems))
	e.Register("openssl", NewDictProvider("openssl", opensslItems))
	e.Register("sysctl", NewDictProvider("sysctl", sysctlItems))
}

var _ = strings.TrimSpace
