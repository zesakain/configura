package docs

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrTooLarge = errors.New("documentation file exceeds size limit")
	ErrBinary   = errors.New("binary file cannot be displayed as text")
)

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)
var htmlScriptRe = regexp.MustCompile(`(?is)<(script|style)\b[^>]*>.*?</(script|style)>`)
var roffEscRe = regexp.MustCompile(`\\f[BIPR]|\\f\([^)]+\)|\\\([a-zA-Z0-9]{2}`)

// ReadEntry safely reads and formats a documentation entry in read-only mode.
func ReadEntry(ctx context.Context, entry DocEntry, maxBytes int64) (string, error) {
	if maxBytes <= 0 {
		maxBytes = 2 << 20
	}

	if entry.Format == FormatMan {
		if rendered, ok := readManSafe(ctx, entry.Path, maxBytes); ok {
			return rendered, nil
		}
	}

	f, err := os.Open(entry.Path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var r io.Reader = io.LimitReader(f, maxBytes+1)
	if entry.Compressed || strings.HasSuffix(strings.ToLower(entry.Path), ".gz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			return "", err
		}
		defer gz.Close()
		r = io.LimitReader(gz, maxBytes+1)
	}

	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	if int64(len(data)) > maxBytes {
		data = append(data[:maxBytes], []byte("\n\n... [truncated: file exceeds size limit] ...")...)
	}

	if isBinaryData(data) {
		return "", ErrBinary
	}

	text := string(data)
	switch entry.Format {
	case FormatHTML:
		text = stripHTMLBasic(text)
	case FormatMan:
		text = stripRoffBasic(text)
	}
	return text, nil
}

func readManSafe(ctx context.Context, path string, maxBytes int64) (string, bool) {
	manBin, err := exec.LookPath("man")
	if err != nil {
		return "", false
	}
	tctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	cmd := exec.CommandContext(tctx, manBin, "-l", path)
	cmd.Env = []string{"MANPAGER=cat", "PAGER=cat", "LC_ALL=C.UTF-8", "COLUMNS=80"}
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		return "", false
	}
	if int64(len(out)) > maxBytes {
		out = out[:maxBytes]
	}
	// Strip backspace overstrikes produced by nroff/groff
	cleaned := stripOverstrikes(out)
	return string(cleaned), true
}

func stripOverstrikes(in []byte) []byte {
	var out []byte
	for i := 0; i < len(in); i++ {
		if in[i] == '\b' && len(out) > 0 {
			out = out[:len(out)-1]
			continue
		}
		out = append(out, in[i])
	}
	return out
}

func isBinaryData(data []byte) bool {
	sample := data
	if len(sample) > 4096 {
		sample = sample[:4096]
	}
	if bytes.IndexByte(sample, 0) >= 0 {
		return true
	}
	return !utf8.Valid(sample) && len(sample) > 0 && countControlChars(sample) > len(sample)/8
}

func countControlChars(b []byte) int {
	c := 0
	for _, ch := range b {
		if ch < 32 && ch != '\n' && ch != '\r' && ch != '\t' {
			c++
		}
	}
	return c
}

func stripHTMLBasic(s string) string {
	s = htmlScriptRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "<br>", "\n")
	s = strings.ReplaceAll(s, "<br/>", "\n")
	s = strings.ReplaceAll(s, "</p>", "\n\n")
	s = strings.ReplaceAll(s, "</li>", "\n")
	s = htmlTagRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&amp;", "&")
	return strings.TrimSpace(s)
}

// SyntaxHintForEntry returns a Micro syntax filetype hint for a documentation entry.
func SyntaxHintForEntry(entry DocEntry) string {
	lower := strings.ToLower(strings.TrimSuffix(entry.Title, ".gz"))
	switch {
	case entry.Format == FormatMarkdown || strings.HasSuffix(lower, ".md"):
		return "markdown"
	case strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml"):
		return "yaml"
	case strings.HasSuffix(lower, ".json"):
		return "json"
	case strings.HasSuffix(lower, ".toml"):
		return "toml"
	case strings.HasSuffix(lower, ".nft"):
		return "nftables"
	case strings.Contains(strings.ToLower(entry.Package), "nginx") && strings.HasSuffix(lower, ".conf"):
		return "nginx"
	case strings.HasSuffix(lower, ".ini") || strings.HasSuffix(lower, ".conf") || strings.HasSuffix(lower, ".cf"):
		return "ini"
	default:
		return "default"
	}
}

func stripRoffBasic(s string) string {
	s = roffEscRe.ReplaceAllString(s, "")
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(line, `.\"`) || strings.HasPrefix(line, `'\`) {
			continue
		}
		if strings.HasPrefix(line, ".SH ") || strings.HasPrefix(line, ".SS ") {
			out = append(out, "\n"+strings.TrimSpace(line[4:]))
			continue
		}
		if strings.HasPrefix(line, ".TH ") {
			out = append(out, strings.TrimSpace(line[4:]))
			continue
		}
		if strings.HasPrefix(line, ".") {
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}
