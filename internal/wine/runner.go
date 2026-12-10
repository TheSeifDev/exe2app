// Package wine provides Wine prefix management and command execution.
package wine

import (
	"fmt"
	"os/exec"
	"strings"
)

// CommandRunner abstracts command execution for testing.
type CommandRunner interface {
	// Run executes a command and returns an error if it fails.
	Run(cmd string, args ...string) error
	// Output executes a command and returns its stdout.
	Output(cmd string, args ...string) ([]byte, error)
	// RunWithEnv executes a command with custom environment variables.
	RunWithEnv(env []string, cmd string, args ...string) error
}

// ExecRunner implements CommandRunner using os/exec.
type ExecRunner struct{}

// NewExecRunner creates a new ExecRunner.
func NewExecRunner() *ExecRunner {
	return &ExecRunner{}
}

// Run executes a command and returns an error if it fails.
func (r *ExecRunner) Run(cmd string, args ...string) error {
	c := exec.Command(cmd, args...)
	c.Stderr = nil
	return c.Run()
}

// Output executes a command and returns its stdout.
func (r *ExecRunner) Output(cmd string, args ...string) ([]byte, error) {
	c := exec.Command(cmd, args...)
	return c.Output()
}

// RunWithEnv executes a command with custom environment variables.
func (r *ExecRunner) RunWithEnv(env []string, cmd string, args ...string) error {
	c := exec.Command(cmd, args...)
	c.Env = env
	return c.Run()
}

// HostTools holds paths to required external tools.
type HostTools struct {
	Wine         string
	Winetricks   string
	Wrestool     string
	Icotool      string
	Appimagetool string
}

// DetectHostTools checks for required external binaries and returns actionable
// error messages with Ubuntu apt install instructions when missing.
func DetectHostTools(runner CommandRunner, requireWinetricks bool) (*HostTools, error) {
	tools := &HostTools{}

	// Wine is always required
	wine, err := exec.LookPath("wine")
	if err != nil {
		return nil, fmt.Errorf("wine not found in PATH. Install with: sudo apt install wine")
	}
	tools.Wine = wine

	// Winetricks is optional but may be required by recipes
	if requireWinetricks {
		winetricks, err := exec.LookPath("winetricks")
		if err != nil {
			return nil, fmt.Errorf("winetricks not found in PATH. Install with: sudo apt install winetricks")
		}
		tools.Winetricks = winetricks
	}

	// wrestool and icotool are optional for icon extraction
	if wrestool, err := exec.LookPath("wrestool"); err == nil {
		tools.Wrestool = wrestool
	}
	if icotool, err := exec.LookPath("icotool"); err == nil {
		tools.Icotool = icotool
	}

	// appimagetool is optional for AppImage creation
	if appimagetool, err := exec.LookPath("appimagetool"); err == nil {
		tools.Appimagetool = appimagetool
	}

	return tools, nil
}

// SlugFromName converts an app name to a filesystem-safe slug.
func SlugFromName(name string) string {
	// Replace non-alphanumeric characters with hyphens
	var result strings.Builder
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			result.WriteRune(r)
		} else {
			result.WriteRune('-')
		}
	}
	// Collapse multiple hyphens
	slug := result.String()
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}
	return strings.Trim(slug, "-")
}
