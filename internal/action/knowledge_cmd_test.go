package action

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKnowledgeCommandHelpers(t *testing.T) {
	sources := formatKnowledgeSources()
	assert.Contains(t, sources, "wireguard")
	assert.Contains(t, sources, "terraform")
	assert.Contains(t, sources, "https://")

	verify := formatKnowledgeVerify()
	assert.Contains(t, verify, "Loaded packs: 26")
	assert.Contains(t, verify, "PASS")

	search := formatKnowledgeSearch("listen")
	assert.Contains(t, search, "nginx.listen")
	assert.Contains(t, search, "bind9.listen-on")

	inspectPack, ok := formatKnowledgeInspect("wireguard", "")
	require.True(t, ok)
	assert.Contains(t, inspectPack, "PersistentKeepalive")

	inspectDir, ok := formatKnowledgeInspect("openvpn", "comp-lzo")
	require.True(t, ok)
	assert.Contains(t, inspectDir, "Removed In: `2.6`")

	_, ok = formatKnowledgeInspect("nonexistent-software", "")
	assert.False(t, ok)
}
