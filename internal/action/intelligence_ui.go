package action

import (
	"context"
	"fmt"
	"strings"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/configura/intelligence"
	"github.com/micro-editor/micro/v2/internal/screen"
)

// ValidateCmd implements `:validate` using safe non-shell external dry-run validators.
func (h *BufPane) ValidateCmd(args []string) {
	if h.Buf == nil {
		return
	}
	profID := h.Buf.EnsureProfileState().EffectiveProfileID()
	sk, ok := intelligence.DefaultCatalog.Get(profID)
	if !ok || sk.Validator.Executable == "" {
		InfoBar.Message("No external validator configured for profile: ", h.Buf.ProfileDisplay())
		return
	}

	lines := make([]string, h.Buf.LinesNum())
	for i := 0; i < h.Buf.LinesNum(); i++ {
		lines[i] = string(h.Buf.LineBytes(i))
	}
	content := []byte(strings.Join(lines, "\n") + "\n")

	IDEShell.Config.ShowBottomPanel = true
	IDEShell.BottomTab = 0
	if Tabs != nil {
		Tabs.Resize()
	}
	IDEShell.Log(fmt.Sprintf("Running safe validator for %s (%s)...", sk.Name, sk.Validator.Executable))
	InfoBar.Message("Validating ", sk.Name, "...")

	go func() {
		res := intelligence.ValidateContent(context.Background(), nil, sk, content)
		if !res.Available {
			IDEShell.Log("Validator unavailable: " + res.Err.Error())
		} else if res.Passed {
			IDEShell.Log(fmt.Sprintf("[PASS] %s v%s (%s)", res.Tool, res.Version, res.CommandLine))
		} else {
			IDEShell.Log(fmt.Sprintf("[FAIL exit=%d] %s: %s", res.ExitCode, res.CommandLine, res.Output))
		}
		screen.Redraw()
	}()
}

// IntelCoverageCmd implements `:intel` / `:coverage` showing the Knowledge Coverage Dashboard.
func (h *BufPane) IntelCoverageCmd(args []string) {
	var b strings.Builder
	b.WriteString("# CONFIGURA UNIVERSAL SYSTEM INTELLIGENCE COVERAGE\n\n")
	b.WriteString(fmt.Sprintf("%-14s %-10s %-10s %-10s %-12s %s\n",
		"SOFTWARE", "DETECT", "COMPLETE", "VALIDATE", "DIRECTIVES", "INSTALLED TOOL"))
	b.WriteString(strings.Repeat("-", 78) + "\n")

	for _, sk := range intelligence.DefaultCatalog.List() {
		installed, ver := intelligence.DetectVersion(context.Background(), nil, sk.Validator)
		toolStatus := "missing"
		if sk.Validator.Executable == "" {
			toolStatus = "-"
		} else if installed {
			toolStatus = fmt.Sprintf("%s (%s)", sk.Validator.Executable, ver)
		}
		b.WriteString(fmt.Sprintf("%-14s %-10s %-10s %-10s %-12d %s\n",
			sk.Name, sk.Coverage.Detection, sk.Coverage.Completion, sk.Coverage.Validation, len(sk.Directives), toolStatus))
	}

	buf := buffer.NewBufferFromString(b.String(), "INTEL: Coverage Dashboard", buffer.BTHelp)
	buf.Type.Readonly = true
	h.AddTab()
	MainTab().CurPane().OpenBuffer(buf)
}

// RelationsCmd implements `:relations` showing discovered includes, certificates, and unit dependencies.
func (h *BufPane) RelationsCmd(args []string) {
	if h.Buf == nil {
		return
	}
	profID := h.Buf.EnsureProfileState().EffectiveProfileID()
	lines := make([]string, h.Buf.LinesNum())
	for i := 0; i < h.Buf.LinesNum(); i++ {
		lines[i] = string(h.Buf.LineBytes(i))
	}
	rels := intelligence.ExtractRelationships(profID, lines)
	if len(rels) == 0 {
		InfoBar.Message("No configuration relationships found")
		return
	}
	IDEShell.Config.ShowBottomPanel = true
	IDEShell.BottomTab = 0
	if Tabs != nil {
		Tabs.Resize()
	}
	for _, r := range rels {
		tag := r.Kind
		if r.Sensitive {
			tag += " [SENSITIVE]"
		}
		IDEShell.Log(fmt.Sprintf("L%d [%s] -> %s", r.Line+1, tag, r.Target))
	}
	InfoBar.Message(fmt.Sprintf("Found %d configuration relationships (see Output panel)", len(rels)))
}
