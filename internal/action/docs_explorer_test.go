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

func TestDocsExplorerBrowseAndPreview(t *testing.T) {
	tmp := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(tmp, "nginx", "examples"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "nginx", "examples", "nginx.conf"), []byte("server {\n  listen 80;\n}\n"), 0o644))

	cat := docs.NewCatalog(docs.Config{Roots: []string{tmp}, MaxFileBytes: 1024 * 1024, MaxDepth: 4, MaxEntries: 100})
	require.NoError(t, cat.Refresh(context.Background()))

	de := NewDocsExplorerState(cat)
	de.initialized = true

	buf := buffer.NewBufferFromString("server {\n}\n", "site.nginx", buffer.BTDefault)
	bp := NewBufPaneFromBuf(buf, nil)
	de.Open(bp, "nginx")
	require.True(t, de.Active)
	require.Len(t, de.pkgs, 1)
	assert.Equal(t, "nginx", de.pkgs[0].Name)

	// Drill into package with Enter
	de.HandleEvent(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone, ""))
	assert.True(t, de.inPkg)
	assert.Contains(t, de.previewTitle, "nginx.conf")
	assert.NotEmpty(t, de.previewLines)

	// Esc backs out, second Esc closes
	de.HandleEvent(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone, ""))
	assert.False(t, de.inPkg)
	assert.True(t, de.Active)

	de.HandleEvent(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone, ""))
	assert.False(t, de.Active)
}
