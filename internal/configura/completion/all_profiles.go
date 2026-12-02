package completion

import "strings"

var ldifItems = []Item{
	{Label: "dn:", InsertText: "dn: ", Detail: "Distinguished Name (entry identifier)", Documentation: "Specifies the Distinguished Name (DN) of the directory entry, e.g. dn: cn=admin,dc=example,dc=com.", Kind: KindDirective, Priority: 99},
	{Label: "objectClass:", InsertText: "objectClass: ", Detail: "LDAP object class", Documentation: "Defines an objectClass for the entry (e.g. inetOrgPerson, organizationalUnit, posixAccount).", Kind: KindDirective, Priority: 96},
	{Label: "changetype:", InsertText: "changetype: ", Detail: "LDIF change operation", Documentation: "Specifies modification operation: add, modify, delete, or modrdn.", Kind: KindDirective, Priority: 94},
	{Label: "cn:", InsertText: "cn: ", Detail: "Common Name", Documentation: "Common name attribute of the entry.", Kind: KindProperty, Priority: 90},
	{Label: "sn:", InsertText: "sn: ", Detail: "Surname", Documentation: "Family/last name attribute (required by person/inetOrgPerson).", Kind: KindProperty, Priority: 88},
	{Label: "uid:", InsertText: "uid: ", Detail: "User ID", Documentation: "Login/user identifier attribute.", Kind: KindProperty, Priority: 87},
	{Label: "ou:", InsertText: "ou: ", Detail: "Organizational Unit", Documentation: "Organizational unit name (e.g. ou: People).", Kind: KindProperty, Priority: 86},
	{Label: "dc:", InsertText: "dc: ", Detail: "Domain Component", Documentation: "Domain component attribute (e.g. dc: example).", Kind: KindProperty, Priority: 85},
	{Label: "o:", InsertText: "o: ", Detail: "Organization", Documentation: "Organization name attribute.", Kind: KindProperty, Priority: 82},
	{Label: "mail:", InsertText: "mail: ", Detail: "Email address", Documentation: "RFC 822 email address attribute.", Kind: KindProperty, Priority: 84},
	{Label: "userPassword:", InsertText: "userPassword: ", Detail: "User password", Documentation: "User password (hashed e.g. {SSHA}... or cleartext).", Kind: KindProperty, Priority: 83},
	{Label: "uidNumber:", InsertText: "uidNumber: ", Detail: "POSIX numeric UID", Documentation: "Numeric Unix user ID for posixAccount.", Kind: KindProperty, Priority: 78},
	{Label: "gidNumber:", InsertText: "gidNumber: ", Detail: "POSIX numeric GID", Documentation: "Numeric Unix primary group ID.", Kind: KindProperty, Priority: 77},
	{Label: "homeDirectory:", InsertText: "homeDirectory: /home/", Detail: "POSIX home directory", Documentation: "Absolute path to the user's home directory.", Kind: KindProperty, Priority: 76},
	{Label: "loginShell:", InsertText: "loginShell: /bin/bash", Detail: "POSIX login shell", Documentation: "Path to the user's login shell.", Kind: KindProperty, Priority: 75},
	{Label: "memberUid:", InsertText: "memberUid: ", Detail: "POSIX group member UID", Documentation: "Username belonging to a posixGroup.", Kind: KindProperty, Priority: 74},
	{Label: "member:", InsertText: "member: ", Detail: "Group member DN", Documentation: "Distinguished Name of a member in groupOfNames.", Kind: KindProperty, Priority: 73},
	{Label: "add:", InsertText: "add: ", Detail: "Modify: add attribute", Documentation: "Adds attribute values in a changetype: modify block.", Kind: KindKeyword, Priority: 80},
	{Label: "replace:", InsertText: "replace: ", Detail: "Modify: replace attribute", Documentation: "Replaces attribute values in a changetype: modify block.", Kind: KindKeyword, Priority: 79},
	{Label: "delete:", InsertText: "delete: ", Detail: "Modify: delete attribute", Documentation: "Deletes attribute values in a changetype: modify block.", Kind: KindKeyword, Priority: 78},
	{Label: "description:", InsertText: "description: ", Detail: "Entry description", Documentation: "Human-readable description of the entry.", Kind: KindProperty, Priority: 70},
}

