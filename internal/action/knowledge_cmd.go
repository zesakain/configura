package action

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/configura/intelligence"
	"github.com/micro-editor/micro/v2/internal/configura/system"
)

// KnowledgeCmd implements `:knowledge [status|search|inspect|sources|verify|coverage|version]`.
func (h *BufPane) KnowledgeCmd(args []string) {
	sub := "status"
	if len(args) > 0 && strings.TrimSpace(args[0]) != "" {
		sub = strings.ToLower(strings.TrimSpace(args[0]))
	}

	switch sub {
	case "status":
		snap := system.DiscoverSystem(context.Background(), nil, intelligence.DefaultCatalog)
		h.openReadOnlyReportTab("KNOWLEDGE: Status", system.FormatSnapshot(snap))
	case "coverage":
		h.IntelCoverageCmd(args[1:])
	case "sources":
		h.openReadOnlyReportTab("KNOWLEDGE: Sources", formatKnowledgeSources())
	case "verify":
		h.openReadOnlyReportTab("KNOWLEDGE: Verify", formatKnowledgeVerify())
	case "search":
		if len(args) < 2 {
			InfoBar.Error("Usage: knowledge search <query>")
			return
		}
		q := strings.Join(args[1:], " ")
		h.openReadOnlyReportTab("KNOWLEDGE: Search", formatKnowledgeSearch(q))
	case "inspect":
		if len(args) < 2 {
			InfoBar.Error("Usage: knowledge inspect <software> [directive]")
			return
		}
		directive := ""
		if len(args) >= 3 {
			directive = args[2]
		}
		out, ok := formatKnowledgeInspect(args[1], directive)
		if !ok {
			InfoBar.Error("Unknown software or directive: ", strings.Join(args[1:], " "))
			return
		}
		h.openReadOnlyReportTab("KNOWLEDGE: "+args[1], out)
	case "version":
		if len(args) < 3 {
			InfoBar.Error("Usage: knowledge version <software> <version|reset>")
			return
		}
		sw := strings.ToLower(strings.TrimSpace(args[1]))
		if _, ok := intelligence.DefaultCatalog.Get(sw); !ok {
			InfoBar.Error("Unknown software pack: ", sw)
			return
		}
		ver := strings.TrimSpace(args[2])
		if ver == "reset" || ver == "default" {
			ver = ""
		}
		intelligence.DefaultCatalog.SetTargetVersion(sw, ver)
		if ver == "" {
			InfoBar.Message("Reset target version for ", sw, " to pack default")
		} else {
			InfoBar.Message("Set target version for ", sw, " -> ", ver)
		}
	default:
		InfoBar.Error("Unknown subcommand: ", sub, " (use status|search|inspect|sources|verify|coverage|version)")
	}
}

func (h *BufPane) openReadOnlyReportTab(title, content string) {
	buf := buffer.NewBufferFromString(content, title, buffer.BTHelp)
	buf.Type.Readonly = true
	h.AddTab()
	MainTab().CurPane().OpenBuffer(buf)
}

func formatKnowledgeSources() string {
	var b strings.Builder
	b.WriteString("# Configura Knowledge Source Registry\n\n")
	b.WriteString("| ID | Software | Target Version | Source | URL | Retrieved |\n")
	b.WriteString("|---|---|---|---|---|---|\n")
	for _, sk := range intelligence.DefaultCatalog.List() {
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %s | %s |\n",
			sk.ID, sk.Name, sk.Provenance.TargetVersion, sk.Provenance.Source, sk.Provenance.URL, sk.Provenance.RetrievedDate)
	}
	return b.String()
}

func formatKnowledgeVerify() string {
	var b strings.Builder
	b.WriteString("# Configura Knowledge Pack Verification\n\n")
	packs := intelligence.DefaultCatalog.List()
	fmt.Fprintf(&b, "Loaded packs: %d\n\n", len(packs))
	for _, sk := range packs {
		issues := 0
		var notes []string
		if sk.Provenance.URL == "" {
			issues++
			notes = append(notes, "missing provenance URL")
		}
		if len(sk.Directives) == 0 {
			issues++
			notes = append(notes, "no directives")
		}
		toolState := "none"
		if sk.Validator.Executable != "" {
			if _, err := exec.LookPath(sk.Validator.Executable); err == nil {
				toolState = sk.Validator.Executable + " (on PATH)"
			} else {
				toolState = sk.Validator.Executable + " (not installed)"
			}
		}
		status := "PASS"
		if issues > 0 {
			status = "WARN: " + strings.Join(notes, "; ")
		}
		fmt.Fprintf(&b, "- `%s` (%s): %s | directives=%d | snippets=%d | validator=%s\n",
			sk.ID, sk.Name, status, len(sk.Directives), len(sk.Snippets), toolState)
	}
	return b.String()
}

