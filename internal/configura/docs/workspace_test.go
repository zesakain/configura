package docs

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTabManagerDedupHistoryAndPersistence(t *testing.T) {
	tmp := t.TempDir()
	p1 := filepath.Join(tmp, "nginx", "README.md")
	p2 := filepath.Join(tmp, "nftables", "README.md")
	require.NoError(t, os.MkdirAll(filepath.Dir(p1), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Dir(p2), 0o755))
	require.NoError(t, os.WriteFile(p1, []byte("# Nginx\nSee nft(8)\n## Server\n"), 0o644))
	require.NoError(t, os.WriteFile(p2, []byte("# Nftables\n"), 0o644))

	e1 := DocEntry{Package: "nginx", Title: "README.md", Path: p1, Format: FormatMarkdown}
	e2 := DocEntry{Package: "nftables", Title: "README.md", Path: p2, Format: FormatMarkdown}

	mgr := NewTabManager()
	m1, dup := mgr.Open(e1, "# Nginx\nSee nft(8)\n## Server\n")
	assert.False(t, dup)
	assert.Equal(t, "DOC: nginx", m1.Title)
	assert.Len(t, m1.Outline, 2)
	assert.Equal(t, "Server", m1.Outline[1].Title)

	// Duplicate open returns existing tab
	m1Again, dup := mgr.Open(e1, "")
	assert.True(t, dup)
	assert.Equal(t, m1.CanonicalID, m1Again.CanonicalID)
	assert.Len(t, mgr.List(), 1)

	// History navigation
	_, ok := mgr.Navigate(m1.CanonicalID, e2, "# Nftables\n")
	require.True(t, ok)
	backEntry, ok := mgr.Back(m1.CanonicalID)
	require.True(t, ok)
	assert.Equal(t, "nginx", backEntry.Package)
	fwdEntry, ok := mgr.Forward(m1.CanonicalID)
	require.True(t, ok)
	assert.Equal(t, "nftables", fwdEntry.Package)

	// Persistence & missing source handling
	mgr.SetScroll(m1.CanonicalID, 42)
	sessPath := filepath.Join(tmp, "session.json")
	require.NoError(t, SaveSession(sessPath, mgr))

	require.NoError(t, os.Remove(p2))
	restored, activeID, err := LoadSession(sessPath)
	require.NoError(t, err)
	assert.Equal(t, m1.CanonicalID, activeID)
	require.Len(t, restored, 1)
	assert.True(t, restored[0].Unavailable)
	assert.Equal(t, 42, restored[0].ScrollY)
}

func TestOutlineAndLinksResolution(t *testing.T) {
	tmp := t.TempDir()
	docRoot := filepath.Join(tmp, "doc")
	require.NoError(t, os.MkdirAll(filepath.Join(docRoot, "nginx"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(docRoot, "nftables"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(docRoot, "nginx", "README.md"), []byte("# Nginx\n[Server](#server)\n[Ext](https://nginx.org)\nSee nftables(8)\n## Server\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(docRoot, "nftables", "README.md"), []byte("# Nftables\n"), 0o644))

	cat := NewCatalog(Config{Roots: []string{docRoot}, MaxFileBytes: 1024 * 1024, MaxDepth: 4, MaxEntries: 100})
	require.NoError(t, cat.Refresh(context.Background()))

	pkg, ok := cat.GetPackage("nginx")
	require.True(t, ok)
	entry := pkg.Entries[0]
	content, err := ReadEntry(context.Background(), entry, 1024*1024)
	require.NoError(t, err)

	links := ExtractLinks(content, entry)
	require.Len(t, links, 3)

	// Anchor link resolves to line 4
	_, line, ok := ResolveLink(cat, entry, content, links[0])
	assert.True(t, ok)
	assert.Equal(t, 4, line)

	// External link is never resolved automatically
	_, _, ok = ResolveLink(cat, entry, content, links[1])
	assert.False(t, ok)

	// Man-page cross-reference resolves to nftables doc
	targetEntry, _, ok := ResolveLink(cat, entry, content, links[2])
	assert.True(t, ok)
	assert.Equal(t, "nftables", targetEntry.Package)
}