var openldapItems = []Item{
	{Label: "dn:", InsertText: "dn: ", Detail: "cn=config entry DN", Documentation: "Distinguished Name for OLC (cn=config) LDIF configuration entries.", Kind: KindDirective, Priority: 96},
	{Label: "olcDatabase:", InsertText: "olcDatabase: mdb", Detail: "Backend database type", Documentation: "Defines OpenLDAP backend database (e.g. {1}mdb, {0}config).", Kind: KindDirective, Priority: 95},
	{Label: "olcSuffix:", InsertText: "olcSuffix: dc=example,dc=com", Detail: "Directory base DN suffix", Documentation: "Base Distinguished Name served by this database.", Kind: KindDirective, Priority: 94},
	{Label: "olcRootDN:", InsertText: "olcRootDN: cn=admin,dc=example,dc=com", Detail: "Superuser Root DN", Documentation: "Administrative DN with unrestricted access to the database.", Kind: KindDirective, Priority: 93},
	{Label: "olcRootPW:", InsertText: "olcRootPW: ", Detail: "Root DN password hash", Documentation: "Hashed password (from slappasswd) for olcRootDN.", Kind: KindDirective, Priority: 92},
	{Label: "olcAccess:", InsertText: "olcAccess: to * by self write by * read", Detail: "Access control rule (ACL)", Documentation: "Defines who can read/write which attributes and entries.", Kind: KindDirective, Priority: 90},
	{Label: "olcDbDirectory:", InsertText: "olcDbDirectory: /var/lib/ldap", Detail: "Database storage path", Documentation: "Filesystem directory where MDB database files are stored.", Kind: KindDirective, Priority: 88},
	{Label: "olcDbIndex:", InsertText: "olcDbIndex: objectClass eq", Detail: "Attribute index rule", Documentation: "Maintains indexes for faster LDAP search filters.", Kind: KindDirective, Priority: 85},
	{Label: "olcTLSCertificateFile:", InsertText: "olcTLSCertificateFile: ", Detail: "TLS server certificate", Documentation: "Path to PEM-encoded TLS server certificate.", Kind: KindDirective, Priority: 82},
	{Label: "olcTLSCertificateKeyFile:", InsertText: "olcTLSCertificateKeyFile: ", Detail: "TLS server private key", Documentation: "Path to PEM-encoded TLS private key.", Kind: KindDirective, Priority: 81},
	{Label: "database", InsertText: "database mdb", Detail: "slapd.conf database backend", Documentation: "Starts a database backend section in slapd.conf (mdb, config, monitor).", Kind: KindDirective, Priority: 89},
	{Label: "suffix", InsertText: "suffix \"dc=example,dc=com\"", Detail: "slapd.conf base DN", Documentation: "Specifies the DN suffix of queries handled by this database.", Kind: KindDirective, Priority: 87},
	{Label: "rootdn", InsertText: "rootdn \"cn=admin,dc=example,dc=com\"", Detail: "slapd.conf Root DN", Documentation: "Specifies the administrative superuser DN.", Kind: KindDirective, Priority: 86},
	{Label: "rootpw", InsertText: "rootpw ", Detail: "slapd.conf Root password", Documentation: "Specifies the hashed password for rootdn.", Kind: KindDirective, Priority: 85},
	{Label: "directory", InsertText: "directory /var/lib/ldap", Detail: "slapd.conf data directory", Documentation: "Directory containing database files.", Kind: KindDirective, Priority: 84},
	{Label: "moduleload", InsertText: "moduleload back_mdb", Detail: "Load dynamic backend module", Documentation: "Loads a slapd dynamic module.", Kind: KindDirective, Priority: 80},
	{Label: "include", InsertText: "include /etc/ldap/schema/core.schema", Detail: "Include schema file", Documentation: "Includes an LDAP schema definition file.", Kind: KindDirective, Priority: 79},
	{Label: "BASE", InsertText: "BASE dc=example,dc=com", Detail: "ldap.conf default base DN", Documentation: "Default search base for ldapsearch/ldapmodify clients.", Kind: KindDirective, Priority: 76},
	{Label: "URI", InsertText: "URI ldap://localhost", Detail: "ldap.conf server URI", Documentation: "Space-separated list of LDAP server URIs.", Kind: KindDirective, Priority: 75},
	{Label: "TLS_CACERT", InsertText: "TLS_CACERT /etc/ssl/certs/ca-certificates.crt", Detail: "ldap.conf CA bundle", Documentation: "Path to CA certificate file for TLS verification.", Kind: KindDirective, Priority: 74},
}

