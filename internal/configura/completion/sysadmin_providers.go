package completion

import "strings"

// DictProvider provides structured directive completion for key-value or block-based sysadmin configs.
type DictProvider struct {
	id    string
	items []Item
}

// NewDictProvider creates a provider with curated profile items.
func NewDictProvider(id string, items []Item) *DictProvider {
	return &DictProvider{id: id, items: items}
}

// ID returns the provider identifier.
func (p *DictProvider) ID() string {
	return p.id
}

// Complete returns profile items, optionally narrowed by value context after '=' or spaces.
func (p *DictProvider) Complete(ctx Context) Result {
	before := strings.TrimSpace(strings.TrimSuffix(ctx.BeforeCursor, ctx.Prefix))
	if strings.HasSuffix(before, "=") && (p.id == "postfix" || p.id == "dovecot") {
		return Result{
			ProviderID: p.id,
			Items: []Item{
				{Label: "yes", Detail: "Enable setting", Kind: KindValue, Priority: 90},
				{Label: "no", Detail: "Disable setting", Kind: KindValue, Priority: 85},
			},
		}
	}
	return Result{Items: p.items, ProviderID: p.id}
}

var postfixItems = []Item{
	{Label: "myhostname", InsertText: "myhostname = ", Detail: "FQDN of mail server", Documentation: "Internet hostname of this mail system.", Kind: KindDirective, Priority: 95},
	{Label: "mydomain", InsertText: "mydomain = ", Detail: "Local domain name", Documentation: "Internet domain name of this mail system.", Kind: KindDirective, Priority: 90},
	{Label: "myorigin", InsertText: "myorigin = $mydomain", Detail: "Origin domain for local mail", Documentation: "Domain name that locally-posted mail appears to come from.", Kind: KindDirective, Priority: 88},
	{Label: "mydestination", InsertText: "mydestination = $myhostname, localhost.$mydomain, localhost", Detail: "Local delivery domains", Documentation: "List of domains delivered via local(8) transport.", Kind: KindDirective, Priority: 92},
	{Label: "mynetworks", InsertText: "mynetworks = 127.0.0.0/8 [::ffff:127.0.0.0]/104 [::1]/128", Detail: "Trusted client networks", Documentation: "List of trusted remote SMTP clients allowed to relay.", Kind: KindDirective, Priority: 94},
	{Label: "inet_interfaces", InsertText: "inet_interfaces = all", Detail: "Listening network interfaces", Documentation: "Network interface addresses that this mail system receives mail on.", Kind: KindDirective, Priority: 91},
	{Label: "relayhost", InsertText: "relayhost = ", Detail: "Next-hop relay host", Documentation: "Default host to send non-local mail to.", Kind: KindDirective, Priority: 84},
	{Label: "smtpd_tls_cert_file", InsertText: "smtpd_tls_cert_file = ", Detail: "SMTPD TLS certificate", Documentation: "File with Postfix SMTP server RSA/ECDSA certificate in PEM format.", Kind: KindDirective, Priority: 82},
	{Label: "smtpd_tls_key_file", InsertText: "smtpd_tls_key_file = ", Detail: "SMTPD TLS private key", Documentation: "File with Postfix SMTP server private key in PEM format.", Kind: KindDirective, Priority: 81},
	{Label: "smtpd_recipient_restrictions", InsertText: "smtpd_recipient_restrictions = permit_mynetworks, permit_sasl_authenticated, reject_unauth_destination", Detail: "Recipient access restrictions", Documentation: "Restrictions applied in the context of the RCPT TO command.", Kind: KindDirective, Priority: 86},
	{Label: "smtpd_sasl_type", InsertText: "smtpd_sasl_type = dovecot", Detail: "SASL backend type", Documentation: "Selects Dovecot SASL authentication provider.", Kind: KindDirective, Priority: 85},
	{Label: "smtpd_sasl_path", InsertText: "smtpd_sasl_path = private/auth", Detail: "Dovecot SASL socket path", Documentation: "Path relative to Postfix queue directory for Dovecot auth socket.", Kind: KindDirective, Priority: 84},
	{Label: "smtpd_sasl_auth_enable", InsertText: "smtpd_sasl_auth_enable = yes", Detail: "Enable SMTP SASL auth", Documentation: "Enables SASL authentication on smtpd.", Kind: KindDirective, Priority: 83},
	{Label: "virtual_mailbox_domains", InsertText: "virtual_mailbox_domains = ", Detail: "Virtual mailbox domains", Documentation: "Postfix is final destination for the specified list of virtual domains.", Kind: KindDirective, Priority: 78},
	{Label: "virtual_mailbox_maps", InsertText: "virtual_mailbox_maps = ldap:/etc/postfix/ldap-users.cf", Detail: "Virtual mailbox lookup table", Documentation: "Maps recipient addresses to Maildir paths (e.g. via LDAP).", Kind: KindDirective, Priority: 77},
	{Label: "virtual_mailbox_base", InsertText: "virtual_mailbox_base = /var/vmail/", Detail: "Base directory for virtual mailboxes", Documentation: "Root directory prepended to virtual_mailbox_maps results.", Kind: KindDirective, Priority: 76},
	{Label: "search_base", InsertText: "search_base = ou=users,dc=", Detail: "Postfix LDAP search base", Documentation: "LDAP search base DN in ldap-users.cf.", Kind: KindDirective, Priority: 75},
	{Label: "query_filter", InsertText: "query_filter = (&(objectClass=inetOrgPerson)(|(mail=%s)(uid=%u))(memberOf=cn=mail,ou=groups,dc=))", Detail: "Postfix LDAP query filter", Documentation: "LDAP filter for resolving valid mail recipients.", Kind: KindDirective, Priority: 74},
}

