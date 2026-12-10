package wine

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// MockRunner records commands for testing without requiring real Wine.
type MockRunner struct {
	Commands []MockCommand
	// ErrFunc can be set to return errors for specific commands.
	ErrFunc func(cmd string, args []string) error
	// OutputFunc can be set to return custom output for specific commands.
	OutputFunc func(cmd string, args ...string) ([]byte, error)
}

// MockCommand records a single command invocation.
type MockCommand struct {
	Cmd  string
	Args []string
	Env  []string
}

func (m *MockRunner) Run(cmd string, args ...string) error {
	m.Commands = append(m.Commands, MockCommand{Cmd: cmd, Args: args})
	if m.ErrFunc != nil {
		return m.ErrFunc(cmd, args)
	}
	return nil
}

func (m *MockRunner) Output(cmd string, args ...string) ([]byte, error) {
	m.Commands = append(m.Commands, MockCommand{Cmd: cmd, Args: args})
	if m.OutputFunc != nil {
		return m.OutputFunc(cmd, args...)
	}
	if m.ErrFunc != nil {
		return nil, m.ErrFunc(cmd, args)
	}
	return []byte("mock output"), nil
}

func (m *MockRunner) RunWithEnv(env []string, cmd string, args ...string) error {
	m.Commands = append(m.Commands, MockCommand{Cmd: cmd, Args: args, Env: env})
	if m.ErrFunc != nil {
		return m.ErrFunc(cmd, args)
	}
	return nil
}

func (m *MockRunner) FindCommand(cmd string) *MockCommand {
	for i := range m.Commands {
		if m.Commands[i].Cmd == cmd {
			return &m.Commands[i]
		}
	}
	return nil
}

func (m *MockRunner) FindCommandWithArg(cmd, arg string) *MockCommand {
	for i := range m.Commands {
		if m.Commands[i].Cmd == cmd {
			for _, a := range m.Commands[i].Args {
				if a == arg {
					return &m.Commands[i]
				}
			}
		}
	}
	return nil
}