var iptablesItems = []Item{
	{Label: "*filter", InsertText: "*filter\n:INPUT DROP [0:0]\n:FORWARD DROP [0:0]\n:OUTPUT ACCEPT [0:0]\n", Detail: "Filter table header", Documentation: "Standard packet filtering table in iptables-restore format.", Kind: KindBlock, Priority: 96, IsSnippet: true},
	{Label: "*nat", InsertText: "*nat\n:PREROUTING ACCEPT [0:0]\n:POSTROUTING ACCEPT [0:0]\n", Detail: "NAT table header", Documentation: "Network Address Translation table.", Kind: KindBlock, Priority: 92, IsSnippet: true},
	{Label: "*mangle", InsertText: "*mangle\n", Detail: "Mangle table header", Documentation: "Packet alteration table.", Kind: KindBlock, Priority: 80},
	{Label: "-A", InsertText: "-A INPUT ", Detail: "Append rule to chain", Documentation: "Appends a rule to the end of the selected chain.", Kind: KindDirective, Priority: 95},
	{Label: "-I", InsertText: "-I INPUT 1 ", Detail: "Insert rule into chain", Documentation: "Inserts a rule at the given position in the chain.", Kind: KindDirective, Priority: 88},
	{Label: "--dport", InsertText: "--dport ", Detail: "Destination port", Documentation: "Matches destination port or port range (requires -p tcp/udp).", Kind: KindProperty, Priority: 90},
	{Label: "--sport", InsertText: "--sport ", Detail: "Source port", Documentation: "Matches source port or port range.", Kind: KindProperty, Priority: 84},
	{Label: "--ctstate", InsertText: "--ctstate ESTABLISHED,RELATED", Detail: "Conntrack state match", Documentation: "Matches connection tracking state (with -m conntrack).", Kind: KindProperty, Priority: 89},
	{Label: "ACCEPT", Detail: "Target: accept packet", Documentation: "Allows the packet through.", Kind: KindVerdict, Priority: 94},
	{Label: "DROP", Detail: "Target: drop packet", Documentation: "Silently discards the packet.", Kind: KindVerdict, Priority: 93},
	{Label: "REJECT", Detail: "Target: reject packet", Documentation: "Discards packet and sends an error response.", Kind: KindVerdict, Priority: 87},
	{Label: "MASQUERADE", Detail: "Target: dynamic SNAT", Documentation: "Rewrites source IP to outgoing interface IP (POSTROUTING).", Kind: KindVerdict, Priority: 85},
	{Label: "COMMIT", Detail: "Commit table rules", Documentation: "Applies the preceding table rules atomically.", Kind: KindKeyword, Priority: 91},
}

var unboundItems = []Item{
	{Label: "server:", InsertText: "server:\n\t", Detail: "Main Unbound server block", Documentation: "Global resolver configuration section.", Kind: KindBlock, Priority: 98},
	{Label: "forward-zone:", InsertText: "forward-zone:\n\tname: \".\"\n\tforward-addr: 1.1.1.1", Detail: "DNS forwarding zone", Documentation: "Forwards matching queries to upstream resolvers.", Kind: KindBlock, Priority: 95, IsSnippet: true},
	{Label: "stub-zone:", InsertText: "stub-zone:\n\t", Detail: "Stub zone block", Documentation: "Defines an authoritative stub zone.", Kind: KindBlock, Priority: 86},
	{Label: "remote-control:", InsertText: "remote-control:\n\tcontrol-enable: yes", Detail: "unbound-control settings", Documentation: "Configures remote/local control socket.", Kind: KindBlock, Priority: 84},
	{Label: "interface:", InsertText: "interface: 0.0.0.0", Detail: "Listening IP address", Documentation: "IPv4/IPv6 address on which Unbound listens for queries.", Kind: KindDirective, Priority: 94},
	{Label: "port:", InsertText: "port: 53", Detail: "Listening UDP/TCP port", Documentation: "DNS port number (default 53).", Kind: KindDirective, Priority: 90},
	{Label: "access-control:", InsertText: "access-control: 127.0.0.0/8 allow", Detail: "Client ACL", Documentation: "Controls which IP/CIDR blocks are allowed to query.", Kind: KindDirective, Priority: 92},
	{Label: "do-ip4:", InsertText: "do-ip4: yes", Detail: "Enable IPv4", Documentation: "Enable or disable IPv4 queries.", Kind: KindDirective, Priority: 85},
	{Label: "do-ip6:", InsertText: "do-ip6: yes", Detail: "Enable IPv6", Documentation: "Enable or disable IPv6 queries.", Kind: KindDirective, Priority: 84},
	{Label: "prefetch:", InsertText: "prefetch: yes", Detail: "Prefetch expiring cache entries", Documentation: "Refreshes popular cache entries before TTL expires.", Kind: KindDirective, Priority: 82},
	{Label: "qname-minimisation:", InsertText: "qname-minimisation: yes", Detail: "QNAME minimisation (privacy)", Documentation: "Sends minimum required QNAME labels to authoritative servers.", Kind: KindDirective, Priority: 83},
	{Label: "forward-addr:", InsertText: "forward-addr: 1.1.1.1", Detail: "Upstream forwarder IP", Documentation: "IP address (and optional @port) of upstream DNS server.", Kind: KindDirective, Priority: 89},
}

