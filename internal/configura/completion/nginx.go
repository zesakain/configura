package completion

import "strings"

type nginxBlock int

const (
	nginxBlockTop nginxBlock = iota
	nginxBlockEvents
	nginxBlockHTTP
	nginxBlockServer
	nginxBlockLocation
	nginxBlockUpstream
)

// NginxProvider provides block-context-aware completion for Nginx configurations.
type NginxProvider struct{}

// NewNginxProvider creates a new NginxProvider.
func NewNginxProvider() *NginxProvider {
	return &NginxProvider{}
}

// ID returns the provider identifier.
func (p *NginxProvider) ID() string {
	return "nginx"
}

// Complete generates Nginx directive suggestions valid for the enclosing block.
func (p *NginxProvider) Complete(ctx Context) Result {
	block := detectNginxBlock(ctx.Lines, ctx.LineNumber, ctx.BeforeCursor)
	beforePrefix := strings.TrimSpace(strings.TrimSuffix(ctx.BeforeCursor, ctx.Prefix))

	// If inside a directive argument position (e.g., "proxy_http_version "), suggest values.
	if items := nginxArgSuggestions(beforePrefix); len(items) > 0 {
		return Result{Items: items, ProviderID: p.ID()}
	}

	var items []Item
	switch block {
	case nginxBlockTop:
		items = nginxTopItems
	case nginxBlockEvents:
		items = nginxEventsItems
	case nginxBlockHTTP:
		items = nginxHTTPItems
	case nginxBlockServer:
		items = nginxServerItems
	case nginxBlockLocation:
		items = nginxLocationItems
	case nginxBlockUpstream:
		items = nginxUpstreamItems
	}

	return Result{Items: items, ProviderID: p.ID()}
}

func detectNginxBlock(lines []string, curLine int, beforeCursor string) nginxBlock {
	stack := []nginxBlock{nginxBlockTop}
	limit := curLine
	if limit >= len(lines) {
		limit = len(lines) - 1
	}

	for i := 0; i <= limit; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		if i == curLine {
			line = beforeCursor
		}
		line = stripNftComment(line) // '#' comments
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		opens := strings.Count(trimmed, "{")
		closes := strings.Count(trimmed, "}")

		for c := 0; c < opens; c++ {
			lower := strings.ToLower(trimmed)
			next := stack[len(stack)-1]
			switch {
			case strings.HasPrefix(lower, "events"):
				next = nginxBlockEvents
			case strings.HasPrefix(lower, "http"):
				next = nginxBlockHTTP
			case strings.HasPrefix(lower, "server"):
				next = nginxBlockServer
			case strings.HasPrefix(lower, "location"):
				next = nginxBlockLocation
			case strings.HasPrefix(lower, "upstream"):
				next = nginxBlockUpstream
			}
			stack = append(stack, next)
		}
		for c := 0; c < closes; c++ {
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		}
	}

	return stack[len(stack)-1]
}

func nginxArgSuggestions(beforePrefix string) []Item {
	fields := strings.Fields(strings.ToLower(beforePrefix))
	if len(fields) == 0 {
		return nil
	}
	switch fields[len(fields)-1] {
	case "proxy_http_version":
		return []Item{
			{Label: "1.1", Detail: "HTTP/1.1 (recommended for keepalive/WebSocket)", Kind: KindValue, Priority: 95},
			{Label: "1.0", Detail: "HTTP/1.0", Kind: KindValue, Priority: 70},
		}
	case "gzip", "server_tokens", "proxy_pass_request_body", "proxy_pass_request_headers", "tcp_nopush", "tcp_nodelay":
		return []Item{
			{Label: "on;", Detail: "Enable directive", Kind: KindValue, Priority: 90},
			{Label: "off;", Detail: "Disable directive", Kind: KindValue, Priority: 85},
		}
	}
	return nil
}