func TestSlugFromName(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"MyApp", "myapp"},
		{"My App", "my-app"},
		{"My  App", "my-app"},
		{"app.exe", "app-exe"},
		{"  --hello--  ", "hello"},
		{"Hello_World!", "hello-world"},
		{"simple", "simple"},
		{"UPPER", "upper"},
		{"with.dots.here", "with-dots-here"},
	}
	for _, tt := range tests {
		got := SlugFromName(tt.input)
		if got != tt.want {
			t.Errorf("SlugFromName(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestDLLOverridesString(t *testing.T) {
	tests := []struct {
		overrides map[string]string
		wantParts []string
	}{
		{nil, nil},
		{map[string]string{}, nil},
		{map[string]string{"d3d11": "native,builtin"}, []string{"d3d11=native,builtin"}},
	}
	for _, tt := range tests {
		got := DLLOverridesString(tt.overrides)
		if tt.wantParts == nil {
			if got != "" {
				t.Errorf("DLLOverridesString(%v) = %q, want empty", tt.overrides, got)
			}
			continue
		}
		for _, part := range tt.wantParts {
			if !strings.Contains(got, part) {
				t.Errorf("DLLOverridesString(%v) = %q, missing %q", tt.overrides, got, part)
			}
		}
	}
}

func TestNewPrefix(t *testing.T) {
	dir := t.TempDir()
	runner := &MockRunner{}
	tools := &HostTools{Wine: "/usr/bin/wine"}

	p, err := NewPrefix(PrefixConfig{
		Name:    "TestApp",
		BaseDir: dir,
		Arch:    "win64",
	}, runner, tools)
	if err != nil {
		t.Fatalf("NewPrefix failed: %v", err)
	}

	expectedPath := filepath.Join(dir, "testapp")
	if p.Path != expectedPath {
		t.Errorf("prefix path = %q, want %q", p.Path, expectedPath)
	}
	if p.Arch != "win64" {
		t.Errorf("prefix arch = %q, want win64", p.Arch)
	}

	// Check env contains WINEPREFIX and WINEARCH.
	hasPrefix := false
	hasArch := false
	for _, e := range p.Env {
		if strings.HasPrefix(e, "WINEPREFIX=") {
			hasPrefix = true
		}
		if strings.HasPrefix(e, "WINEARCH=win64") {
			hasArch = true
		}
	}
	if !hasPrefix {
		t.Error("env missing WINEPREFIX")
	}
	if !hasArch {
		t.Error("env missing WINEARCH=win64")
	}
}

func TestNewPrefix_Win32(t *testing.T) {
	dir := t.TempDir()
	runner := &MockRunner{}
	tools := &HostTools{Wine: "/usr/bin/wine"}

	p, err := NewPrefix(PrefixConfig{
		Name:    "OldGame",
		BaseDir: dir,
		Arch:    "win32",
	}, runner, tools)
	if err != nil {
		t.Fatalf("NewPrefix failed: %v", err)
	}

	for _, e := range p.Env {
		if e == "WINEARCH=win32" {
			return
		}
	}
	t.Error("expected WINEARCH=win32 in env")
}

func TestNewPrefix_DefaultArch(t *testing.T) {
	dir := t.TempDir()
	runner := &MockRunner{}
	tools := &HostTools{Wine: "/usr/bin/wine"}

	p, err := NewPrefix(PrefixConfig{
		Name:    "TestApp",
		BaseDir: dir,
	}, runner, tools)
	if err != nil {
		t.Fatalf("NewPrefix failed: %v", err)
	}

	if p.Arch != "win64" {
		t.Errorf("default arch = %q, want win64", p.Arch)
	}
}

func TestNewPrefix_EmptyName(t *testing.T) {
	dir := t.TempDir()
	runner := &MockRunner{}
	tools := &HostTools{Wine: "/usr/bin/wine"}

	_, err := NewPrefix(PrefixConfig{
		Name:    "---",
		BaseDir: dir,
	}, runner, tools)
	if err == nil {
		t.Error("expected error for empty slug")
	}
}

func TestPrefix_Init(t *testing.T) {
	dir := t.TempDir()
	runner := &MockRunner{}
	tools := &HostTools{Wine: "/usr/bin/wine"}

	p, err := NewPrefix(PrefixConfig{
		Name:    "TestApp",
		BaseDir: dir,
		Arch:    "win64",
	}, runner, tools)
	if err != nil {
		t.Fatalf("NewPrefix failed: %v", err)
	}

	if err := p.Init(runner, tools); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Should have called wine wineboot --init
	cmd := runner.FindCommandWithArg("/usr/bin/wine", "wineboot")
	if cmd == nil {
		t.Fatal("expected wine wineboot --init command")
	}
	if len(cmd.Args) < 2 || cmd.Args[0] != "wineboot" || cmd.Args[1] != "--init" {
		t.Errorf("unexpected args: %v", cmd.Args)
	}

	// Verify env was passed
	hasWinePrefix := false
	for _, e := range cmd.Env {
		if strings.HasPrefix(e, "WINEPREFIX=") {
			hasWinePrefix = true
		}
	}
	if !hasWinePrefix {
		t.Error("wineboot command missing WINEPREFIX env")
	}

	// Prefix dir should exist
	if _, err := os.Stat(p.Path); err != nil {
		t.Errorf("prefix dir not created: %v", err)
	}
}

func TestPrefix_Init_AlreadyInitialized(t *testing.T) {
	dir := t.TempDir()
	runner := &MockRunner{}
	tools := &HostTools{Wine: "/usr/bin/wine"}

	p, err := NewPrefix(PrefixConfig{
		Name:    "TestApp",
		BaseDir: dir,
	}, runner, tools)
	if err != nil {
		t.Fatalf("NewPrefix failed: %v", err)
	}

	// Simulate an already-initialized prefix by creating system.reg
	if err := os.MkdirAll(p.Path, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.Path, "system.reg"), []byte("mock"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := p.Init(runner, tools); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Should NOT have called wineboot since prefix already exists
	if len(runner.Commands) != 0 {
		t.Errorf("expected no commands for already-initialized prefix, got %d", len(runner.Commands))
	}
}

func TestPrefix_Init_Failure(t *testing.T) {
	dir := t.TempDir()
	runner := &MockRunner{
		ErrFunc: func(cmd string, args []string) error {
			return fmt.Errorf("mock wine failure")
		},
	}
	tools := &HostTools{Wine: "/usr/bin/wine"}

	p, err := NewPrefix(PrefixConfig{
		Name:    "TestApp",
		BaseDir: dir,
	}, runner, tools)
	if err != nil {
		t.Fatalf("NewPrefix failed: %v", err)
	}

	err = p.Init(runner, tools)
	if err == nil {
		t.Error("expected error from Init when wine fails")
	}
	if !strings.Contains(err.Error(), "initializing prefix") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestPrefix_RunWinetricks(t *testing.T) {
	dir := t.TempDir()
	runner := &MockRunner{}
	tools := &HostTools{
		Wine:       "/usr/bin/wine",
		Winetricks: "/usr/bin/winetricks",
	}

	p, err := NewPrefix(PrefixConfig{
		Name:    "TestApp",
		BaseDir: dir,
	}, runner, tools)
	if err != nil {
		t.Fatalf("NewPrefix failed: %v", err)
	}

	err = p.RunWinetricks(runner, tools, []string{"vcrun2022", "dotnet48"})
	if err != nil {
		t.Fatalf("RunWinetricks failed: %v", err)
	}

	cmd := runner.FindCommand("/usr/bin/winetricks")
	if cmd == nil {
		t.Fatal("expected winetricks command")
	}
	if len(cmd.Args) != 2 || cmd.Args[0] != "vcrun2022" || cmd.Args[1] != "dotnet48" {
		t.Errorf("unexpected winetricks args: %v", cmd.Args)
	}
}

func TestPrefix_RunWinetricks_NoVerbs(t *testing.T) {
	dir := t.TempDir()
	runner := &MockRunner{}
	tools := &HostTools{Wine: "/usr/bin/wine"}

	p, err := NewPrefix(PrefixConfig{
		Name:    "TestApp",
		BaseDir: dir,
	}, runner, tools)
	if err != nil {
		t.Fatalf("NewPrefix failed: %v", err)
	}

	err = p.RunWinetricks(runner, tools, nil)
	if err != nil {
		t.Fatalf("RunWinetricks with no verbs should succeed: %v", err)
	}
	if len(runner.Commands) != 0 {
		t.Error("expected no commands when no verbs given")
	}
}

func TestPrefix_RunWinetricks_MissingWinetricks(t *testing.T) {
	dir := t.TempDir()
	runner := &MockRunner{}
	tools := &HostTools{Wine: "/usr/bin/wine"} // No winetricks

	p, err := NewPrefix(PrefixConfig{
		Name:    "TestApp",
		BaseDir: dir,
	}, runner, tools)
	if err != nil {
		t.Fatalf("NewPrefix failed: %v", err)
	}

	err = p.RunWinetricks(runner, tools, []string{"vcrun2022"})
	if err == nil {
		t.Error("expected error when winetricks is missing")
	}
	if !strings.Contains(err.Error(), "winetricks") {
		t.Errorf("error should mention winetricks: %v", err)
	}
}

func TestPrefix_LauncherEnv(t *testing.T) {
	dir := t.TempDir()
	runner := &MockRunner{}
	tools := &HostTools{Wine: "/usr/bin/wine"}

	p, err := NewPrefix(PrefixConfig{
		Name:    "TestApp",
		BaseDir: dir,
		Arch:    "win64",
	}, runner, tools)
	if err != nil {
		t.Fatalf("NewPrefix failed: %v", err)
	}

	env := p.LauncherEnv(
		map[string]string{"d3d11": "native,builtin"},
		map[string]string{"MY_VAR": "hello"},
	)

	hasOverrides := false
	hasMyVar := false
	for _, e := range env {
		if strings.HasPrefix(e, "WINEDLLOVERRIDES=") {
			hasOverrides = true
			if !strings.Contains(e, "d3d11=native,builtin") {
				t.Errorf("WINEDLLOVERRIDES missing d3d11: %q", e)
			}
		}
		if e == "MY_VAR=hello" {
			hasMyVar = true
		}
	}
	if !hasOverrides {
		t.Error("missing WINEDLLOVERRIDES in launcher env")
	}
	if !hasMyVar {
		t.Error("missing MY_VAR in launcher env")
	}
}
