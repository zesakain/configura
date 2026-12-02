package intelligence

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRunner struct {
	available map[string]bool
	version   string
	out       string
	errOut    string
	exitCode  int
	err       error
}

func (f *fakeRunner) LookPath(file string) (string, error) {
	if f.available[file] {
		return "/usr/sbin/" + file, nil
	}
	return "", errors.New("not found")
}

func (f *fakeRunner) Run(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
	for _, a := range args {
		if a == "-v" || a == "-V" || a == "--version" {
			return []byte(f.version), nil, 0, nil
		}
	}
	return []byte(f.out), []byte(f.errOut), f.exitCode, f.err
}

func TestEmbeddedKnowledgeCatalog(t *testing.T) {
	packs := DefaultCatalog.List()
	require.GreaterOrEqual(t, len(packs), 5)

	d, ok := DefaultCatalog.LookupDirective("nginx", "proxy_pass")
	require.True(t, ok)
	assert.Contains(t, d.Contexts, "location")
	assert.Equal(t, "url", d.ArgType)

	sk, ok := DefaultCatalog.Get("openssh")
	require.True(t, ok)
	assert.Equal(t, "sshd", sk.Validator.Executable)
	assert.NotEmpty(t, sk.DirectivesForContext("Match"))
}

func TestSafeValidationWithFakeExecutable(t *testing.T) {
	sk, ok := DefaultCatalog.Get("nginx")
	require.True(t, ok)

	// Missing binary handled gracefully
	missingRunner := &fakeRunner{available: map[string]bool{}}
	res := ValidateContent(context.Background(), missingRunner, sk, []byte("server {}"))
	assert.False(t, res.Available)
	assert.Error(t, res.Err)

	// Installed binary succeeds
	okRunner := &fakeRunner{
		available: map[string]bool{"nginx": true},
		version:   "nginx version: nginx/1.24.0",
		errOut:    "syntax is ok",
		exitCode:  0,
	}
	res = ValidateContent(context.Background(), okRunner, sk, []byte("server {}"))
	assert.True(t, res.Available)
	assert.True(t, res.Passed)
	assert.Equal(t, "1.24.0", res.Version)
	assert.Contains(t, res.Output, "syntax is ok")
}

func TestRelationshipExtractionAndSecretProtection(t *testing.T) {
	lines := []string{
		"include /etc/nginx/conf.d/*.conf;",
		"ssl_certificate /etc/ssl/web.pem;",
		"ssl_certificate_key /etc/ssl/private/web.key;",
	}
	rels := ExtractRelationships("nginx", lines)
	require.Len(t, rels, 3)
	assert.Equal(t, "include", rels[0].Kind)
	assert.False(t, rels[0].Sensitive)
	assert.Equal(t, "certificate", rels[1].Kind)
	assert.False(t, rels[1].Sensitive)
	assert.Equal(t, "private_key", rels[2].Kind)
	assert.True(t, rels[2].Sensitive)
}