var nginxTopItems = []Item{
	{Label: "user", InsertText: "user www-data;", Detail: "Worker process user", Documentation: "Defines user and group credentials used by worker processes.", Kind: KindDirective, Priority: 80},
	{Label: "worker_processes", InsertText: "worker_processes auto;", Detail: "Number of worker processes", Documentation: "Defines the number of worker processes (auto matches CPU cores).", Kind: KindDirective, Priority: 90},
	{Label: "events", InsertText: "events {\n\tworker_connections 1024;\n}", Detail: "Events context block", Documentation: "Provides the configuration file context for connection processing.", Kind: KindBlock, Priority: 95, IsSnippet: true},
	{Label: "http", InsertText: "http {\n\t\n}", Detail: "HTTP context block", Documentation: "Provides the configuration context for HTTP/HTTPS server directives.", Kind: KindBlock, Priority: 95, IsSnippet: true},
	{Label: "include", InsertText: "include ", Detail: "Include config files", Documentation: "Includes another file or glob pattern into the configuration.", Kind: KindDirective, Priority: 75},
	{Label: "error_log", InsertText: "error_log /var/log/nginx/error.log warn;", Detail: "Error log path and level", Documentation: "Configures error logging path and severity level.", Kind: KindDirective, Priority: 70},
	{Label: "pid", InsertText: "pid /run/nginx.pid;", Detail: "PID file path", Documentation: "Defines a file that will store the process ID of the main process.", Kind: KindDirective, Priority: 60},
}

var nginxEventsItems = []Item{
	{Label: "worker_connections", InsertText: "worker_connections 1024;", Detail: "Max simultaneous connections", Documentation: "Sets the maximum number of simultaneous connections per worker process.", Kind: KindDirective, Priority: 95},
	{Label: "multi_accept", InsertText: "multi_accept on;", Detail: "Accept multiple connections", Documentation: "Allows a worker to accept all new connections at a time.", Kind: KindDirective, Priority: 80},
}

var nginxHTTPItems = []Item{
	{Label: "server", InsertText: "server {\n\tlisten 80;\n\tserver_name _;\n}", Detail: "Virtual server block", Documentation: "Sets configuration for a virtual server.", Kind: KindBlock, Priority: 95, IsSnippet: true},
	{Label: "upstream", InsertText: "upstream backend {\n\tserver 127.0.0.1:8080;\n}", Detail: "Upstream server group", Documentation: "Defines a group of servers referenced by proxy_pass.", Kind: KindBlock, Priority: 90, IsSnippet: true},
	{Label: "include", InsertText: "include /etc/nginx/conf.d/*.conf;", Detail: "Include virtual hosts", Documentation: "Includes external configuration files.", Kind: KindDirective, Priority: 85},
	{Label: "gzip", InsertText: "gzip on;", Detail: "Enable gzip compression", Documentation: "Enables or disables gzipping of responses.", Kind: KindDirective, Priority: 80},
	{Label: "server_tokens", InsertText: "server_tokens off;", Detail: "Hide Nginx version", Documentation: "Disables emitting Nginx version in error pages and Server header.", Kind: KindDirective, Priority: 78},
	{Label: "sendfile", InsertText: "sendfile on;", Detail: "Use kernel sendfile()", Documentation: "Enables or disables the use of sendfile().", Kind: KindDirective, Priority: 75},
	{Label: "keepalive_timeout", InsertText: "keepalive_timeout 65;", Detail: "Client keepalive timeout", Documentation: "Sets a timeout during which a keep-alive client connection stays open.", Kind: KindDirective, Priority: 70},
}

var nginxServerItems = []Item{
	{Label: "listen", InsertText: "listen 80;", Detail: "Listen address/port", Documentation: "Sets the address and port for IP, or path for UNIX socket.", Kind: KindDirective, Priority: 95},
	{Label: "server_name", InsertText: "server_name ", Detail: "Virtual server names", Documentation: "Sets names of a virtual server (domains, wildcards, or regex).", Kind: KindDirective, Priority: 92},
	{Label: "location", InsertText: "location / {\n\t\n}", Detail: "URI location block", Documentation: "Sets configuration depending on a request URI.", Kind: KindBlock, Priority: 94, IsSnippet: true},
	{Label: "root", InsertText: "root /var/www/html;", Detail: "Document root directory", Documentation: "Sets the root directory for requests.", Kind: KindDirective, Priority: 85},
	{Label: "index", InsertText: "index index.html index.htm;", Detail: "Default index files", Documentation: "Defines files that will be used as an index.", Kind: KindDirective, Priority: 80},
	{Label: "ssl_certificate", InsertText: "ssl_certificate ", Detail: "TLS certificate PEM path", Documentation: "Specifies a file with the certificate in the PEM format.", Kind: KindDirective, Priority: 84},
	{Label: "ssl_certificate_key", InsertText: "ssl_certificate_key ", Detail: "TLS private key PEM path", Documentation: "Specifies a file with the secret key in the PEM format.", Kind: KindDirective, Priority: 83},
	{Label: "return", InsertText: "return 301 https://$host$request_uri;", Detail: "Stop processing & return status", Documentation: "Stops processing and returns the specified code/redirect to a client.", Kind: KindDirective, Priority: 78},
	{Label: "access_log", InsertText: "access_log /var/log/nginx/access.log;", Detail: "Access log path", Documentation: "Sets the path, format, and configuration for a buffered log write.", Kind: KindDirective, Priority: 72},
	{Label: "error_log", InsertText: "error_log /var/log/nginx/error.log warn;", Detail: "Error log path", Documentation: "Configures logging for this virtual server.", Kind: KindDirective, Priority: 70},
}

