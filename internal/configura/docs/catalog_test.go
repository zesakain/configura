package docs

import (
	"compress/gzip"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCatalogDiscoveryAndSafety(t *testing.T) {
	tmp := t.TempDir()
	docRoot := filepath.Join(tmp, "doc")
	manRoot := filepath.Join(tmp, "man", "man5")
	missingRoot := filepath.Join(tmp, "does-not-exist")

	require.NoError(t, os.MkdirAll(filepath.Join(docRoot, "nginx", "examples"), 0o755))
	require.NoError(t, os.MkdirAll(manRoot, 0o755))

	// Regular README
	require.NoError(t, os.WriteFile(filepath.Join(docRoot, "nginx", "README.md"), []byte("# Nginx\nHigh performance HTTP server\n"), 0o644))
	// Example config
	require.NoError(t, os.WriteFile(filepath.Join(docRoot, "nginx", "examples", "nginx.conf"), []byte("server {\n  listen 80;\n}\n"), 0o644))
	// Gzipped doc
	gzPath := filepath.Join(docRoot, "nginx", "changelog.gz")
	gzFile, err := os.Create(gzPath)
	require.NoError(t, err)
	gzw := gzip.NewWriter(gzFile)
	_, err = gzw.Write([]byte("v1.24.0 release notes\n"))
	require.NoError(t, err)
	require.NoError(t, gzw.Close())
	require.NoError(t, gzFile.Close())

	// Binary file (contains null bytes)
	require.NoError(t, os.WriteFile(filepath.Join(docRoot, "nginx", "logo.dat"), []byte{0x00, 0x01, 0x02, 0x03}, 0o644))
	// Oversized file (> limit)
	require.NoError(t, os.WriteFile(filepath.Join(docRoot, "nginx", "huge.txt"), make([]byte, 4096), 0o644))
	// Broken symlink & circular symlink
	_ = os.Symlink(filepath.Join(docRoot, "nonexistent"), filepath.Join(docRoot, "nginx", "broken_link"))
	_ = os.Symlink(filepath.Join(docRoot, "nginx"), filepath.Join(docRoot, "nginx", "loop_link"))

	cfg := Config{
		Roots:        []string{docRoot, manRoot, missingRoot},
		MaxFileBytes: 1024,
		MaxDepth:     5,
		MaxEntries:   100,
	}
	cat := NewCatalog(cfg)
	require.NoError(t, cat.Refresh(context.Background()))

	pkgCount, _, scanning := cat.Stats()
	assert.False(t, scanning)
	assert.Equal(t, 1, pkgCount)

	pkgs := cat.Search("nginx", CatNetworking)
	require.Len(t, pkgs, 1)
	assert.Equal(t, CatNetworking, pkgs[0].Category)
	assert.Len(t, pkgs[0].Examples, 1)
	assert.Equal(t, "nginx.conf", pkgs[0].Examples[0].Title)

	// Read compressed doc
	var gzEntry DocEntry
	var binEntry DocEntry
	for _, e := range pkgs[0].Entries {
		if e.Title == "changelog.gz" {
			gzEntry = e
		}
		if e.Title == "logo.dat" {
			binEntry = e
		}
	}
	txt, err := ReadEntry(context.Background(), gzEntry, 1024)
	require.NoError(t, err)
	assert.Contains(t, txt, "v1.24.0 release notes")

	// Binary file safely rejected
	_, err = ReadEntry(context.Background(), binEntry, 1024)
	assert.True(t, errors.Is(err, ErrBinary))
}
