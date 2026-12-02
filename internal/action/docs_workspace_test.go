package action

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/configura/docs"
	"github.com/micro-editor/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDocOutlinePopupNavigation(t *testing.T) {
	content := "# Introduction\nhello\n## Configuration\nserver {}\n"
	buf := buffer.NewBufferFromString(content, "DOC: nginx", buffer.BTHelp)
	bp := NewBufPaneFromBuf(buf, nil)

	op := &DocOutlinePopupState{}
	require.True(t, op.Open(bp))
	require.True(t, op.Active)
	require.Len(t, op.nodes, 2)

	// Move down to Configuration and jump
	op.HandleEvent(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone, ""))
	op.HandleEvent(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone, ""))
	assert.False(t, op.Active)
	assert.Equal(t, 2, buf.GetActiveCursor().Y)
}

func TestDocWorkspaceOpenBackForward(t *testing.T) {
	tmp := t.TempDir()
	p1 := filepath.Join(tmp, "nginx", "README.md")
	p2 := filepath.Join(tmp, "nftables", "README.md")
	require.NoError(t, os.MkdirAll(filepath.Dir(p1), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Dir(p2), 0o755))
	require.NoError(t, os.WriteFile(p1, []byte("# Nginx\n"), 0o644))
	require.NoError(t, os.WriteFile(p2, []byte("# Nftables\n"), 0o644))

	dw := &DocWorkspaceState{
		Manager:  docs.NewTabManager(),
		bufToCID: make(map[string]string),
	}
	e1 := docs.DocEntry{Package: "nginx", Title: "README.md", Path: p1, Format: docs.FormatMarkdown}
	e2 := docs.DocEntry{Package: "nftables", Title: "README.md", Path: p2, Format: docs.FormatMarkdown}

	txt1, err := docs.ReadEntry(context.Background(), e1, 1024*1024)
	require.NoError(t, err)
	m, dup := dw.Manager.Open(e1, txt1)
	assert.False(t, dup)
	dw.Manager.Navigate(m.CanonicalID, e2, "# Nftables\n")
	back, ok := dw.Manager.Back(m.CanonicalID)
	require.True(t, ok)
	assert.Equal(t, "nginx", back.Package)
}