var apacheItems = []Item{
	{Label: "<VirtualHost", InsertText: "<VirtualHost *:80>\n\tServerName example.com\n\tDocumentRoot /var/www/html\n</VirtualHost>", Detail: "VirtualHost block", Documentation: "Encloses directives that apply to a specific hostname/port.", Kind: KindBlock, Priority: 98, IsSnippet: true},
	{Label: "<Directory", InsertText: "<Directory /var/www/html>\n\tRequire all granted\n</Directory>", Detail: "Directory access block", Documentation: "Applies directives to a filesystem directory and subdirectories.", Kind: KindBlock, Priority: 94, IsSnippet: true},
	{Label: "<IfModule", InsertText: "<IfModule mod_ssl.c>\n\t\n</IfModule>", Detail: "Conditional module block", Documentation: "Applies directives only if the specified Apache module is loaded.", Kind: KindBlock, Priority: 86},
	{Label: "ServerName", InsertText: "ServerName ", Detail: "Primary hostname", Documentation: "Hostname and port that the server uses to identify itself.", Kind: KindDirective, Priority: 95},
	{Label: "ServerAlias", InsertText: "ServerAlias ", Detail: "Alternate hostnames", Documentation: "Alternate names for a host used when matching requests.", Kind: KindDirective, Priority: 88},
	{Label: "DocumentRoot", InsertText: "DocumentRoot /var/www/html", Detail: "Web root directory", Documentation: "Directory that forms the main document tree visible from the web.", Kind: KindDirective, Priority: 93},
	{Label: "LoadModule", InsertText: "LoadModule ", Detail: "Load Apache module", Documentation: "Links in the object file or library and adds it to active modules.", Kind: KindDirective, Priority: 85},
	{Label: "ProxyPass", InsertText: "ProxyPass / http://127.0.0.1:8080/", Detail: "Reverse proxy route", Documentation: "Maps remote servers into the space of the local server.", Kind: KindDirective, Priority: 90},
	{Label: "ProxyPassReverse", InsertText: "ProxyPassReverse / http://127.0.0.1:8080/", Detail: "Rewrite proxy response headers", Documentation: "Adjusts Location/Content-Location/URI headers from a proxied server.", Kind: KindDirective, Priority: 89},
	{Label: "Require", InsertText: "Require all granted", Detail: "Access authorization rule", Documentation: "Tests whether an authenticated user or host is authorized.", Kind: KindDirective, Priority: 87},
	{Label: "SSLEngine", InsertText: "SSLEngine on", Detail: "Enable TLS/SSL", Documentation: "Toggles usage of the SSL/TLS protocol engine.", Kind: KindDirective, Priority: 84},
	{Label: "SSLCertificateFile", InsertText: "SSLCertificateFile ", Detail: "TLS certificate path", Documentation: "Point to PEM-encoded certificate file for this virtual host.", Kind: KindDirective, Priority: 83},
	{Label: "ErrorLog", InsertText: "ErrorLog ${APACHE_LOG_DIR}/error.log", Detail: "Error log path", Documentation: "Location where the server logs errors.", Kind: KindDirective, Priority: 78},
	{Label: "CustomLog", InsertText: "CustomLog ${APACHE_LOG_DIR}/access.log combined", Detail: "Access log path", Documentation: "Sets filename and format of log file.", Kind: KindDirective, Priority: 77},
}

// INIProvider provides generic INI section/value completion.
type INIProvider struct{}

// NewINIProvider creates a new INIProvider.
func NewINIProvider() *INIProvider { return &INIProvider{} }

// ID returns the provider identifier.
func (p *INIProvider) ID() string { return "ini" }

// Complete suggests boolean/common values after '=' or section templates.
func (p *INIProvider) Complete(ctx Context) Result {
	before := strings.TrimSpace(strings.TrimSuffix(ctx.BeforeCursor, ctx.Prefix))
	if strings.HasSuffix(before, "=") {
		return Result{
			ProviderID: p.ID(),
			Items: []Item{
				{Label: "true", Detail: "Boolean true", Kind: KindValue, Priority: 90},
				{Label: "false", Detail: "Boolean false", Kind: KindValue, Priority: 88},
				{Label: "yes", Detail: "Affirmative value", Kind: KindValue, Priority: 84},
				{Label: "no", Detail: "Negative value", Kind: KindValue, Priority: 82},
			},
		}
	}
	return Result{
		ProviderID: p.ID(),
		Items: []Item{
			{Label: "[section]", InsertText: "[section]\n", Detail: "INI section header", Documentation: "Starts a named INI configuration section.", Kind: KindBlock, Priority: 85, IsSnippet: true},
			{Label: "key = value", InsertText: "key = ", Detail: "INI key-value pair", Kind: KindSnippet, Priority: 75, IsSnippet: true},
		},
	}
}
