package buffer

import (
	"fmt"
	"strings"

	"github.com/micro-editor/micro/v2/internal/config"
	"github.com/micro-editor/micro/v2/internal/configura/completion"
	"github.com/micro-editor/micro/v2/internal/configura/correction"
	"github.com/micro-editor/micro/v2/internal/configura/diagnostics"
	"github.com/micro-editor/micro/v2/internal/configura/profile"
	"github.com/micro-editor/micro/v2/internal/util"
)

// EnsureProfileState returns the buffer's ProfileState, initializing it if nil.
func (b *Buffer) EnsureProfileState() *profile.BufferState {
	if b.ProfileState == nil {
		b.ProfileState = profile.NewBufferState()
	}
	return b.ProfileState
}

func (b *Buffer) sampleLines(maxLines int) []string {
	if b.LineArray == nil {
		return nil
	}
	total := b.LinesNum()
	if total > maxLines {
		total = maxLines
	}
	lines := make([]string, 0, total)
	for i := 0; i < total; i++ {
		lines = append(lines, string(b.LineBytes(i)))
	}
	return lines
}

// DetectProfile runs heuristic detection on the buffer's path and content.
// If the buffer is in Auto Mode and not manually overridden, it updates the active profile
// and applies the profile's syntax definition when Micro's filetype is unknown.
func (b *Buffer) DetectProfile() *profile.Profile {
	state := b.EnsureProfileState()
	detected, _ := profile.DefaultRegistry.Detect(b.Path, b.sampleLines(100))

	detectedID := ""
	if detected != nil {
		detectedID = detected.ID
	}

	if state.ApplyAutoDetection(detectedID) && detected != nil && detected.SyntaxFile != "" {
		if ft, ok := b.Settings["filetype"].(string); !ok || ft == "" || ft == "unknown" {
			b.Settings["filetype"] = detected.SyntaxFile
		}
	}

	return detected
}

// SetProfile switches the buffer's profile without reopening the file.
// Supports "auto", "plain", or any registered profile ID or alias.
func (b *Buffer) SetProfile(idOrAlias string) error {
	target := strings.ToLower(strings.TrimSpace(idOrAlias))
	switch target {
	case "", string(profile.ModeAuto):
		b.SetProfileAuto()
		return nil
	case profile.PlainProfileID:
		b.SetProfilePlain()
		return nil
	}

	p, ok := profile.DefaultRegistry.Get(target)
	if !ok {
		return fmt.Errorf("unknown profile: %s", idOrAlias)
	}

	state := b.EnsureProfileState()
	state.SetManual(p.ID)

	if p.SyntaxFile != "" {
		b.Settings["filetype"] = p.SyntaxFile
	} else {
		b.Settings["filetype"] = "unknown"
	}
	b.UpdateRules()
	if ft, ok := b.Settings["filetype"].(string); ok {
		config.UpdateFileTypeLocals(b.Settings, ft)
	}
	return nil
}

// SetProfileAuto switches the buffer to Auto Mode and re-runs profile detection.
func (b *Buffer) SetProfileAuto() *profile.Profile {
	state := b.EnsureProfileState()
	state.SetAuto("")
	b.Settings["filetype"] = "unknown"
	detected := b.DetectProfile()
	b.UpdateRules()
	if ft, ok := b.Settings["filetype"].(string); ok {
		config.UpdateFileTypeLocals(b.Settings, ft)
	}
	return detected
}

// SetProfilePlain disables configuration-specific intelligence for this buffer.
func (b *Buffer) SetProfilePlain() {
	state := b.EnsureProfileState()
	state.SetPlain()
	b.Settings["filetype"] = "off"
	b.UpdateRules()
}

// ActiveProfile returns the currently active Profile for this buffer, or nil in Plain/unmatched mode.
func (b *Buffer) ActiveProfile() *profile.Profile {
	state := b.EnsureProfileState()
	id := state.EffectiveProfileID()
	if id == "" || id == profile.PlainProfileID {
		return nil
	}
	p, _ := profile.DefaultRegistry.Get(id)
	return p
}

// ProfileDisplay returns a concise statusline label for the buffer's profile state.
func (b *Buffer) ProfileDisplay() string {
	state := b.EnsureProfileState()
	switch state.Mode {
	case profile.ModePlain:
		return "plain"
	case profile.ModeManual:
		if state.ProfileID != "" {
			return state.ProfileID
		}
		return "manual"
	default:
		if state.ProfileID != "" {
			return "auto:" + state.ProfileID
		}
		return "auto"
	}
}

