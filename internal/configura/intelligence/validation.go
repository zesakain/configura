package intelligence

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

const (
	defaultValidationTimeout = 5 * time.Second
	maxValidatorOutputBytes  = 64 * 1024
)

// ExecRunner abstracts command execution for deterministic testing without root or live daemons.
type ExecRunner interface {
	LookPath(file string) (string, error)
	Run(ctx context.Context, name string, args ...string) (stdout, stderr []byte, exitCode int, err error)
}

type osExecRunner struct{}

func (osExecRunner) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

func (osExecRunner) Run(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = []string{"LC_ALL=C", "PATH=" + os.Getenv("PATH")}
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &limitWriter{buf: &outBuf, max: maxValidatorOutputBytes}
	cmd.Stderr = &limitWriter{buf: &errBuf, max: maxValidatorOutputBytes}

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}
	return outBuf.Bytes(), errBuf.Bytes(), exitCode, err
}

type limitWriter struct {
	buf *bytes.Buffer
	max int
}

func (w *limitWriter) Write(p []byte) (int, error) {
	rem := w.max - w.buf.Len()
	if rem > 0 {
		if len(p) > rem {
			w.buf.Write(p[:rem])
		} else {
			w.buf.Write(p)
		}
	}
	return len(p), nil
}

// ValidationResult reports the outcome of running an external dry-run validator.
type ValidationResult struct {
	Available   bool
	Tool        string
	CommandLine string
	Version     string
	Passed      bool
	ExitCode    int
	Output      string
	Err         error
}

var versionNumRe = regexp.MustCompile(`\b(\d+\.\d+(?:\.\d+)?)\b`)

// DetectVersion safely checks whether a validator tool is installed and extracts its version.
func DetectVersion(ctx context.Context, runner ExecRunner, spec ValidatorSpec) (installed bool, version string) {
	if runner == nil {
		runner = osExecRunner{}
	}
	if spec.Executable == "" {
		return false, ""
	}
	if _, err := runner.LookPath(spec.Executable); err != nil {
		return false, ""
	}
	if len(spec.VersionArgs) == 0 {
		return true, "unknown"
	}
	tctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, errOut, _, _ := runner.Run(tctx, spec.Executable, spec.VersionArgs...)
	combined := string(out) + "\n" + string(errOut)
	if m := versionNumRe.FindStringSubmatch(combined); len(m) == 2 {
		return true, m[1]
	}
	return true, "installed"
}

// ValidateContent executes the configured external dry-run validator safely using a temp file.
// Never uses shell interpolation and never modifies live system configuration.
func ValidateContent(ctx context.Context, runner ExecRunner, sk *SoftwareKnowledge, content []byte) ValidationResult {
	if runner == nil {
		runner = osExecRunner{}
	}
	if sk == nil || sk.Validator.Executable == "" {
		return ValidationResult{
			Available: false,
			Err:       errors.New("no external validator configured for this profile"),
		}
	}

	installed, ver := DetectVersion(ctx, runner, sk.Validator)
	if !installed {
		return ValidationResult{
			Available: false,
			Tool:      sk.Validator.Executable,
			Err:       fmt.Errorf("validator %q is not installed on PATH", sk.Validator.Executable),
		}
	}

	var tempPath string
	if sk.Validator.UsesTemp {
		f, err := os.CreateTemp("", "configura-validate-*.conf")
		if err != nil {
			return ValidationResult{Available: true, Tool: sk.Validator.Executable, Version: ver, Err: err}
		}
		tempPath = f.Name()
		defer os.Remove(tempPath)
		if _, err := f.Write(content); err != nil {
			_ = f.Close()
			return ValidationResult{Available: true, Tool: sk.Validator.Executable, Version: ver, Err: err}
		}
		_ = f.Close()
	}

	args := make([]string, len(sk.Validator.CheckArgs))
	for i, a := range sk.Validator.CheckArgs {
		if a == "{file}" {
			args[i] = tempPath
		} else {
			args[i] = a
		}
	}

	tctx, cancel := context.WithTimeout(ctx, defaultValidationTimeout)
	defer cancel()

	stdout, stderr, exitCode, err := runner.Run(tctx, sk.Validator.Executable, args...)
	combined := strings.TrimSpace(string(stdout) + "\n" + string(stderr))
	return ValidationResult{
		Available:   true,
		Tool:        sk.Validator.Executable,
		CommandLine: sk.Validator.Executable + " " + strings.Join(args, " "),
		Version:     ver,
		Passed:      err == nil && exitCode == 0,
		ExitCode:    exitCode,
		Output:      combined,
		Err:         err,
	}
}