var dovecotItems = []Item{
	{Label: "protocols", InsertText: "protocols = imap lmtp", Detail: "Enabled mail protocols", Documentation: "Space-separated list of protocols Dovecot should serve.", Kind: KindDirective, Priority: 95},
	{Label: "mail_location", InsertText: "mail_location = maildir:~/Maildir", Detail: "Mailbox storage location", Documentation: "Defines format and path of user mailboxes.", Kind: KindDirective, Priority: 94},
	{Label: "auth_mechanisms", InsertText: "auth_mechanisms = plain login", Detail: "SASL authentication mechanisms", Documentation: "Space-separated list of allowed SASL mechanisms.", Kind: KindDirective, Priority: 90},
	{Label: "ssl", InsertText: "ssl = required", Detail: "TLS requirement", Documentation: "Controls SSL/TLS support (yes, no, required).", Kind: KindDirective, Priority: 92},
	{Label: "ssl_cert", InsertText: "ssl_cert = </etc/ssl/certs/dovecot.pem", Detail: "TLS certificate path", Documentation: "PEM-encoded X.509 SSL/TLS certificate (prefix with '<').", Kind: KindDirective, Priority: 86},
	{Label: "ssl_key", InsertText: "ssl_key = </etc/ssl/private/dovecot.key", Detail: "TLS private key path", Documentation: "PEM-encoded private key (prefix with '<').", Kind: KindDirective, Priority: 85},
	{Label: "passdb", InsertText: "passdb {\n\tdriver = pam\n}", Detail: "Password database block", Documentation: "Defines how user passwords are verified.", Kind: KindBlock, Priority: 84, IsSnippet: true},
	{Label: "userdb", InsertText: "userdb {\n\tdriver = passwd\n}", Detail: "User database block", Documentation: "Defines where user UID/GID/home metadata is fetched.", Kind: KindBlock, Priority: 83, IsSnippet: true},
	{Label: "unix_listener", InsertText: "unix_listener /var/spool/postfix/private/auth {\n\tmode = 0660\n\tuser = postfix\n\tgroup = postfix\n}", Detail: "Postfix SASL auth socket", Documentation: "Exposes Dovecot SASL socket to Postfix inside chroot.", Kind: KindBlock, Priority: 82, IsSnippet: true},
	{Label: "auth_bind", InsertText: "auth_bind = yes", Detail: "Dovecot LDAP bind auth", Documentation: "Authenticates users by binding directly to LDAP as the user DN.", Kind: KindDirective, Priority: 81},
	{Label: "user_filter", InsertText: "user_filter = (&(objectClass=inetOrgPerson)(uid=%n)(memberOf=cn=mail,ou=groups,dc=))", Detail: "Dovecot LDAP user filter", Documentation: "LDAP filter matching authorized mail users.", Kind: KindDirective, Priority: 80},
}

var openvpnItems = []Item{
	{Label: "dev", InsertText: "dev tun", Detail: "Virtual network device", Documentation: "Selects tun (L3 routed) or tap (L2 bridged) virtual device.", Kind: KindDirective, Priority: 96},
	{Label: "proto", InsertText: "proto udp", Detail: "Transport protocol", Documentation: "Protocol for communicating with remote peer (udp, tcp).", Kind: KindDirective, Priority: 95},
	{Label: "port", InsertText: "port 1194", Detail: "TCP/UDP port", Documentation: "Port number for both local and remote unless lport/rport are set.", Kind: KindDirective, Priority: 92},
	{Label: "remote", InsertText: "remote ", Detail: "Remote server host & port", Documentation: "Specifies remote OpenVPN server hostname/IP and port.", Kind: KindDirective, Priority: 94},
	{Label: "server", InsertText: "server 10.8.0.0 255.255.255.0", Detail: "VPN subnet (server mode)", Documentation: "Configures OpenVPN in multi-client server mode with the given subnet.", Kind: KindDirective, Priority: 90},
	{Label: "ca", InsertText: "ca ca.crt", Detail: "CA certificate", Documentation: "Certificate authority (CA) file in .pem format.", Kind: KindDirective, Priority: 88},
	{Label: "cert", InsertText: "cert server.crt", Detail: "Local peer certificate", Documentation: "Local peer's signed certificate in .pem format.", Kind: KindDirective, Priority: 87},
	{Label: "key", InsertText: "key server.key", Detail: "Local private key", Documentation: "Local peer's private key in .pem format.", Kind: KindDirective, Priority: 86},
	{Label: "tls-crypt", InsertText: "tls-crypt ta.key", Detail: "Encrypt & authenticate TLS control channel", Documentation: "Encrypts and authenticates all control channel packets.", Kind: KindDirective, Priority: 89},
	{Label: "data-ciphers", InsertText: "data-ciphers AES-256-GCM:AES-128-GCM:CHACHA20-POLY1305", Detail: "Allowed data channel ciphers", Documentation: "Colon-separated list of allowed data channel ciphers.", Kind: KindDirective, Priority: 85},
	{Label: "push", InsertText: "push \"redirect-gateway def1 bypass-dhcp\"", Detail: "Push option to client", Documentation: "Pushes a config option from server to connecting clients.", Kind: KindDirective, Priority: 80},
	{Label: "persist-key", Detail: "Keep key across restarts", Documentation: "Avoids re-reading key files on SIGUSR1/ping-restart.", Kind: KindDirective, Priority: 72},
	{Label: "persist-tun", Detail: "Keep tun/tap open across restarts", Documentation: "Leaves tun/tap device open across SIGUSR1/ping-restart.", Kind: KindDirective, Priority: 71},
}

