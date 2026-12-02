package completion

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func labelsOf(items []Item) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Label
	}
	return out
}

func TestNftablesContexts(t *testing.T) {
	opts := DefaultOptions()

	t.Run("top level", func(t *testing.T) {
		lines := []string{""}
		ctx := BuildContext(lines, 0, 0, "nftables")
		res := DefaultEngine.Complete(ctx, opts)
		labels := labelsOf(res.Items)
		assert.Contains(t, labels, "flush ruleset")
		assert.Contains(t, labels, "table")
	})

	t.Run("after table expects address family", func(t *testing.T) {
		lines := []string{"table in"}
		ctx := BuildContext(lines, 0, len(lines[0]), "nftables")
		res := DefaultEngine.Complete(ctx, opts)
		labels := labelsOf(res.Items)
		assert.Equal(t, []string{"inet"}, labels)
	})

	t.Run("inside table expects chain/set/map", func(t *testing.T) {
		lines := []string{
			"table inet filter {",
			"    ",
			"}",
		}
		ctx := BuildContext(lines, 1, 4, "nftables")
		res := DefaultEngine.Complete(ctx, opts)
		labels := labelsOf(res.Items)
		assert.Contains(t, labels, "chain")
		assert.Contains(t, labels, "set")
		assert.Contains(t, labels, "map")
		assert.NotContains(t, labels, "flush ruleset")
	})

	t.Run("inside chain expects chain properties and rules", func(t *testing.T) {
		lines := []string{
			"table inet filter {",
			"    chain input {",
			"        ",
			"    }",
			"}",
		}
		ctx := BuildContext(lines, 2, 8, "nftables")
		res := DefaultEngine.Complete(ctx, opts)
		labels := labelsOf(res.Items)
		assert.Contains(t, labels, "type")
		assert.Contains(t, labels, "hook")
		assert.Contains(t, labels, "policy")
		assert.Contains(t, labels, "ct")
		assert.Contains(t, labels, "accept")
		assert.Contains(t, labels, "drop")
	})

	t.Run("after type filter hook suggests hooks", func(t *testing.T) {
		lines := []string{
			"table inet filter {",
			"    chain input {",
			"        type filter hook in",
			"    }",
			"}",
		}
		ctx := BuildContext(lines, 2, len(lines[2]), "nftables")
		res := DefaultEngine.Complete(ctx, opts)
		labels := labelsOf(res.Items)
		assert.Contains(t, labels, "input")
		assert.Contains(t, labels, "ingress")
		assert.NotContains(t, labels, "drop")
	})

	t.Run("after policy suggests accept and drop", func(t *testing.T) {
		lines := []string{
			"table inet filter {",
			"    chain input {",
			"        type filter hook input priority 0; policy ",
			"    }",
			"}",
		}
		ctx := BuildContext(lines, 2, len(lines[2]), "nftables")
		res := DefaultEngine.Complete(ctx, opts)
		labels := labelsOf(res.Items)
		assert.ElementsMatch(t, []string{"drop", "accept"}, labels)
	})

	t.Run("ct state subexpression", func(t *testing.T) {
		lines := []string{
			"table inet filter {",
			"    chain input {",
			"        ct state est",
			"    }",
			"}",
		}
		ctx := BuildContext(lines, 2, len(lines[2]), "nftables")
		res := DefaultEngine.Complete(ctx, opts)
		labels := labelsOf(res.Items)
		assert.Equal(t, []string{"established"}, labels)
	})
}

func TestYAMLContextsAndSchema(t *testing.T) {
	opts := DefaultOptions()

	schema := &YAMLSchema{
		Name: "netplan-like",
		Root: map[string]*YAMLSchemaNode{
			"network": {
				Key:         "network",
				Type:        "map",
				Description: "Network configuration root",
				Children: map[string]*YAMLSchemaNode{
					"version": {
						Key:         "version",
						Type:        "int",
						Description: "Schema version",
						Enum:        []string{"2"},
					},
					"renderer": {
						Key:         "renderer",
						Type:        "string",
						Description: "Network backend renderer",
						Enum:        []string{"networkd", "NetworkManager"},
					},
				},
			},
		},
	}

	eng := NewEngine()
	eng.Register("yaml", NewYAMLProvider(schema))

	t.Run("schema key completion under indented parent", func(t *testing.T) {
		lines := []string{
			"network:",
			"  version: 2",
			"  ren",
		}
		ctx := BuildContext(lines, 2, len(lines[2]), "yaml")
		res := eng.Complete(ctx, opts)
		labels := labelsOf(res.Items)
		assert.Contains(t, labels, "renderer")
		assert.NotContains(t, labels, "version") // already present
	})

	t.Run("schema value enum completion", func(t *testing.T) {
		lines := []string{
			"network:",
			"  renderer: net",
		}
		ctx := BuildContext(lines, 1, len(lines[1]), "yaml")
		res := eng.Complete(ctx, opts)
		labels := labelsOf(res.Items)
		assert.Contains(t, labels, "networkd")
		assert.Contains(t, labels, "NetworkManager")
	})

	t.Run("generic yaml without schema suggests sibling keys in list", func(t *testing.T) {
		lines := []string{
			"servers:",
			"  - host: 10.0.0.1",
			"    port: 8080",
			"  - ",
		}
		ctx := BuildContext(lines, 3, len(lines[3]), "yaml")
		res := DefaultEngine.Complete(ctx, opts)
		labels := labelsOf(res.Items)
		assert.Contains(t, labels, "host")
		assert.Contains(t, labels, "port")
	})

	t.Run("generic yaml value completion", func(t *testing.T) {
		lines := []string{
			"enabled: tr",
		}
		ctx := BuildContext(lines, 0, len(lines[0]), "yaml")
		res := DefaultEngine.Complete(ctx, opts)
		labels := labelsOf(res.Items)
		assert.Contains(t, labels, "true")
	})

	t.Run("duplicate key diagnostic", func(t *testing.T) {
		lines := []string{
			"a: 1",
			"a: 2",
		}
		ctx := BuildContext(lines, 1, 0, "yaml")
		res := DefaultEngine.Complete(ctx, opts)
		require.NotEmpty(t, res.Diagnostics)
		assert.Contains(t, res.Diagnostics[0], "duplicate YAML key")
	})
}

