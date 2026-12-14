package bundle

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestGenerateDesktop_TerminalAndCategories(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	cases := []struct {
		name           string
		cfg            DesktopConfig
		wantTerminal   string
		wantCategories string
	}{
		{
			name: "gui default",
			cfg: DesktopConfig{
				Name:       "GUI App",
				Slug:       "gui-app",
				ExePath:    "/opt/gui.exe",
				IconPath:   "/opt/gui.png",
				PrefixPath: filepath.Join(home, "prefix"),
				WineArch:   "win64",
				Terminal:   false,
			},
			wantTerminal:   "Terminal=false",
			wantCategories: "Categories=Game;",
		},
		{
			name: "terminal enabled",
			cfg: DesktopConfig{
				Name:       "CLI Tool",
				Slug:       "cli-tool",
				ExePath:    "/opt/cli.exe",
				IconPath:   "/opt/cli.png",
				PrefixPath: filepath.Join(home, "prefix"),
				WineArch:   "win64",
				Terminal:   true,
			},
			wantTerminal:   "Terminal=true",
			wantCategories: "Categories=Utility;",
		},
		{
			name: "custom categories",
			cfg: DesktopConfig{
				Name:       "Dev Tool",
				Slug:       "dev-tool",
				ExePath:    "/opt/dev.exe",
				PrefixPath: filepath.Join(home, "prefix"),
				WineArch:   "win64",
				Terminal:   true,
				Categories: "Development;Utility;",
			},
			wantTerminal:   "Terminal=true",
			wantCategories: "Categories=Development;Utility;",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := GenerateDesktop(tc.cfg)
			if err != nil {
				t.Fatalf("GenerateDesktop failed: %v", err)
			}

			data, err := os.ReadFile(res.DesktopPath)
			if err != nil {
				t.Fatalf("reading desktop file: %v", err)
			}
			content := string(data)

			for _, want := range []string{
				"[Desktop Entry]",
				"Type=Application",
				"Name=" + tc.cfg.Name,
				tc.wantTerminal,
				tc.wantCategories,
			} {
				if !strings.Contains(content, want) {
					t.Errorf("desktop file missing %q\ngot:\n%s", want, content)
				}
			}
		})
	}
}

func TestGenerateDesktop_DefaultIconFallback(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	res, err := GenerateDesktop(DesktopConfig{
		Name:       "No Icon App",
		Slug:       "no-icon-app",
		ExePath:    "/opt/app.exe",
		PrefixPath: filepath.Join(home, "prefix"),
		WineArch:   "win64",
	})
	if err != nil {
		t.Fatalf("GenerateDesktop failed: %v", err)
	}

	data, err := os.ReadFile(res.DesktopPath)
	if err != nil {
		t.Fatalf("reading desktop file: %v", err)
	}
	if !strings.Contains(string(data), "Icon=application-x-executable") {
		t.Errorf("expected fallback Icon=application-x-executable, got:\n%s", string(data))
	}
}

func TestGenerateDesktop_ExecQuotingWithSpaces(t *testing.T) {
	home := filepath.Join(t.TempDir(), "user home")
	t.Setenv("HOME", home)

	res, err := GenerateDesktop(DesktopConfig{
		Name:       "Space App",
		Slug:       "space-app",
		ExePath:    "/opt/app.exe",
		PrefixPath: filepath.Join(home, "prefix"),
		WineArch:   "win64",
	})
	if err != nil {
		t.Fatalf("GenerateDesktop failed: %v", err)
	}

	data, err := os.ReadFile(res.DesktopPath)
	if err != nil {
		t.Fatalf("reading desktop file: %v", err)
	}
	expectedExec := `Exec="` + filepath.ToSlash(res.LauncherPath) + `"`
	if !strings.Contains(string(data), expectedExec) {
		t.Errorf("expected %q in desktop file, got:\n%s", expectedExec, string(data))
	}
}

func TestGenerateDesktop_LauncherPermissions(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	res, err := GenerateDesktop(DesktopConfig{
		Name:       "Perm App",
		Slug:       "perm-app",
		ExePath:    "/opt/perm.exe",
		PrefixPath: filepath.Join(home, "prefix"),
		WineArch:   "win64",
	})
	if err != nil {
		t.Fatalf("GenerateDesktop failed: %v", err)
	}

	info, err := os.Stat(res.LauncherPath)
	if err != nil {
		t.Fatalf("stat launcher: %v", err)
	}
	if info.Size() == 0 {
		t.Error("launcher script should not be empty")
	}
	if runtime.GOOS != "windows" {
		if perm := info.Mode().Perm(); perm != 0755 {
			t.Errorf("launcher permissions = %o, want 0755", perm)
		}
	}
}

func TestShouldUseTerminal(t *testing.T) {
	cases := []struct {
		exePath   string
		subsystem string
		want      bool
	}{
		{"/opt/tool.exe", "CUI", true},
		{"/opt/app.exe", "GUI", false},
		{"/opt/MySetup.exe", "GUI", true},
		{"/opt/installer_x64.exe", "GUI", true},
		{"/opt/uninstall.exe", "GUI", false},
	}

	for _, tc := range cases {
		if got := ShouldUseTerminal(tc.exePath, tc.subsystem); got != tc.want {
			t.Errorf("ShouldUseTerminal(%q, %q) = %v, want %v", tc.exePath, tc.subsystem, got, tc.want)
		}
	}
}
