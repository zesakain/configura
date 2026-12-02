package action

import (
	"testing"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/configura/theme"
	"github.com/micro-editor/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThemeEditorLivePreviewAndRevert(t *testing.T) {
	_, err := theme.DefaultRegistry.SetActive("cyberpunk-neon")
	require.NoError(t, err)

	buf := buffer.NewBufferFromString("server {}\n", "site.nginx", buffer.BTDefault)
	bp := NewBufPaneFromBuf(buf, nil)

	te := &ThemeEditorState{boldEnabled: true, italicEnable: true}
	te.Open(bp)
	require.True(t, te.Active)
	assert.Equal(t, "cyberpunk-neon", te.prevThemeID)

	// Move down to preview tokyo-night
	te.HandleEvent(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone, ""))
	assert.Equal(t, "tokyo-night", theme.DefaultRegistry.Active().ID)

	// Esc reverts back to cyberpunk-neon
	te.HandleEvent(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone, ""))
	assert.False(t, te.Active)
	assert.Equal(t, "cyberpunk-neon", theme.DefaultRegistry.Active().ID)
}
