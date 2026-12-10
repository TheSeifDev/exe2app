package icon

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestExtract_FallbackWhenNoTools(t *testing.T) {
	dir := t.TempDir()
	exePath := filepath.Join(dir, "test.exe")
	if err := os.WriteFile(exePath, []byte("fake exe"), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := Extract(exePath, dir, "test", "", "")
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	if result.Source != "fallback" {
		t.Errorf("expected source 'fallback', got %q", result.Source)
	}
	if result.Path == "" {
		t.Error("expected non-empty icon path")
	}

	// Verify the PNG is valid.
	f, err := os.Open(result.Path)
	if err != nil {
		t.Fatalf("opening fallback icon: %v", err)
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decoding fallback PNG: %v", err)
	}

	bounds := img.Bounds()
	if bounds.Dx() != 64 || bounds.Dy() != 64 {
		t.Errorf("expected 64x64 icon, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestExtract_FallbackWhenToolsFail(t *testing.T) {
	dir := t.TempDir()
	exePath := filepath.Join(dir, "test.exe")
	if err := os.WriteFile(exePath, []byte("fake exe"), 0644); err != nil {
		t.Fatal(err)
	}

	// Use non-existent tool paths — extraction should fail and fall back.
	result, err := Extract(exePath, dir, "test", "/nonexistent/wrestool", "/nonexistent/icotool")
	if err != nil {
		t.Fatalf("Extract should fall back, not error: %v", err)
	}

	if result.Source != "fallback" {
		t.Errorf("expected source 'fallback', got %q", result.Source)
	}
}

func TestGenerateFallbackPNG(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fallback.png")

	if err := generateFallbackPNG(path); err != nil {
		t.Fatalf("generateFallbackPNG failed: %v", err)
	}

	// Verify file exists and is a valid PNG.
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Size() == 0 {
		t.Error("generated PNG is empty")
	}

	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("png decode: %v", err)
	}

	// Verify it's an RGBA image.
	if _, ok := img.(*image.RGBA); !ok {
		t.Error("expected *image.RGBA")
	}
}

func TestExtract_CreatesOutputDir(t *testing.T) {
	dir := t.TempDir()
	outputDir := filepath.Join(dir, "subdir", "icons")
	exePath := filepath.Join(dir, "test.exe")
	if err := os.WriteFile(exePath, []byte("fake exe"), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := Extract(exePath, outputDir, "myicon", "", "")
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	if _, err := os.Stat(outputDir); err != nil {
		t.Errorf("output dir not created: %v", err)
	}
	if _, err := os.Stat(result.Path); err != nil {
		t.Errorf("icon file not created: %v", err)
	}
}

func TestExtract_FallbackPNGIsNonZero(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.png")

	if err := generateFallbackPNG(path); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	// A 64x64 RGBA PNG should be at least a few hundred bytes.
	if len(data) < 100 {
		t.Errorf("fallback PNG suspiciously small: %d bytes", len(data))
	}
}
