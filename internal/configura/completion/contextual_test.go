package completion

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/micro-editor/micro/v2/internal/configura/intelligence"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func completeLabels(profileID string, lines []string, lineNum, col int) []string {
	ctx := BuildContext(lines, lineNum, col, profileID)
	opts := DefaultOptions()
	opts.MinPrefix = 0
	res := DefaultEngine.Complete(ctx, opts)
	out := make([]string, len(res.Items))
	for i, it := range res.Items {
		out[i] = it.Label
	}
	return out
}

func TestNftablesDeepContextualCompletion(t *testing.T) {
	t.Run("table family after table keyword", func(t *testing.T) {
		lines := []string{"table "}
		labels := completeLabels("nftables", lines, 0, len(lines[0]))
		assert.Subset(t, labels, []string{"inet", "ip", "ip6", "arp", "bridge", "netdev"})
	})

	t.Run("next-line brace style and incomplete table-level type recovery", func(t *testing.T) {
		lines := []string{
			"flush ruleset",
			"table ip nat",
			"{",
			"  type ",
			"}",
		}
		labels := completeLabels("nftables", lines, 3, len(lines[3]))
		assert.Subset(t, labels, []string{"filter", "nat", "route"})

		lines2 := []string{
			"table ip nat",
			"{",
			"  chain prerouting",
			"  {",
			"    type nat hook ",
			"  }",
			"}",
		}
		hooks := completeLabels("nftables", lines2, 4, len(lines2[4]))
		assert.Subset(t, hooks, []string{"prerouting", "postrouting"})
		assert.NotContains(t, hooks, "forward")
	})

	t.Run("single-line nested table and chain type", func(t *testing.T) {
		lines := []string{"table inet filter { chain input { type "}
		labels := completeLabels("nftables", lines, 0, len(lines[0]))
		assert.Subset(t, labels, []string{"filter", "nat", "route"})
	})

	t.Run("netdev family restricts chain type and hooks", func(t *testing.T) {
		lines := []string{
			"table netdev ingress_filter {",
			"  chain main {",
			"    type ",
		}
		types := completeLabels("nftables", lines, 2, len(lines[2]))
		assert.Equal(t, []string{"filter"}, types)

		lines[2] = "    type filter hook "
		hooks := completeLabels("nftables", lines, 2, len(lines[2]))
		assert.Subset(t, hooks, []string{"ingress", "egress"})
		assert.NotContains(t, hooks, "prerouting")
	})

	t.Run("nat chain restricts hooks and prioritizes dstnat/srcnat", func(t *testing.T) {
		lines := []string{
			"table ip nat {",
			"  chain prerouting {",
			"    type nat hook ",
		}
		hooks := completeLabels("nftables", lines, 2, len(lines[2]))
		assert.Subset(t, hooks, []string{"prerouting", "postrouting", "input", "output"})
		assert.NotContains(t, hooks, "forward")
		assert.NotContains(t, hooks, "ingress")

		lines[2] = "    type nat hook prerouting priority "
		prios := completeLabels("nftables", lines, 2, len(lines[2]))
		require.NotEmpty(t, prios)
		assert.Equal(t, "dstnat", prios[0])
	})

	t.Run("policy values after policy keyword", func(t *testing.T) {
		lines := []string{
			"table inet filter {",
			"  chain input {",
			"    type filter hook input priority filter; policy ",
		}
		labels := completeLabels("nftables", lines, 2, len(lines[2]))
		assert.Subset(t, labels, []string{"accept", "drop"})
	})

	t.Run("ct state single and comma-separated values", func(t *testing.T) {
		lines := []string{
			"table inet filter {",
			"  chain input {",
			"    ct state ",
		}
		labels := completeLabels("nftables", lines, 2, len(lines[2]))
		assert.Subset(t, labels, []string{"established", "related", "new", "invalid", "untracked"})

		lines[2] = "    ct state established,"
		labels2 := completeLabels("nftables", lines, 2, len(lines[2]))
		assert.Subset(t, labels2, []string{"related", "new"})
	})

	t.Run("protocol, set, reject, log, and quota expressions", func(t *testing.T) {
		base := []string{"table inet filter {", "  chain input {", ""}
		cases := []struct {
			stmt string
			want []string
		}{
			{"    ip ", []string{"saddr", "daddr", "protocol"}},
			{"    tcp ", []string{"dport", "sport", "flags"}},
			{"    udp ", []string{"dport", "sport"}},
			{"    meta ", []string{"l4proto", "iifname", "oifname"}},
			{"    limit ", []string{"rate", "burst"}},
			{"    reject ", []string{"with"}},
			{"    reject with ", []string{"icmpx type port-unreachable", "tcp reset"}},
			{"    log ", []string{"prefix", "level"}},
			{"    quota ", []string{"over", "until"}},
		}
		for _, tc := range cases {
			base[2] = tc.stmt
			labels := completeLabels("nftables", base, 2, len(tc.stmt))
			assert.Subset(t, labels, tc.want, tc.stmt)
		}

		setLines := []string{"table inet filter {", "  set blocked {", "    flags "}
		assert.Subset(t, completeLabels("nftables", setLines, 2, len(setLines[2])), []string{"interval", "timeout", "dynamic"})
	})
}

