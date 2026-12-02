package correction

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckTokenAndSafety(t *testing.T) {
	// Typo detected
	c, ok := CheckToken("nftables", "accpet", 0, 8, 14)
	require.True(t, ok)
	assert.Equal(t, "accept", c.Replacement)
	assert.True(t, ShouldAutoApply(ModeSmartAuto, c))
	assert.False(t, ShouldAutoApply(ModeSuggest, c))
	assert.False(t, ShouldAutoApply(ModeOff, c))

	// Valid keyword is not flagged
	_, ok = CheckToken("nftables", "accept", 0, 8, 14)
	assert.False(t, ok)

	// IP addresses, paths, and numbers are never corrected
	_, ok = CheckToken("nftables", "192.168.1.1", 0, 0, 11)
	assert.False(t, ok)

	_, ok = CheckToken("nginx", "/etc/nginx/conf", 0, 0, 15)
	assert.False(t, ok)

	// WireGuard casing mismatch
	c, ok = CheckToken("wireguard", "privatekey", 1, 0, 10)
	require.True(t, ok)
	assert.Equal(t, "PrivateKey", c.Replacement)
}
