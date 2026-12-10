package wine

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PrefixConfig holds configuration for a Wine prefix.
type PrefixConfig struct {
	// Name is the application name used to derive the prefix directory slug.
	Name string
	// BaseDir is the base directory for prefixes (default: ~/.local/share/exe2app/prefixes).
	BaseDir string
	// Arch is the Wine architecture: "win32" or "win64".
	Arch string
}

// Prefix represents an isolated Wine prefix.
type Prefix struct {
	// Path is the absolute path to the prefix directory.
	Path string
	// Arch is the Wine architecture (win32 or win64).
	Arch string
	// Env is the base environment variables for Wine commands in this prefix.
	Env []string
}

// DefaultBaseDir returns the default prefix base directory.
func DefaultBaseDir() (string, error) {
	home := getHomeDir()
	if home == "" {
		return "", fmt.Errorf("wine: cannot determine home directory")
	}
	return filepath.Join(home, ".local", "share", "exe2app", "prefixes"), nil
}

// getHomeDir returns the user's home directory, preferring HOME env var for testability.
func getHomeDir() string {
	if home := os.Getenv("HOME"); home != "" {
		return home
	}
	home, _ := os.UserHomeDir()
	return home
}

// NewPrefix creates or locates an isolated Wine prefix.
func NewPrefix(cfg PrefixConfig, runner CommandRunner, tools *HostTools) (*Prefix, error) {
	baseDir := cfg.BaseDir
	if baseDir == "" {
		var err error
		baseDir, err = DefaultBaseDir()
		if err != nil {
			return nil, err
		}
	}

	slug := SlugFromName(cfg.Name)
	if slug == "" {
		return nil, fmt.Errorf("wine: cannot derive slug from name %q", cfg.Name)
	}

	prefixPath := filepath.Join(baseDir, slug)

	arch := cfg.Arch
	if arch == "" {
		arch = "win64"
	}

	env := buildEnv(prefixPath, arch)

	p := &Prefix{
		Path: prefixPath,
		Arch: arch,
		Env:  env,
	}

	return p, nil
}

// Init initializes the Wine prefix if it doesn't already exist.
func (p *Prefix) Init(runner CommandRunner, tools *HostTools) error {
	// Check if the prefix is already initialized by looking for system.reg
	regPath := filepath.Join(p.Path, "system.reg")
	if _, err := os.Stat(regPath); err == nil {
		return nil // already initialized
	}

	if err := os.MkdirAll(p.Path, 0755); err != nil {
		return fmt.Errorf("wine: creating prefix dir: %w", err)
	}

	if err := runner.RunWithEnv(p.Env, tools.Wine, "wineboot", "--init"); err != nil {
		return fmt.Errorf("wine: initializing prefix: %w", err)
	}

	return nil
}

// RunWinetricks runs the given winetricks verbs in this prefix.
func (p *Prefix) RunWinetricks(runner CommandRunner, tools *HostTools, verbs []string) error {
	if len(verbs) == 0 {
		return nil
	}
	if tools.Winetricks == "" {
		return fmt.Errorf("wine: winetricks is required but not found. Install with: sudo apt install winetricks")
	}

	args := append([]string{}, verbs...)
	if err := runner.RunWithEnv(p.Env, tools.Winetricks, args...); err != nil {
		return fmt.Errorf("wine: winetricks %s: %w", strings.Join(verbs, " "), err)
	}
	return nil
}

// DLLOverridesString builds a WINEDLLOVERRIDES string from a map.
// Example: {"d3d11": "native,builtin", "dxgi": "native"} → "d3d11=native,builtin;dxgi=native"
func DLLOverridesString(overrides map[string]string) string {
	if len(overrides) == 0 {
		return ""
	}
	var parts []string
	for dll, mode := range overrides {
		parts = append(parts, fmt.Sprintf("%s=%s", dll, mode))
	}
	return strings.Join(parts, ";")
}

// LauncherEnv returns the full environment for a launcher script,
// including WINEDLLOVERRIDES and any extra env vars from recipes.
func (p *Prefix) LauncherEnv(dllOverrides map[string]string, extraEnv map[string]string) []string {
	env := make([]string, len(p.Env))
	copy(env, p.Env)

	if dllStr := DLLOverridesString(dllOverrides); dllStr != "" {
		env = append(env, "WINEDLLOVERRIDES="+dllStr)
	}

	for k, v := range extraEnv {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}

	return env
}

func buildEnv(prefixPath, arch string) []string {
	wineArch := "win64"
	if arch == "win32" {
		wineArch = "win32"
	}
	return []string{
		"WINEPREFIX=" + prefixPath,
		"WINEARCH=" + wineArch,
		"HOME=" + os.Getenv("HOME"),
		"PATH=" + os.Getenv("PATH"),
	}
}
