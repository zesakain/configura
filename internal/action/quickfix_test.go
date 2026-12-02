package action

import (
	"testing"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQuickFixAndDiagnosticsIntegration(t *testing.T) {
	content := "table inet filter {\n    chain input {\n        accpet\n    }\n}\n"
	buf := buffer.NewBufferFromString(content, "rules_qf", buffer.BTDefault)
	buf.GetActiveCursor().GotoLoc(buffer.Loc{X: 14, Y: 2})
	bp := NewBufPaneFromBuf(buf, nil)

	diags := buf.Diagnostics()
	require.NotEmpty(t, diags)

	qf := &QuickFixPopupState{}
	require.True(t, qf.Open(bp))
	require.True(t, qf.Active)
	assert.Contains(t, qf.options[0].title, "accept")

	// Apply quick fix with Enter
	consumed := qf.HandleEvent(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone, ""))
	assert.True(t, consumed)
	assert.False(t, qf.Active)
	assert.Contains(t, string(buf.LineBytes(2)), "accept")
}
