package explorer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExplorerOperations(t *testing.T) {
	tmp := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(tmp, "network"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "network", "rules"), []byte("flush ruleset\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "main.cf"), []byte("myhostname = localhost\n"), 0o644))

	tree := NewTree(tmp)
	nodes := tree.VisibleNodes()
	require.Len(t, nodes, 2)
	// Directories sorted first
	assert.True(t, nodes[0].IsDir)
	assert.Equal(t, "network", nodes[0].Name)
	assert.Equal(t, "main.cf", nodes[1].Name)

	// Expand directory
	require.NoError(t, tree.ToggleExpand(0))
	nodes = tree.VisibleNodes()
	require.Len(t, nodes, 3)
	assert.Equal(t, "rules", nodes[1].Name)

	// Create file without overwriting
	created, err := tree.CreateFile(tmp, "nginx.conf")
	require.NoError(t, err)
	assert.FileExists(t, created)
	_, err = tree.CreateFile(tmp, "nginx.conf")
	assert.Error(t, err)

	// Filter
	tree.Filter = "rules"
	filtered := tree.VisibleNodes()
	require.Len(t, filtered, 1)
	assert.Equal(t, "rules", filtered[0].Name)
	tree.Filter = ""

	// Rename
	nodes = tree.VisibleNodes()
	var mainIdx int
	for i, n := range nodes {
		if n.Name == "main.cf" {
			mainIdx = i
		}
	}
	renamed, err := tree.Rename(mainIdx, "postfix.cf")
	require.NoError(t, err)
	assert.FileExists(t, renamed)

	// Delete
	nodes = tree.VisibleNodes()
	for i, n := range nodes {
		if n.Name == "postfix.cf" {
			require.NoError(t, tree.Delete(i))
			break
		}
	}
	_, statErr := os.Stat(renamed)
	assert.True(t, os.IsNotExist(statErr))
}
