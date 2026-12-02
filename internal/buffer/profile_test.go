package buffer

import (
	"testing"

	"github.com/micro-editor/micro/v2/internal/configura/profile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBufferIndependentProfiles(t *testing.T) {
	b1 := NewBufferFromString("flush ruleset\ntable inet filter {\n  chain input {\n    type filter hook input priority 0; policy drop;\n  }\n}\n", "rules", BTDefault)
	b2 := NewBufferFromString("myhostname = mail.example.com\nmydestination = localhost\n", "backup", BTDefault)

	assert.Equal(t, profile.ModeAuto, b1.EnsureProfileState().Mode)
	assert.Equal(t, "nftables", b1.EnsureProfileState().EffectiveProfileID())
	assert.Equal(t, "auto:nftables", b1.ProfileDisplay())

	assert.Equal(t, profile.ModeAuto, b2.EnsureProfileState().Mode)
	assert.Equal(t, "postfix", b2.EnsureProfileState().EffectiveProfileID())

	// Manual override on b1 must not affect b2
	require.NoError(t, b1.SetProfile("bind9"))
	assert.Equal(t, profile.ModeManual, b1.EnsureProfileState().Mode)
	assert.Equal(t, "bind9", b1.EnsureProfileState().EffectiveProfileID())
	assert.Equal(t, "bind9", b1.ProfileDisplay())

	assert.Equal(t, profile.ModeAuto, b2.EnsureProfileState().Mode)
	assert.Equal(t, "postfix", b2.EnsureProfileState().EffectiveProfileID())

	// Plain mode on b1
	require.NoError(t, b1.SetProfile("plain"))
	assert.Equal(t, profile.ModePlain, b1.EnsureProfileState().Mode)
	assert.Equal(t, "plain", b1.ProfileDisplay())
	assert.Nil(t, b1.ActiveProfile())

	// Unknown profile returns error
	err := b1.SetProfile("nonexistent-profile")
	assert.Error(t, err)

	// Switch back to auto
	require.NoError(t, b1.SetProfile("auto"))
	assert.Equal(t, profile.ModeAuto, b1.EnsureProfileState().Mode)
	assert.Equal(t, "nftables", b1.EnsureProfileState().EffectiveProfileID())
}
