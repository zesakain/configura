package action

import (
	"testing"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/config"
	"github.com/micro-editor/micro/v2/internal/configura/profile"
	ulua "github.com/micro-editor/micro/v2/internal/lua"
	"github.com/micro-editor/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	lua "github.com/yuin/gopher-lua"
)

func init() {
	ulua.L = lua.NewState()
	config.InitRuntimeFiles(false)
	config.InitGlobalSettings()
	config.GlobalSettings["backup"] = false
	config.GlobalSettings["fastdirty"] = true
}

func TestProfileSelectorFilterNavigateSelect(t *testing.T) {
	buf := buffer.NewBufferFromString("just some text\n", "config", buffer.BTDefault)
	bp := NewBufPaneFromBuf(buf, nil)

	ps := &ProfileSelectorState{}
	ps.Open(bp)
	require.True(t, ps.Active)
	require.NotEmpty(t, ps.entries)

	// Type "nft" to filter to nftables
	for _, r := range "nft" {
		ps.HandleEvent(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone, ""))
	}
	assert.Equal(t, "nft", ps.query)
	require.GreaterOrEqual(t, ps.selected, 0)
	assert.Equal(t, "nftables", ps.entries[ps.selected].id)

	// Press Enter to select nftables
	ps.HandleEvent(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone, ""))
	assert.False(t, ps.Active)
	assert.Equal(t, profile.ModeManual, buf.EnsureProfileState().Mode)
	assert.Equal(t, "nftables", buf.EnsureProfileState().EffectiveProfileID())

	// Reopen and press Esc to cancel without changing profile
	ps.Open(bp)
	assert.True(t, ps.Active)
	ps.HandleEvent(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone, ""))
	ps.HandleEvent(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone, ""))
	assert.False(t, ps.Active)
	assert.Equal(t, "nftables", buf.EnsureProfileState().EffectiveProfileID())
}