func TestPriorityProfilersContextualAndValues(t *testing.T) {
	cases := []struct {
		profile string
		lines   []string
		want    []string
	}{
		{"nginx", []string{"http {", "  server {", "    location / {", "      proxy_http_version "}, []string{"1.1", "1.0"}},
		{"wireguard", []string{"[Interface]", "Table = "}, []string{"auto", "off"}},
		{"wireguard", []string{"[Interface]", "SaveConfig = "}, []string{"false", "true"}},
		{"wireguard", []string{"[Peer]", "PersistentKeepalive = "}, []string{"25"}},
		{"openvpn", []string{"dev "}, []string{"tun", "tap"}},
		{"openvpn", []string{"proto "}, []string{"udp", "tcp"}},
		{"bind9", []string{"options {", "  recursion "}, []string{"yes", "no"}},
		{"bind9", []string{"zone \"example.com\" {", "  type "}, []string{"primary", "secondary"}},
		{"unbound", []string{"server:", "  do-ip4: "}, []string{"yes", "no"}},
		{"postfix", []string{"smtpd_tls_security_level = "}, []string{"may", "encrypt", "dane"}},
		{"postfix", []string{"smtpd_sasl_type = "}, []string{"dovecot", "cyrus"}},
		{"dovecot", []string{"ssl = "}, []string{"yes", "no", "required"}},
		{"ldif", []string{"dn: cn=a,dc=b", "changetype: "}, []string{"add", "modify", "delete"}},
		{"haproxy", []string{"frontend web", "  mode "}, []string{"http", "tcp"}},
		{"haproxy", []string{"backend app", "  balance "}, []string{"roundrobin", "leastconn"}},
	}
	for _, tc := range cases {
		t.Run(tc.profile, func(t *testing.T) {
			ln := len(tc.lines) - 1
			labels := completeLabels(tc.profile, tc.lines, ln, len(tc.lines[ln]))
			assert.Subset(t, labels, tc.want)
		})
	}
}

func TestVersionGatedCompletionAndComments(t *testing.T) {
	// OpenVPN 2.6 hides removed comp-lzo; 2.4 hides data-ciphers.
	intelligence.DefaultCatalog.SetTargetVersion("openvpn", "2.6")
	labels26 := completeLabels("openvpn", []string{""}, 0, 0)
	assert.Contains(t, labels26, "data-ciphers")
	assert.NotContains(t, labels26, "comp-lzo")

	intelligence.DefaultCatalog.SetTargetVersion("openvpn", "2.4")
	labels24 := completeLabels("openvpn", []string{""}, 0, 0)
	assert.Contains(t, labels24, "comp-lzo")
	assert.NotContains(t, labels24, "data-ciphers")
	intelligence.DefaultCatalog.SetTargetVersion("openvpn", "")

	// Comments should not trigger directive/value suggestions in KnowledgeProvider or WireGuard.
	assert.Empty(t, completeLabels("dovecot", []string{"# ssl = "}, 0, 8))
	assert.Empty(t, completeLabels("wireguard", []string{"[Interface]", "# Table = "}, 1, 10))
}

func TestLargeDocumentCompletionLatency(t *testing.T) {
	lines := make([]string, 10000)
	lines[0] = "table inet filter {"
	lines[1] = "  chain input {"
	for i := 2; i < 9998; i++ {
		lines[i] = fmt.Sprintf("    tcp dport %d accept", 10000+i)
	}
	lines[9998] = "    ct state "
	lines[9999] = "  }"

	start := time.Now()
	labels := completeLabels("nftables", lines, 9998, len(lines[9998]))
	elapsed := time.Since(start)

	assert.Subset(t, labels, []string{"established", "related", "new"})
	assert.True(t, elapsed < 50*time.Millisecond, "10k-line completion must stay fast and non-blocking (took %v)", elapsed)
	_ = strings.Builder{}
}
