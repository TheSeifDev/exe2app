package wine

import (
	"os"
	"path/filepath"
	"strings"
)

// BinarySnapshot captures the state of .exe files in a prefix before installation.
type BinarySnapshot struct {
	Executables map[string]int64 // path -> modtime
}

// SnapshotPrefix captures all .exe files in standard Windows installation directories.
func SnapshotPrefix(prefixPath string, runner CommandRunner) (*BinarySnapshot, error) {
	snapshot := &BinarySnapshot{
		Executables: make(map[string]int64),
	}

	// Standard Windows installation directories
	dirs := []string{
		filepath.Join(prefixPath, "drive_c", "Program Files"),
		filepath.Join(prefixPath, "drive_c", "Program Files (x86)"),
	}

	// Add user AppData directories
	usersDir := filepath.Join(prefixPath, "drive_c", "users")
	if entries, err := os.ReadDir(usersDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				appData := filepath.Join(usersDir, entry.Name(), "AppData")
				dirs = append(dirs, appData)
			}
		}
	}

	// Scan all directories for .exe files
	for _, dir := range dirs {
		snapshot.scanDirectory(dir)
	}

	return snapshot, nil
}

// scanDirectory recursively scans a directory for .exe files.
func (s *BinarySnapshot) scanDirectory(dir string) {
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip errors
		}
		if !info.IsDir() && strings.ToLower(filepath.Ext(path)) == ".exe" {
			s.Executables[path] = info.ModTime().Unix()
		}
		return nil
	})
}

// DiscoverInstalledBinaries finds newly installed or updated .exe files.
func DiscoverInstalledBinaries(prefixPath string, before *BinarySnapshot, runner CommandRunner) ([]string, error) {
	after, err := SnapshotPrefix(prefixPath, runner)
	if err != nil {
		return nil, err
	}

	var installed []string

	// Find new or updated executables
	for path, modtime := range after.Executables {
		beforeTime, existed := before.Executables[path]

		// New file or updated file
		if !existed || modtime > beforeTime {
			// Filter out uninstallers
			if !isUninstaller(path) {
				installed = append(installed, path)
			}
		}
	}

	return installed, nil
}

// isUninstaller checks if a path appears to be an uninstaller.
func isUninstaller(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	return strings.HasPrefix(base, "unins") ||
		strings.HasPrefix(base, "uninstall") ||
		strings.Contains(base, "uninstall.exe")
}

// FindPrimaryExecutable identifies the most likely main executable from a list.
// Heuristics: prefer files in Program Files, larger files, files with common app names.
func FindPrimaryExecutable(executables []string, appName string) string {
	if len(executables) == 0 {
		return ""
	}

	// Score each executable
	type scored struct {
		path  string
		score int
	}
	var candidates []scored

	for _, exe := range executables {
		score := 0
		base := strings.ToLower(filepath.Base(exe))

		// Prefer Program Files over AppData
		if strings.Contains(exe, "Program Files") {
			score += 10
		}

		// Prefer files matching app name
		if appName != "" && strings.Contains(base, strings.ToLower(appName)) {
			score += 20
		}

		// Prefer larger files (likely main binaries, not helpers)
		if info, err := os.Stat(exe); err == nil {
			if info.Size() > 10*1024*1024 { // > 10MB
				score += 5
			}
		}

		// Penalize common helper/utility patterns
		if strings.Contains(base, "helper") ||
			strings.Contains(base, "update") ||
			strings.Contains(base, "crash") {
			score -= 5
		}

		candidates = append(candidates, scored{path: exe, score: score})
	}

	// Return highest scoring candidate
	if len(candidates) > 0 {
		best := candidates[0]
		for _, c := range candidates[1:] {
			if c.score > best.score {
				best = c
			}
		}
		return best.path
	}

	return executables[0]
}
