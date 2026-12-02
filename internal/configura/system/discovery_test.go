package system

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/micro-editor/micro/v2/internal/configura/intelligence"
)

type mockRunner struct {
	bins map[string]string
	vers map[string]string
}

func (m *mockRunner) LookPath(file string) (string, error) {
	if p, ok := m.bins[file]; ok {
		return p, nil
	}
	return "", errors.New("not found")
}

func (m *mockRunner) Run(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
	if v, ok := m.vers[name]; ok {
		return []byte(v), nil, 0, nil
	}
	return nil, nil, 1, errors.New("not found")
}

func TestParseOSRelease(t *testing.T) {
	id, pretty := ParseOSRelease("NAME=\"Arch Linux\"\nPRETTY_NAME=\"Arch Linux\"\nID=arch\n")
	assert.Equal(t, "arch", id)
	assert.Equal(t, "Arch Linux", pretty)
}

func TestDetectPackageManagerAndDiscoverSystem(t *testing.T) {
	runner := &mockRunner{
		bins: map[string]string{
			"pacman": "/usr/bin/pacman",
			"nginx":  "/usr/bin/nginx",
			"sshd":   "/usr/bin/sshd",
		},
		vers: map[string]string{
			"nginx": "nginx version: nginx/1.26.2",
			"sshd":  "OpenSSH_9.9p1, OpenSSL 3.4.0",
		},
	}
	assert.Equal(t, "pacman", DetectPackageManager(runner))

	snap := DiscoverSystem(context.Background(), runner, intelligence.DefaultCatalog)
	require.NotEmpty(t, snap.Tools)

	var foundNginx bool
	for _, tool := range snap.Tools {
		if tool.SoftwareID == "nginx" {
			foundNginx = true
			assert.True(t, tool.Installed)
			assert.Contains(t, tool.Version, "1.26.2")
		}
	}
	assert.True(t, foundNginx)

	report := FormatSnapshot(snap)
	assert.Contains(t, report, "Package Manager: pacman")
	assert.Contains(t, report, "nginx")
}