var bind9Items = []Item{
	{Label: "options", InsertText: "options {\n\tdirectory \"/var/cache/bind\";\n\trecursion no;\n};", Detail: "Global BIND9 options block", Documentation: "Defines global named server configuration options.", Kind: KindBlock, Priority: 96, IsSnippet: true},
	{Label: "zone", InsertText: "zone \"example.com\" {\n\ttype primary;\n\tfile \"/etc/bind/db.example.com\";\n};", Detail: "DNS zone block", Documentation: "Declares an authoritative, secondary, or forward DNS zone.", Kind: KindBlock, Priority: 95, IsSnippet: true},
	{Label: "type", InsertText: "type primary;", Detail: "Zone type", Documentation: "Sets zone role (primary/master, secondary/slave, hint, forward, stub).", Kind: KindDirective, Priority: 92},
	{Label: "file", InsertText: "file \"\";", Detail: "Zone database file", Documentation: "Path to the zone master file.", Kind: KindDirective, Priority: 90},
	{Label: "allow-query", InsertText: "allow-query { any; };", Detail: "ACL for DNS queries", Documentation: "Specifies which hosts are allowed to send ordinary DNS queries.", Kind: KindDirective, Priority: 88},
	{Label: "recursion", InsertText: "recursion no;", Detail: "Enable/disable recursion", Documentation: "Controls whether named performs recursive queries for clients.", Kind: KindDirective, Priority: 87},
	{Label: "forwarders", InsertText: "forwarders { 1.1.1.1; 8.8.8.8; };", Detail: "Upstream DNS forwarders", Documentation: "List of IP addresses to forward queries to.", Kind: KindDirective, Priority: 84},
	{Label: "listen-on", InsertText: "listen-on { any; };", Detail: "IPv4 listen addresses", Documentation: "Specifies IPv4 interfaces and port on which named listens.", Kind: KindDirective, Priority: 82},
	{Label: "dnssec-validation", InsertText: "dnssec-validation no;", Detail: "DNSSEC validation mode", Documentation: "Controls DNSSEC validation (auto, yes, no).", Kind: KindDirective, Priority: 80},
	{Label: "allow-recursion", InsertText: "allow-recursion { 127.0.0.1; 10.0.1.0/24; };", Detail: "ACL for recursive DNS queries", Documentation: "Restricts which subnets may send recursive DNS queries.", Kind: KindDirective, Priority: 81},
	{Label: "$TTL", InsertText: "$TTL 604800", Detail: "Zone default TTL", Documentation: "Default Time-To-Live for records in a BIND9 zone file.", Kind: KindDirective, Priority: 85},
	{Label: "IN SOA", InsertText: "@\tIN\tSOA\tns1.example.com. admin.example.com. (\n\t2026040501\t; Serial\n\t604800\t\t; Refresh\n\t86400\t\t; Retry\n\t2419200\t\t; Expire\n\t604800 )\t; Negative Cache TTL", Detail: "Zone Start of Authority record", Documentation: "Primary SOA record required at the apex of every DNS zone.", Kind: KindSnippet, Priority: 86, IsSnippet: true},
	{Label: "IN A", InsertText: "\tIN\tA\t", Detail: "IPv4 Address record", Documentation: "Maps hostname to IPv4 address.", Kind: KindDirective, Priority: 83},
	{Label: "IN PTR", InsertText: "\tIN\tPTR\t", Detail: "Reverse DNS pointer record", Documentation: "Maps IP octet in reverse zone to FQDN.", Kind: KindDirective, Priority: 79},
	{Label: "IN CNAME", InsertText: "\tIN\tCNAME\t", Detail: "Canonical Name alias record", Documentation: "Aliases one domain name to another.", Kind: KindDirective, Priority: 78},
	{Label: "IN MX", InsertText: "@\tIN\tMX\t10 ", Detail: "Mail Exchanger record", Documentation: "Specifies mail server hostname and preference priority.", Kind: KindDirective, Priority: 77},
}