func formatKnowledgeSearch(query string) string {
	q := strings.ToLower(strings.TrimSpace(query))
	var b strings.Builder
	fmt.Fprintf(&b, "# Knowledge Search: %q\n\n", query)
	hits := 0
	for _, sk := range intelligence.DefaultCatalog.List() {
		if strings.Contains(strings.ToLower(sk.ID), q) || strings.Contains(strings.ToLower(sk.Name), q) || strings.Contains(strings.ToLower(sk.Category), q) {
			hits++
			fmt.Fprintf(&b, "- **Pack** `%s` (%s, %s) — %s\n", sk.ID, sk.Name, sk.Category, sk.Provenance.URL)
		}
		for _, d := range sk.Directives {
			if strings.Contains(strings.ToLower(d.Name), q) || strings.Contains(strings.ToLower(d.Description), q) {
				hits++
				fmt.Fprintf(&b, "- **Directive** `%s.%s` (%s): %s\n", sk.ID, d.Name, strings.Join(d.Contexts, ","), d.Description)
			}
		}
	}
	if hits == 0 {
		b.WriteString("_No matching packs or directives found._\n")
	}
	return b.String()
}

func formatKnowledgeInspect(softwareID, directiveName string) (string, bool) {
	sk, ok := intelligence.DefaultCatalog.Get(softwareID)
	if !ok {
		return "", false
	}
	var b strings.Builder
	if directiveName != "" {
		d, found := intelligence.DefaultCatalog.LookupDirective(sk.ID, directiveName)
		if !found {
			return "", false
		}
		fmt.Fprintf(&b, "# `%s` Directive: `%s`\n\n", sk.ID, d.Name)
		fmt.Fprintf(&b, "- Contexts: `%s`\n", strings.Join(d.Contexts, "`, `"))
		fmt.Fprintf(&b, "- Arg Type: `%s`\n", d.ArgType)
		if d.DefaultValue != "" {
			fmt.Fprintf(&b, "- Default: `%s`\n", d.DefaultValue)
		}
		if d.IntroducedIn != "" {
			fmt.Fprintf(&b, "- Introduced In: `%s`\n", d.IntroducedIn)
		}
		if d.DeprecatedIn != "" {
			fmt.Fprintf(&b, "- Deprecated In: `%s`\n", d.DeprecatedIn)
		}
		if d.RemovedIn != "" {
			fmt.Fprintf(&b, "- Removed In: `%s`\n", d.RemovedIn)
		}
		fmt.Fprintf(&b, "\n%s\n", d.Description)
		if d.Example != "" {
			fmt.Fprintf(&b, "\n## Example\n```\n%s\n```\n", d.Example)
		}
		if d.CommonMistake != "" {
			fmt.Fprintf(&b, "\n## Common Mistake\n%s\n", d.CommonMistake)
		}
		return b.String(), true
	}

	fmt.Fprintf(&b, "# %s (`%s`)\n\n", sk.Name, sk.ID)
	fmt.Fprintf(&b, "- Category: %s\n", sk.Category)
	fmt.Fprintf(&b, "- Active Target Version: %s\n", intelligence.DefaultCatalog.TargetVersion(sk.ID))
	fmt.Fprintf(&b, "- Source: %s (%s)\n", sk.Provenance.Source, sk.Provenance.URL)
	if sk.Validator.Executable != "" {
		fmt.Fprintf(&b, "- Validator: `%s %s`\n", sk.Validator.Executable, strings.Join(sk.Validator.CheckArgs, " "))
	}
	b.WriteString("\n## Directives\n\n")
	for _, d := range sk.Directives {
		fmt.Fprintf(&b, "- `%s` [%s] (%s): %s\n", d.Name, strings.Join(d.Contexts, ","), d.ArgType, d.Description)
	}
	return b.String(), true
}

// KnowledgeComplete provides tab-completion for `:knowledge` subcommands and software IDs.
func KnowledgeComplete(b *buffer.Buffer) ([]string, []string) {
	subs := []string{"status", "search", "inspect", "sources", "verify", "coverage", "version"}
	var suggestions []string
	var completions []string
	for _, s := range subs {
		suggestions = append(suggestions, s)
		completions = append(completions, s)
	}
	return completions, suggestions
}