// CompletionOptions reads Configura completion settings from the buffer's settings map.
func (b *Buffer) CompletionOptions() completion.Options {
	opts := completion.DefaultOptions()
	if v, ok := b.Settings["configura.completion"].(bool); ok {
		opts.Enabled = v
	}
	if v, ok := b.Settings["configura.completionmax"]; ok {
		if n := util.IntOpt(v); n > 0 {
			opts.MaxVisible = n
		}
	}
	if v, ok := b.Settings["configura.completionminprefix"]; ok {
		if n := util.IntOpt(v); n >= 0 {
			opts.MinPrefix = n
		}
	}
	if v, ok := b.Settings["configura.completionfuzzy"].(bool); ok {
		opts.Fuzzy = v
	}
	if v, ok := b.Settings["configura.completiondoc"].(bool); ok {
		opts.ShowDocs = v
	}
	return opts
}

// CompleteAtCursor builds a completion context for the active cursor and runs the completion engine.
func (b *Buffer) CompleteAtCursor() (completion.Context, completion.Result) {
	return b.CompleteAtCursorWithOptions(b.CompletionOptions())
}

// CompleteAtCursorWithOptions builds a completion context and runs the engine with explicit options.
func (b *Buffer) CompleteAtCursorWithOptions(opts completion.Options) (completion.Context, completion.Result) {
	c := b.GetActiveCursor()
	lines := make([]string, b.LinesNum())
	for i := 0; i < b.LinesNum(); i++ {
		lines[i] = string(b.LineBytes(i))
	}
	profileID := b.EnsureProfileState().EffectiveProfileID()
	ctx := completion.BuildContext(lines, c.Y, c.X, profileID)
	res := completion.DefaultEngine.Complete(ctx, opts)
	return ctx, res
}

// Diagnostics runs profile-aware static diagnostics on the buffer.
func (b *Buffer) Diagnostics() []diagnostics.Diagnostic {
	if v, ok := b.Settings["configura.diagnostics"].(bool); ok && !v {
		return nil
	}
	profileID := b.EnsureProfileState().EffectiveProfileID()
	if profileID == "" || profileID == profile.PlainProfileID {
		return nil
	}
	lines := make([]string, b.LinesNum())
	for i := 0; i < b.LinesNum(); i++ {
		lines[i] = string(b.LineBytes(i))
	}
	return diagnostics.Analyze(profileID, lines)
}

// CorrectionMode returns the buffer's configured auto-correction mode.
func (b *Buffer) CorrectionMode() correction.Mode {
	if v, ok := b.Settings["configura.correctionmode"].(string); ok {
		switch correction.Mode(strings.ToLower(v)) {
		case correction.ModeOff, correction.ModeSuggest, correction.ModeSmartAuto:
			return correction.Mode(strings.ToLower(v))
		}
	}
	return correction.ModeSuggest
}

// CheckCorrectionAtCursor inspects the token at or immediately before the cursor.
func (b *Buffer) CheckCorrectionAtCursor() (*correction.Correction, bool) {
	if b.CorrectionMode() == correction.ModeOff {
		return nil, false
	}
	profileID := b.EnsureProfileState().EffectiveProfileID()
	if profileID == "" || profileID == profile.PlainProfileID {
		return nil, false
	}
	c := b.GetActiveCursor()
	line := string(b.LineBytes(c.Y))
	ctx := completion.BuildContext([]string{line}, 0, c.X, profileID)
	if ctx.Prefix == "" {
		return nil, false
	}
	return correction.CheckToken(profileID, ctx.Prefix, c.Y, ctx.ReplaceStartCol, ctx.ReplaceEndCol)
}

// CheckCorrectionToken evaluates a specific token for high-confidence SmartAuto correction.
func (b *Buffer) CheckCorrectionToken(profileID, token string, line, startCol, endCol int) (*correction.Correction, bool) {
	corr, ok := correction.CheckToken(profileID, token, line, startCol, endCol)
	if !ok || !correction.ShouldAutoApply(b.CorrectionMode(), corr) {
		return nil, false
	}
	return corr, true
}