func TestEngineEdgeCasesAndRanking(t *testing.T) {
	opts := DefaultOptions()

	// Plain mode returns empty
	ctxPlain := BuildContext([]string{"tab"}, 0, 3, "plain")
	assert.Empty(t, DefaultEngine.Complete(ctxPlain, opts).Items)

	// Unknown provider returns empty gracefully
	ctxUnknown := BuildContext([]string{"tab"}, 0, 3, "does-not-exist")
	assert.Empty(t, DefaultEngine.Complete(ctxUnknown, opts).Items)

	// Fuzzy matching vs strict prefix matching
	ctxFuzzy := BuildContext([]string{"flr"}, 0, 3, "nftables")
	fuzzyRes := DefaultEngine.Complete(ctxFuzzy, opts)
	assert.Contains(t, labelsOf(fuzzyRes.Items), "flush ruleset")

	noFuzzyOpts := opts
	noFuzzyOpts.Fuzzy = false
	noFuzzyRes := DefaultEngine.Complete(ctxFuzzy, noFuzzyOpts)
	assert.Empty(t, noFuzzyRes.Items)
}

func TestNginxWireGuardJSONTOMLProviders(t *testing.T) {
	opts := DefaultOptions()

	t.Run("nginx location context suggests proxy_pass", func(t *testing.T) {
		lines := []string{
			"server {",
			"    listen 80;",
			"    location / {",
			"        proxy_p",
			"    }",
			"}",
		}
		ctx := BuildContext(lines, 3, len(lines[3]), "nginx")
		res := DefaultEngine.Complete(ctx, opts)
		labels := labelsOf(res.Items)
		assert.Contains(t, labels, "proxy_pass")
		assert.Contains(t, labels, "proxy_protocol")
		assert.NotContains(t, labels, "worker_processes")
	})

	t.Run("wireguard section-aware fields", func(t *testing.T) {
		lines := []string{
			"[Interface]",
			"PrivateKey = abc",
			"[Peer]",
			"Allow",
		}
		ctx := BuildContext(lines, 3, len(lines[3]), "wireguard")
		res := DefaultEngine.Complete(ctx, opts)
		labels := labelsOf(res.Items)
		assert.Contains(t, labels, "AllowedIPs")
		assert.NotContains(t, labels, "ListenPort")
	})

	t.Run("json value completion", func(t *testing.T) {
		lines := []string{`{"enabled": tr`}
		ctx := BuildContext(lines, 0, len(lines[0]), "json")
		res := DefaultEngine.Complete(ctx, opts)
		assert.Contains(t, labelsOf(res.Items), "true")
	})

	t.Run("toml value completion", func(t *testing.T) {
		lines := []string{`enabled = fa`}
		ctx := BuildContext(lines, 0, len(lines[0]), "toml")
		res := DefaultEngine.Complete(ctx, opts)
		assert.Contains(t, labelsOf(res.Items), "false")
	})
}

func TestAll16BuiltinsHaveCompletion(t *testing.T) {
	opts := DefaultOptions()

	cases := []struct {
		profileID string
		line      string
		wantLabel string
	}{
		{"nftables", "tab", "table"},
		{"iptables", "--dp", "--dport"},
		{"openvpn", "tls-cr", "tls-crypt"},
		{"wireguard", "[Int", "[Interface]"},
		{"bind9", "allow-q", "allow-query"},
		{"unbound", "qname", "qname-minimisation:"},
		{"postfix", "myhost", "myhostname"},
		{"dovecot", "mail_loc", "mail_location"},
		{"openldap", "dn", "dn:"},
		{"openldap", "olcSuf", "olcSuffix:"},
		{"ldif", "dn", "dn:"},
		{"ldif", "objectC", "objectClass:"},
		{"nginx", "work", "worker_processes"},
		{"apache", "ServerN", "ServerName"},
		{"yaml", "enab: tr", "true"},
		{"json", `{"a": tr`, "true"},
		{"toml", "a = tr", "true"},
		{"ini", "a = tr", "true"},
		{"haproxy", "defau", "defaults"},
		{"ifupdown", "dns-n", "dns-nameservers"},
		{"sysctl", "net.ipv4", "net.ipv4.ip_forward"},
		{"openssl", "subjectA", "subjectAltName"},
		{"roundcube", "imap", "$config['imap_host']"},
		{"openssh", "PermitR", "PermitRootLogin"},
		{"systemd", "ExecS", "ExecStart"},
	}

	for _, tc := range cases {
		t.Run(tc.profileID+"_"+tc.line, func(t *testing.T) {
			ctx := BuildContext([]string{tc.line}, 0, len(tc.line), tc.profileID)
			res := DefaultEngine.Complete(ctx, opts)
			assert.Contains(t, labelsOf(res.Items), tc.wantLabel)
		})
	}
}