var nginxLocationItems = []Item{
	{Label: "proxy_pass", InsertText: "proxy_pass http://127.0.0.1:8080;", Detail: "Forward requests to upstream", Documentation: "Passes requests to a proxied server.", Kind: KindDirective, Priority: 98},
	{Label: "proxy_set_header", InsertText: "proxy_set_header Host $host;", Detail: "Set upstream request header", Documentation: "Allows redefining or appending fields to the request header passed to the proxied server.", Kind: KindDirective, Priority: 92},
	{Label: "proxy_http_version", InsertText: "proxy_http_version 1.1;", Detail: "Upstream HTTP protocol version", Documentation: "Sets the HTTP protocol version for proxying (1.1 required for keepalive/WebSockets).", Kind: KindDirective, Priority: 88},
	{Label: "proxy_protocol", InsertText: "proxy_protocol ", Detail: "Enable PROXY protocol", Documentation: "Enables PROXY protocol for connections to upstream.", Kind: KindDirective, Priority: 82},
	{Label: "proxy_pass_request_body", InsertText: "proxy_pass_request_body on;", Detail: "Forward client request body", Documentation: "Indicates whether the original request body is passed to the proxied server.", Kind: KindDirective, Priority: 78},
	{Label: "proxy_pass_request_headers", InsertText: "proxy_pass_request_headers on;", Detail: "Forward client request headers", Documentation: "Indicates whether the header fields of the original request are passed to the proxied server.", Kind: KindDirective, Priority: 77},
	{Label: "try_files", InsertText: "try_files $uri $uri/ =404;", Detail: "Check file existence in order", Documentation: "Checks the existence of files in the specified order and uses the first found file.", Kind: KindDirective, Priority: 90},
	{Label: "fastcgi_pass", InsertText: "fastcgi_pass unix:/run/php/php-fpm.sock;", Detail: "Forward to FastCGI server", Documentation: "Sets the address of a FastCGI server.", Kind: KindDirective, Priority: 80},
	{Label: "alias", InsertText: "alias ", Detail: "Replacement path for location", Documentation: "Defines a replacement for the specified location.", Kind: KindDirective, Priority: 75},
	{Label: "add_header", InsertText: "add_header ", Detail: "Add response header", Documentation: "Adds the specified field to a response header.", Kind: KindDirective, Priority: 74},
	{Label: "expires", InsertText: "expires 30d;", Detail: "Cache-Control/Expires header", Documentation: "Enables or disables adding or modifying Expires and Cache-Control response headers.", Kind: KindDirective, Priority: 70},
}

var nginxUpstreamItems = []Item{
	{Label: "server", InsertText: "server 127.0.0.1:8080;", Detail: "Upstream server address", Documentation: "Defines the address and parameters of an upstream server.", Kind: KindDirective, Priority: 95},
	{Label: "keepalive", InsertText: "keepalive 32;", Detail: "Idle keepalive connections", Documentation: "Activates cache for connections to upstream servers.", Kind: KindDirective, Priority: 85},
	{Label: "least_conn", InsertText: "least_conn;", Detail: "Least-connections load balancing", Documentation: "Passes request to the server with the least number of active connections.", Kind: KindDirective, Priority: 80},
	{Label: "ip_hash", InsertText: "ip_hash;", Detail: "Client IP session persistence", Documentation: "Distributes requests based on client IPv4/IPv6 address.", Kind: KindDirective, Priority: 75},
}
