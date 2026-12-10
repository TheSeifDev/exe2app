package wine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotPrefix(t *testing.T) {
	dir := t.TempDir()
	runner := &MockRunner{}

	// Create test directory structure
	programFiles := filepath.Join(dir, "drive_c", "Program Files")
	programFilesX86 := filepath.Join(dir, "drive_c", "Program Files (x86)")
	usersDir := filepath.Join(dir, "drive_c", "users", "testuser", "AppData")

	os.MkdirAll(programFiles, 0755)
	os.MkdirAll(programFilesX86, 0755)
	os.MkdirAll(usersDir, 0755)

	// Create test executables
	exe1 := filepath.Join(programFiles, "TestApp", "app.exe")
	exe2 := filepath.Join(programFilesX86, "Helper", "helper.exe")
	exe3 := filepath.Join(usersDir, "Local", "app.exe")

	// Create parent directories
	os.MkdirAll(filepath.Dir(exe1), 0755)
	os.MkdirAll(filepath.Dir(exe2), 0755)
	os.MkdirAll(filepath.Dir(exe3), 0755)

	os.WriteFile(exe1, []byte("fake exe 1"), 0644)
	os.WriteFile(exe2, []byte("fake exe 2"), 0644)
	os.WriteFile(exe3, []byte("fake exe 3"), 0644)

	snapshot, err := SnapshotPrefix(dir, runner)
	if err != nil {
		t.Fatalf("SnapshotPrefix failed: %v", err)
	}

	if len(snapshot.Executables) != 3 {
		t.Errorf("Expected 3 executables, got %d", len(snapshot.Executables))
	}

	// Verify all executables were found
	if _, ok := snapshot.Executables[exe1]; !ok {
		t.Errorf("Expected to find %s", exe1)
	}
	if _, ok := snapshot.Executables[exe2]; !ok {
		t.Errorf("Expected to find %s", exe2)
	}
	if _, ok := snapshot.Executables[exe3]; !ok {
		t.Errorf("Expected to find %s", exe3)
	}
}

func TestDiscoverInstalledBinaries(t *testing.T) {
	dir := t.TempDir()
	runner := &MockRunner{}

	// Create initial structure
	programFiles := filepath.Join(dir, "drive_c", "Program Files", "TestApp")
	os.MkdirAll(programFiles, 0755)

	// Create initial executable
	exe1 := filepath.Join(programFiles, "app.exe")
	os.WriteFile(exe1, []byte("fake exe 1"), 0644)

	// Take snapshot
	before, err := SnapshotPrefix(dir, runner)
	if err != nil {
		t.Fatalf("SnapshotPrefix failed: %v", err)
	}

	// Simulate installation: add new executables
	exe2 := filepath.Join(programFiles, "newapp.exe")
	exe3 := filepath.Join(programFiles, "uninstall.exe") // Should be filtered
	os.WriteFile(exe2, []byte("fake exe 2"), 0644)
	os.WriteFile(exe3, []byte("fake exe 3"), 0644)

	// Discover new binaries
	installed, err := DiscoverInstalledBinaries(dir, before, runner)
	if err != nil {
		t.Fatalf("DiscoverInstalledBinaries failed: %v", err)
	}

	// Should find newapp.exe but not uninstall.exe
	if len(installed) != 1 {
		t.Errorf("Expected 1 installed binary, got %d: %v", len(installed), installed)
	}

	if len(installed) > 0 && installed[0] != exe2 {
		t.Errorf("Expected %s, got %s", exe2, installed[0])
	}
}

func TestIsUninstaller(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"/path/to/uninstall.exe", true},
		{"/path/to/unins000.exe", true},
		{"/path/to/Uninstall.exe", true},
		{"/path/to/app.exe", false},
		{"/path/to/setup.exe", false},
		{"/path/to/helper.exe", false},
	}

	for _, tt := range tests {
		result := isUninstaller(tt.path)
		if result != tt.expected {
			t.Errorf("isUninstaller(%s) = %v, expected %v", tt.path, result, tt.expected)
		}
	}
}

func TestFindPrimaryExecutable(t *testing.T) {
	dir := t.TempDir()

	// Create test executables with different characteristics
	programFiles := filepath.Join(dir, "Program Files", "MyApp")
	appData := filepath.Join(dir, "AppData", "MyApp")
	os.MkdirAll(programFiles, 0755)
	os.MkdirAll(appData, 0755)

	mainExe := filepath.Join(programFiles, "myapp.exe")
	helperExe := filepath.Join(programFiles, "helper.exe")
	updateExe := filepath.Join(appData, "update.exe")

	// Create files with different sizes
	os.WriteFile(mainExe, make([]byte, 15*1024*1024), 0644)  // 15MB
	os.WriteFile(helperExe, make([]byte, 1*1024*1024), 0644) // 1MB
	os.WriteFile(updateExe, make([]byte, 5*1024*1024), 0644) // 5MB

	executables := []string{mainExe, helperExe, updateExe}

	result := FindPrimaryExecutable(executables, "myapp")

	// Should prefer mainExe: matches name, in Program Files, large size
	if result != mainExe {
		t.Errorf("Expected %s, got %s", mainExe, result)
	}
}

func TestFindPrimaryExecutable_Empty(t *testing.T) {
	result := FindPrimaryExecutable([]string{}, "test")
	if result != "" {
		t.Errorf("Expected empty string for empty list, got %s", result)
	}
}

func TestFindPrimaryExecutable_Single(t *testing.T) {
	exe := "/path/to/app.exe"
	result := FindPrimaryExecutable([]string{exe}, "test")
	if result != exe {
		t.Errorf("Expected %s, got %s", exe, result)
	}
}
