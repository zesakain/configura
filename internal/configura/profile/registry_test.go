package profile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultRegistryBuiltins(t *testing.T) {
	expected := []string{
		"nftables", "iptables", "openvpn", "wireguard",
		"bind9", "unbound",
		"postfix", "dovecot",
		"openldap", "ldif",
		"nginx", "apache",
		"yaml", "json", "toml", "ini",
	}

	for _, id := range expected {
		p, ok := DefaultRegistry.Get(id)
		require.True(t, ok, "expected profile %s to be registered", id)
		assert.Equal(t, id, p.ID)
		assert.NotEmpty(t, p.Name)
		assert.NotEmpty(t, p.Category)
	}

	// Alias lookups
	p, ok := DefaultRegistry.Get("nft")
	require.True(t, ok)
	assert.Equal(t, "nftables", p.ID)

	p, ok = DefaultRegistry.Get("ovpn")
	require.True(t, ok)
	assert.Equal(t, "openvpn", p.ID)

	p, ok = DefaultRegistry.Get("named")
	require.True(t, ok)
	assert.Equal(t, "bind9", p.ID)
}

func TestListByCategory(t *testing.T) {
	groups := DefaultRegistry.ListByCategory()
	require.Len(t, groups, len(CategoryOrder))
	assert.Equal(t, CategoryNetworking, groups[0].Category)
	assert.Len(t, groups[0].Profiles, 18)
}

func TestSearchProfiles(t *testing.T) {
	results := DefaultRegistry.Search("vpn")
	require.NotEmpty(t, results)
	assert.Equal(t, "openvpn", results[0].ID)

	results = DefaultRegistry.Search("mail")
	require.Len(t, results, 9)
}

func TestDetectArbitraryFilenames(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		lines    []string
		wantID   string
	}{
		{
			name:     "nftables in rules file",
			filename: "rules",
			lines: []string{
				"#!/usr/sbin/nft -f",
				"flush ruleset",
				"table inet filter {",
				"    chain input {",
				"        type filter hook input priority 0; policy drop;",
				"    }",
				"}",
			},
			wantID: "nftables",
		},
		{
			name:     "openvpn in server.conf",
			filename: "server.conf",
			lines: []string{
				"port 1194",
				"proto udp",
				"dev tun",
				"ca ca.crt",
				"cert server.crt",
				"tls-crypt ta.key",
				"server 10.8.0.0 255.255.255.0",
			},
			wantID: "openvpn",
		},
		{
			name:     "wireguard in custom file",
			filename: "custom",
			lines: []string{
				"[Interface]",
				"PrivateKey = ABCDEF==",
				"ListenPort = 51820",
				"[Peer]",
				"PublicKey = XYZ123==",
				"AllowedIPs = 10.0.0.2/32",
			},
			wantID: "wireguard",
		},
		{
			name:     "bind9 in config file",
			filename: "config",
			lines: []string{
				"options {",
				"    directory \"/var/cache/bind\";",
				"    recursion yes;",
				"    allow-query { any; };",
				"};",
				"zone \"example.com\" {",
				"    type master;",
				"    file \"/etc/bind/db.example.com\";",
				"};",
			},
			wantID: "bind9",
		},
		{
			name:     "postfix in backup file",
			filename: "backup",
			lines: []string{
				"myhostname = mail.example.com",
				"mydestination = $myhostname, localhost",
				"mynetworks = 127.0.0.0/8",
				"inet_interfaces = all",
			},
			wantID: "postfix",
		},
		{
			name:     "dovecot in temp file",
			filename: "tmp_dovecot",
			lines: []string{
				"protocols = imap lmtp",
				"mail_location = maildir:~/Maildir",
				"passdb {",
				"  driver = pam",
				"}",
			},
			wantID: "dovecot",
		},
		{
			name:     "ldif in export file",
			filename: "export.txt",
			lines: []string{
				"dn: cn=admin,dc=example,dc=com",
				"objectClass: simpleSecurityObject",
				"objectClass: organizationalRole",
				"cn: admin",
			},
			wantID: "ldif",
		},
		{
			name:     "nginx in site config",
			filename: "site",
			lines: []string{
				"server {",
				"    listen 80;",
				"    server_name example.com;",
				"    location / {",
				"        proxy_pass http://127.0.0.1:8080;",
				"    }",
				"}",
			},
			wantID: "nginx",
		},
		{
			name:     "plain text returns nil",
			filename: "notes.txt",
			lines: []string{
				"Just a random note",
				"Remember to check backups tomorrow",
			},
			wantID: "",
		},
		{
			name:     "haproxy in arbitrary file",
			filename: "proxy_cfg",
			lines: []string{
				"global",
				"    daemon",
				"defaults",
				"    timeout connect 5000ms",
				"frontend https_front",
				"    default_backend web_servers",
			},
			wantID: "haproxy",
		},
		{
			name:     "ifupdown interfaces",
			filename: "net_backup",
			lines: []string{
				"auto ens18",
				"iface ens18 inet static",
				"    address 172.20.0.12/24",
				"    gateway 200.200.200.1",
				"    dns-nameservers 8.8.8.8",
			},
			wantID: "ifupdown",
		},
		{
			name:     "openssl cnf",
			filename: "ca_custom",
			lines: []string{
				"[req]",
				"distinguished_name = dn",
				"x509_extensions = v3_ca",
				"[v3_ca]",
				"basicConstraints = critical, CA:TRUE",
			},
			wantID: "openssl",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, score := DefaultRegistry.Detect(tc.filename, tc.lines)
			if tc.wantID == "" {
				assert.Nil(t, p)
				assert.Equal(t, 0, score)
			} else {
				require.NotNil(t, p, "expected profile %s, got nil", tc.wantID)
				assert.Equal(t, tc.wantID, p.ID)
			}
		})
	}
}

func TestBufferStateTransitions(t *testing.T) {
	state := NewBufferState()
	assert.Equal(t, ModeAuto, state.Mode)
	assert.False(t, state.ManualOverride)

	// Auto detection works in Auto mode
	applied := state.ApplyAutoDetection("nginx")
	assert.True(t, applied)
	assert.Equal(t, "nginx", state.EffectiveProfileID())

	// Manual selection overrides auto detection
	state.SetManual("nftables")
	assert.Equal(t, ModeManual, state.Mode)
	assert.True(t, state.ManualOverride)
	assert.Equal(t, "nftables", state.EffectiveProfileID())

	// Subsequent auto detection must not override manual selection
	applied = state.ApplyAutoDetection("yaml")
	assert.False(t, applied)
	assert.Equal(t, "nftables", state.EffectiveProfileID())
	assert.Equal(t, "yaml", state.DetectedID)

	// Plain mode disables config intelligence
	state.SetPlain()
	assert.Equal(t, ModePlain, state.Mode)
	assert.Equal(t, PlainProfileID, state.EffectiveProfileID())
	applied = state.ApplyAutoDetection("bind9")
	assert.False(t, applied)
	assert.Equal(t, PlainProfileID, state.EffectiveProfileID())

	// Switching back to Auto restores auto detection
	state.SetAuto("bind9")
	assert.Equal(t, ModeAuto, state.Mode)
	assert.False(t, state.ManualOverride)
	assert.Equal(t, "bind9", state.EffectiveProfileID())
}
