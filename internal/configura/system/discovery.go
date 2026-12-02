package system

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/micro-editor/micro/v2/internal/configura/intelligence"
)

type defaultOSRunner struct{}

func (defaultOSRunner) LookPath(file string) (string, error) { return exec.LookPath(file) }
func (defaultOSRunner) Run(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
	return nil, nil, 1, fmt.Errorf("not implemented")
}

// DiscoveredTool records the local availability and version of a software validator.
type DiscoveredTool struct {
	SoftwareID string
	Name       string
	Executable string
	Path       string
	Installed  bool
	Version    string
}

// SystemSnapshot summarizes read-only local OS, package manager, and tool discovery.
type SystemSnapshot struct {
	DistroID       string
	DistroName     string
	PackageManager string
	Tools          []DiscoveredTool
}

// ParseOSRelease extracts ID and PRETTY_NAME from /etc/os-release style content.
func ParseOSRelease(content string) (id, prettyName string) {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.Trim(v, `"'`)
		switch k {
		case "ID":
			id = v
		case "PRETTY_NAME":
			prettyName = v
		}
	}
	if prettyName == "" {
		prettyName = id
	}
	return id, prettyName
}

// DetectPackageManager probes standard Linux package managers via LookPath (read-only).
func DetectPackageManager(runner intelligence.ExecRunner) string {
	if runner == nil {
		return ""
	}
	candidates := []struct {
		bin  string
		name string
	}{
		{"dpkg-query", "dpkg"},
		{"pacman", "pacman"},
		{"rpm", "rpm"},
		{"apk", "apk"},
	}
	for _, c := range candidates {
		if _, err := runner.LookPath(c.bin); err == nil {
			return c.name
		}
	}
	return "unknown"
}

// DiscoverSystem performs read-only OS, package manager, and catalog validator discovery.
func DiscoverSystem(ctx context.Context, runner intelligence.ExecRunner, cat *intelligence.Catalog) SystemSnapshot {
	var lookRunner intelligence.ExecRunner = runner
	if lookRunner == nil {
		lookRunner = defaultOSRunner{}
	}
	snap := SystemSnapshot{
		DistroID:       "linux",
		DistroName:     "Linux",
		PackageManager: DetectPackageManager(lookRunner),
	}
	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		if id, pretty := ParseOSRelease(string(data)); id != "" {
			snap.DistroID = id
			snap.DistroName = pretty
		}
	}
	if cat == nil {
		return snap
	}
	for _, sk := range cat.List() {
		tool := DiscoveredTool{
			SoftwareID: sk.ID,
			Name:       sk.Name,
			Executable: sk.Validator.Executable,
		}
		if sk.Validator.Executable != "" {
			if p, err := lookRunner.LookPath(sk.Validator.Executable); err == nil {
				tool.Path = p
			}
			installed, ver := intelligence.DetectVersion(ctx, runner, sk.Validator)
			tool.Installed = installed
			tool.Version = ver
		}
		snap.Tools = append(snap.Tools, tool)
	}
	return snap
}

// FormatSnapshot formats a SystemSnapshot as a clean read-only markdown report.
func FormatSnapshot(snap SystemSnapshot) string {
	var b strings.Builder
	b.WriteString("# Configura Local System Discovery\n\n")
	fmt.Fprintf(&b, "- Distro: %s (%s)\n", snap.DistroName, snap.DistroID)
	fmt.Fprintf(&b, "- Package Manager: %s\n\n", snap.PackageManager)
	b.WriteString("## Registered Software Validators\n\n")
	b.WriteString("| Software | Executable | Status | Version |\n")
	b.WriteString("|---|---|---|---|\n")
	for _, t := range snap.Tools {
		status := "missing"
		if t.Installed {
			status = "installed"
		}
		ver := t.Version
		if ver == "" {
			ver = "-"
		}
		exe := t.Executable
		if exe == "" {
			exe = "-"
		}
		fmt.Fprintf(&b, "| %s (`%s`) | `%s` | %s | %s |\n", t.Name, t.SoftwareID, exe, status, ver)
	}
	return b.String()
}
