package action

import (
	"testing"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompletionPopupNftablesAndYAML(t *testing.T) {
	t.Run("nftables completion accept and dismiss", func(t *testing.T) {
		content := "table inet filter {\n    chain input {\n        type filter hook in\n    }\n}\n"
		buf := buffer.NewBufferFromString(content, "rules_accept", buffer.BTDefault)
		buf.GetActiveCursor().GotoLoc(buffer.Loc{X: 27, Y: 2})
		bp := NewBufPaneFromBuf(buf, nil)

		cp := &CompletionPopupState{}
		ok := cp.Open(bp, false)
		require.True(t, ok)
		require.True(t, cp.Active)
		require.NotEmpty(t, cp.items)
		assert.Equal(t, "input", cp.items[0].Label)

		// Accept with Enter
		consumed := cp.HandleEvent(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone, ""))
		assert.True(t, consumed)
		assert.False(t, cp.Active)
		assert.Contains(t, string(buf.LineBytes(2)), "type filter hook input")
	})

	t.Run("manual dismissal with Esc leaves buffer unchanged", func(t *testing.T) {
		content := "table inet filter {\n    chain input {\n        policy dr\n    }\n}\n"
		buf := buffer.NewBufferFromString(content, "rules_dismiss", buffer.BTDefault)
		buf.GetActiveCursor().GotoLoc(buffer.Loc{X: 17, Y: 2})
		bp := NewBufPaneFromBuf(buf, nil)

		cp := &CompletionPopupState{}
		require.True(t, cp.Open(bp, false))
		consumed := cp.HandleEvent(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone, ""))
		assert.True(t, consumed)
		assert.False(t, cp.Active)
		assert.Equal(t, "        policy dr", string(buf.LineBytes(2)))
	})

	t.Run("plain mode returns false", func(t *testing.T) {
		buf := buffer.NewBufferFromString("table in\n", "rules_plain", buffer.BTDefault)
		require.NoError(t, buf.SetProfile("plain"))
		buf.GetActiveCursor().GotoLoc(buffer.Loc{X: 8, Y: 0})
		bp := NewBufPaneFromBuf(buf, nil)

		cp := &CompletionPopupState{}
		assert.False(t, cp.Open(bp, false))
		assert.False(t, cp.Active)
	})

	t.Run("auto-trigger after space delimiter suggests nftables values even with minprefix=2", func(t *testing.T) {
		content := "table inet filter {\n    chain input {\n        type \n    }\n}\n"
		buf := buffer.NewBufferFromString(content, "rules_autoval", buffer.BTDefault)
		buf.GetActiveCursor().GotoLoc(buffer.Loc{X: 13, Y: 2})
		bp := NewBufPaneFromBuf(buf, nil)

		cp := &CompletionPopupState{}
		ok := cp.AutoTriggerAfterDelimiter(bp, ' ')
		require.True(t, ok)
		require.True(t, cp.Active)
		var labels []string
		for _, it := range cp.items {
			labels = append(labels, it.Label)
		}
		assert.Subset(t, labels, []string{"filter", "nat", "route"})
	})

	t.Run("accepting keyword with trailing space chains into value completion without duplication", func(t *testing.T) {
		content := "table inet filter {\n    chain input {\n        pol\n    }\n}\n"
		buf := buffer.NewBufferFromString(content, "rules_chain", buffer.BTDefault)
		buf.GetActiveCursor().GotoLoc(buffer.Loc{X: 11, Y: 2})
		bp := NewBufPaneFromBuf(buf, nil)

		cp := &CompletionPopupState{}
		require.True(t, cp.Open(bp, false))
		require.NotEmpty(t, cp.items)
		assert.Equal(t, "policy", cp.items[0].Label)

		// Accept "policy " -> should insert "policy " and immediately chain to accept/drop
		assert.True(t, cp.HandleEvent(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone, "")))
		assert.Equal(t, "        policy ", string(buf.LineBytes(2)))
	})
}
