package intelligence

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAll15FirstClassPacksLoaded(t *testing.T) {
	expected := []string{
		"nginx", "nftables", "openssh", "systemd", "haproxy",
		"wireguard", "bind9", "unbound", "openvpn", "iptables",
		"docker-compose", "networkmanager", "postgresql", "ansible", "terraform",
		"openldap", "ldif", "postfix", "dovecot", "sieve",
		"roundcube", "rspamd", "opendkim", "opendmarc", "sogo", "stalwart",
		"strongswan", "libreswan", "ocserv", "softether", "xl2tpd",
		"headscale", "zerotier", "nebula", "netbird", "tinc",
	}
	for _, id := range expected {
		sk, ok := DefaultCatalog.Get(id)
		require.True(t, ok, "expected pack %q to be loaded", id)
		assert.NotEmpty(t, sk.Name, id)
		assert.NotEmpty(t, sk.Provenance.Source, id)
		assert.True(t, strings.HasPrefix(sk.Provenance.URL, "http"), "pack %q provenance URL should be http(s)", id)
		assert.NotEmpty(t, sk.Directives, id)
		assert.NotEmpty(t, sk.Snippets, id)
	}
}

func TestVersionComparisonAndAvailability(t *testing.T) {
	assert.Equal(t, -1, CompareVersions("2.4", "2.6"))
	assert.Equal(t, 0, CompareVersions("1.24+", "1.24"))
	assert.Equal(t, 1, CompareVersions("9.20.1", "9.18.0"))

	ovpn, ok := DefaultCatalog.Get("openvpn")
	require.True(t, ok)

	compLzo, ok := DefaultCatalog.LookupDirective("openvpn", "comp-lzo")
	require.True(t, ok)
	avail26, dep26, _ := DirectiveAvailability(compLzo, "2.6")
	assert.False(t, avail26)
	assert.True(t, dep26)

	avail25, dep25, _ := DirectiveAvailability(compLzo, "2.5")
	assert.True(t, avail25)
	assert.True(t, dep25)

	dataCiphers, ok := DefaultCatalog.LookupDirective("openvpn", "data-ciphers")
	require.True(t, ok)
	avail24, _, _ := DirectiveAvailability(dataCiphers, "2.4")
	assert.False(t, avail24)
	avail26dc, dep26dc, _ := DirectiveAvailability(dataCiphers, "2.6")
	assert.True(t, avail26dc)
	assert.False(t, dep26dc)

	_ = ovpn
}

func TestAnalyzeKnowledgeFixtures(t *testing.T) {
	// OpenVPN 2.6: comp-lzo should trigger an error (removed in 2.6)
	ovpn, _ := DefaultCatalog.Get("openvpn")
	diags := AnalyzeKnowledge(ovpn, []string{
		"port 1194",
		"proto udp",
		"dev tun",
		"comp-lzo yes",
	}, "2.6")
	require.Len(t, diags, 1)
	assert.Equal(t, "error", diags[0].Severity)
	assert.Equal(t, 3, diags[0].Line)
	assert.Contains(t, diags[0].Message, "removed in 2.6")

	// OpenVPN 2.5: comp-lzo should trigger a deprecation warning
	diags25 := AnalyzeKnowledge(ovpn, []string{"comp-lzo yes"}, "2.5")
	require.Len(t, diags25, 1)
	assert.Equal(t, "warning", diags25[0].Severity)

	// Docker Compose v2: top-level version should trigger deprecation warning
	compose, _ := DefaultCatalog.Get("docker-compose")
	cDiags := AnalyzeKnowledge(compose, []string{
		"version: '3.8'",
		"services:",
		"  web:",
		"    image: nginx:1.27",
	}, "2.24")
	require.Len(t, cDiags, 1)
	assert.Equal(t, "warning", cDiags[0].Severity)
	assert.Equal(t, 0, cDiags[0].Line)

	// Valid WireGuard fixture produces 0 version/deprecation diagnostics
	wg, _ := DefaultCatalog.Get("wireguard")
	wgDiags := AnalyzeKnowledge(wg, []string{
		"[Interface]",
		"PrivateKey = AAAA",
		"Address = 10.0.0.1/24",
		"[Peer]",
		"PublicKey = BBBB",
		"AllowedIPs = 10.0.0.2/32",
	}, "")
	assert.Empty(t, wgDiags)
}

func TestTargetVersionOverride(t *testing.T) {
	DefaultCatalog.SetTargetVersion("openvpn", "2.4")
	defer DefaultCatalog.SetTargetVersion("openvpn", "")
	assert.Equal(t, "2.4", DefaultCatalog.TargetVersion("openvpn"))
}
