package bundle

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// AppImageConfig holds configuration for building an AppImage.
type AppImageConfig struct {
	// Name is the application display name.
	Name string
	// Slug is the filesystem-safe identifier.
	Slug string
	// ExePath is the absolute path to the Windows .exe file.
	ExePath string
	// IconPath is the absolute path to the icon file.
	IconPath string
	// PrefixPath is the absolute path to the Wine prefix directory.
	PrefixPath string
	// LauncherPath is the path to the launcher script.
	LauncherPath string
	// DesktopPath is the path to the .desktop file.
	DesktopPath string
	// OutputDir is the directory to write the AppImage to.
	OutputDir string
	// AppImageTool is the path to the appimagetool binary.
	AppImageTool string
}

// AppImageResult holds the result of an AppImage build.
type AppImageResult struct {
	// Path is the path to the generated AppImage file.
	Path string
}

// BuildAppImage assembles an AppDir and invokes appimagetool.
func BuildAppImage(cfg AppImageConfig) (*AppImageResult, error) {
	if cfg.AppImageTool == "" {
		return nil, fmt.Errorf("bundle: appimagetool not found. Install with: sudo apt install appimagetool")
	}

	// Create AppDir structure.
	appDir := filepath.Join(cfg.OutputDir, fmt.Sprintf("%s.AppDir", cfg.Slug))
	if err := os.RemoveAll(appDir); err != nil {
		return nil, fmt.Errorf("bundle: cleaning AppDir: %w", err)
	}
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return nil, fmt.Errorf("bundle: creating AppDir: %w", err)
	}

	// Copy AppRun (launcher script).
	appRunPath := filepath.Join(appDir, "AppRun")
	if err := copyFile(cfg.LauncherPath, appRunPath); err != nil {
		return nil, fmt.Errorf("bundle: copying AppRun: %w", err)
	}
	if err := os.Chmod(appRunPath, 0755); err != nil {
		return nil, fmt.Errorf("bundle: chmod AppRun: %w", err)
	}

	// Copy .desktop file.
	desktopName := fmt.Sprintf("exe2app-%s.desktop", cfg.Slug)
	appDesktopPath := filepath.Join(appDir, desktopName)
	if err := copyFile(cfg.DesktopPath, appDesktopPath); err != nil {
		return nil, fmt.Errorf("bundle: copying .desktop: %w", err)
	}

	// Copy icon.
	iconExt := filepath.Ext(cfg.IconPath)
	appIconPath := filepath.Join(appDir, cfg.Slug+iconExt)
	if err := copyFile(cfg.IconPath, appIconPath); err != nil {
		return nil, fmt.Errorf("bundle: copying icon: %w", err)
	}

	// Copy the Windows .exe into the AppDir.
	exeName := filepath.Base(cfg.ExePath)
	appExePath := filepath.Join(appDir, exeName)
	if err := copyFile(cfg.ExePath, appExePath); err != nil {
		return nil, fmt.Errorf("bundle: copying exe: %w", err)
	}

	// Copy the Wine prefix directory into the AppDir.
	appPrefixDir := filepath.Join(appDir, "prefix")
	if err := copyDir(cfg.PrefixPath, appPrefixDir); err != nil {
		return nil, fmt.Errorf("bundle: copying prefix: %w", err)
	}

	// Invoke appimagetool.
	outputAppImage := filepath.Join(cfg.OutputDir, fmt.Sprintf("%s-x86_64.AppImage", cfg.Name))
	cmd := exec.Command(cfg.AppImageTool, appDir, outputAppImage)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("bundle: appimagetool failed: %w", err)
	}

	return &AppImageResult{Path: outputAppImage}, nil
}

// copyFile copies a file from src to dst.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}

	return out.Close()
}

// copyDir recursively copies a directory from src to dst.
func copyDir(src, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dst, srcInfo.Mode()); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}
