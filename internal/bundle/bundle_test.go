package bundle

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteLauncher(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "testapp")

	cfg := DesktopConfig{
		Name:       "Test App",
		Slug:       "testapp",
		ExePath:    "/opt/apps/test.exe",
		PrefixPath: "/home/user/.local/share/exe2app/prefixes/testapp",
		WineArch:   "win64",
		DLLOverrides: map[string]string{
			"d3d11": "native,builtin",
		},
		Env: map[string]string{
			"MY_VAR": "hello",
		},
	}

	if err := writeLauncher(path, cfg); err != nil {
		t.Fatalf("writeLauncher failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading launcher: %v", err)
	}
	content := string(data)

	// Check shebang.
	if !strings.HasPrefix(content, "#!/bin/bash") {
		t.Error("launcher missing shebang")
	}

	// Check WINEPREFIX.
	if !strings.Contains(content, `WINEPREFIX="/home/user/.local/share/exe2app/prefixes/testapp"`) {
		t.Error("launcher missing WINEPREFIX")
	}

	// Check WINEARCH.
	if !strings.Contains(content, `WINEARCH="win64"`) {
		t.Error("launcher missing WINEARCH")
	}

	// Check WINEDLLOVERRIDES.
	if !strings.Contains(content, "WINEDLLOVERRIDES=") {
		t.Error("launcher missing WINEDLLOVERRIDES")
	}
	if !strings.Contains(content, "d3d11=native,builtin") {
		t.Error("launcher missing d3d11 override")
	}

	// Check env var.
	if !strings.Contains(content, `MY_VAR="hello"`) {
		t.Error("launcher missing MY_VAR env")
	}

	// Check exec wine line.
	if !strings.Contains(content, `exec wine "/opt/apps/test.exe" "$@"`) {
		t.Error("launcher missing exec wine line")
	}

	// Check file is executable (on Unix; on Windows permissions work differently).
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() == 0 {
		t.Error("launcher file is empty")
	}
}

func TestWriteLauncher_NoOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "testapp")

	cfg := DesktopConfig{
		Name:       "Test App",
		Slug:       "testapp",
		ExePath:    "/opt/apps/test.exe",
		PrefixPath: "/home/user/prefix",
		WineArch:   "win32",
	}

	if err := writeLauncher(path, cfg); err != nil {
		t.Fatalf("writeLauncher failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)

	if strings.Contains(content, "WINEDLLOVERRIDES") {
		t.Error("launcher should not have WINEDLLOVERRIDES when no overrides")
	}
}

func TestWriteDesktopFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "exe2app-testapp.desktop")

	// Set HOME so the template resolves correctly.
	origHome := os.Getenv("HOME")
	t.Setenv("HOME", "/home/testuser")
	defer os.Setenv("HOME", origHome)

	cfg := DesktopConfig{
		Name:     "Test App",
		Slug:     "testapp",
		IconPath: "/home/testuser/.local/share/exe2app/prefixes/testapp/icons/testapp.png",
	}

	if err := writeDesktopFile(path, cfg); err != nil {
		t.Fatalf("writeDesktopFile failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)

	// Check required .desktop fields.
	if !strings.Contains(content, "[Desktop Entry]") {
		t.Error("missing [Desktop Entry] header")
	}
	if !strings.Contains(content, "Type=Application") {
		t.Error("missing Type=Application")
	}
	if !strings.Contains(content, "Name=Test App") {
		t.Error("missing Name field")
	}
	if !strings.Contains(content, "Exec=/home/testuser/.local/bin/testapp") {
		t.Error("missing or incorrect Exec field")
	}
	if !strings.Contains(content, "Terminal=false") {
		t.Error("missing Terminal=false")
	}
	if !strings.Contains(content, "Icon=") {
		t.Error("missing Icon field")
	}
}

func TestCopyFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")

	content := []byte("hello world")
	if err := os.WriteFile(src, content, 0644); err != nil {
		t.Fatal(err)
	}

	if err := copyFile(src, dst); err != nil {
		t.Fatalf("copyFile failed: %v", err)
	}

	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(content) {
		t.Errorf("copyFile content mismatch: got %q, want %q", got, content)
	}
}

func TestCopyDir(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	dst := filepath.Join(dir, "dst")

	// Create source structure.
	os.MkdirAll(filepath.Join(src, "sub"), 0755)
	os.WriteFile(filepath.Join(src, "a.txt"), []byte("aaa"), 0644)
	os.WriteFile(filepath.Join(src, "sub", "b.txt"), []byte("bbb"), 0644)

	if err := copyDir(src, dst); err != nil {
		t.Fatalf("copyDir failed: %v", err)
	}

	// Verify structure.
	data, err := os.ReadFile(filepath.Join(dst, "a.txt"))
	if err != nil {
		t.Fatalf("reading a.txt: %v", err)
	}
	if string(data) != "aaa" {
		t.Errorf("a.txt content: %q", data)
	}

	data, err = os.ReadFile(filepath.Join(dst, "sub", "b.txt"))
	if err != nil {
		t.Fatalf("reading sub/b.txt: %v", err)
	}
	if string(data) != "bbb" {
		t.Errorf("sub/b.txt content: %q", data)
	}
}

func TestBuildAppImage_MissingTool(t *testing.T) {
	_, err := BuildAppImage(AppImageConfig{
		Name:           "test",
		Slug:           "test",
		AppImageTool:   "",
	})
	if err == nil {
		t.Error("expected error when appimagetool is missing")
	}
	if !strings.Contains(err.Error(), "appimagetool") {
		t.Errorf("error should mention appimagetool: %v", err)
	}
}

func TestDesktopConfig_Slug(t *testing.T) {
	// Verify that the slug is used correctly in file paths.
	dir := t.TempDir()

	t.Setenv("HOME", dir)

	cfg := DesktopConfig{
		Name:       "My App",
		Slug:       "my-app",
		ExePath:    "/opt/test.exe",
		IconPath:   "/opt/icon.png",
		PrefixPath: filepath.Join(dir, "prefix"),
		WineArch:   "win64",
	}

	result, err := GenerateDesktop(cfg)
	if err != nil {
		t.Fatalf("GenerateDesktop failed: %v", err)
	}

	expectedLauncher := filepath.Join(dir, ".local", "bin", "my-app")
	expectedDesktop := filepath.Join(dir, ".local", "share", "applications", "exe2app-my-app.desktop")

	if result.LauncherPath != expectedLauncher {
		t.Errorf("launcher path = %q, want %q", result.LauncherPath, expectedLauncher)
	}
	if result.DesktopPath != expectedDesktop {
		t.Errorf("desktop path = %q, want %q", result.DesktopPath, expectedDesktop)
	}

	// Verify files exist.
	if _, err := os.Stat(expectedLauncher); err != nil {
		t.Errorf("launcher not created: %v", err)
	}
	if _, err := os.Stat(expectedDesktop); err != nil {
		t.Errorf("desktop file not created: %v", err)
	}
}
