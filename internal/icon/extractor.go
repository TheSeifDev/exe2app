// Package icon extracts icons from Windows PE executables.
package icon

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
)

// ExtractResult holds the result of an icon extraction attempt.
type ExtractResult struct {
	// Path is the path to the extracted/generated icon file.
	Path string
	// Source describes where the icon came from: "extracted" or "fallback".
	Source string
}

// Extract attempts to extract an icon from the given .exe file.
// It uses wrestool/icotool if available, otherwise generates a fallback PNG.
// The output icon is written to outputDir with the given base name.
func Extract(exePath, outputDir, baseName string, wrestool, icotool string) (*ExtractResult, error) {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("icon: creating output dir: %w", err)
	}

	// Try extraction with wrestool + icotool if both are available.
	if wrestool != "" && icotool != "" {
		icoPath := filepath.Join(outputDir, baseName+".ico")
		pngPath := filepath.Join(outputDir, baseName+".png")

		if err := extractWithIcoutils(exePath, icoPath, pngPath, wrestool, icotool); err == nil {
			return &ExtractResult{Path: pngPath, Source: "extracted"}, nil
		}
		// Clean up partial files on failure.
		os.Remove(icoPath)
		os.Remove(pngPath)
	}

	// Generate fallback PNG.
	pngPath := filepath.Join(outputDir, baseName+".png")
	if err := generateFallbackPNG(pngPath); err != nil {
		return nil, fmt.Errorf("icon: generating fallback: %w", err)
	}

	return &ExtractResult{Path: pngPath, Source: "fallback"}, nil
}

// extractWithIcoutils extracts an icon from a PE file using wrestool and icotool.
func extractWithIcoutils(exePath, icoPath, pngPath, wrestool, icotool string) error {
	// wrestool -x --type=14 -O <icoPath> <exePath>
	// Type 14 = RT_GROUP_ICON
	cmd := exec.Command(wrestool, "-x", "--type=14", "-O", icoPath, exePath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("wrestool: %s: %w", string(out), err)
	}

	// Verify the .ico was created.
	if _, err := os.Stat(icoPath); err != nil {
		return fmt.Errorf("wrestool did not produce output file: %w", err)
	}

	// icotool -x -o <pngPath> <icoPath>
	cmd = exec.Command(icotool, "-x", "-o", pngPath, icoPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("icotool: %s: %w", string(out), err)
	}

	if _, err := os.Stat(pngPath); err != nil {
		return fmt.Errorf("icotool did not produce output file: %w", err)
	}

	return nil
}

// generateFallbackPNG creates a simple 64x64 PNG icon with a wine-bottle-inspired
// design: a dark background with a centered "W" letter shape.
func generateFallbackPNG(path string) error {
	const size = 64
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	bg := color.RGBA{R: 0x2D, G: 0x2D, B: 0x44, A: 0xFF}
	fg := color.RGBA{R: 0x8B, G: 0x5C, B: 0xF6, A: 0xFF}

	// Fill background.
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, bg)
		}
	}

	// Draw a rounded-rect border.
	border := 3
	for y := border; y < size-border; y++ {
		for x := border; x < size-border; x++ {
			if y == border || y == size-border-1 || x == border || x == size-border-1 {
				img.Set(x, y, fg)
			}
		}
	}

	// Draw a "W" shape in the center.
	drawW(img, fg, size)

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return png.Encode(f, img)
}

// drawW draws a stylized "W" letter on the image.
func drawW(img *image.RGBA, c color.Color, size int) {
	// W is drawn as a series of diagonal lines.
	center := size / 2
	top := size / 4
	bottom := size * 3 / 4
	thickness := 3

	// Left stroke: top-left to center-bottom
	drawLine(img, c, center/2, top, center, bottom, thickness)
	// Left-center stroke: center-bottom to center-top
	drawLine(img, c, center, bottom, center, top+4, thickness)
	// Right-center stroke: center-top to center-bottom
	drawLine(img, c, center, top+4, center+center/2, bottom, thickness)

	// Simplified: draw a block "W" instead for clarity.
	// Clear the diagonals and use block pixels.
	w := size
	h := size
	left := w / 5
	right := w * 4 / 5
	t := h / 5
	b := h * 4 / 5
	mid := w / 2

	// Reset center area
	for y := t - 2; y < b+2; y++ {
		for x := left - 2; x < right+2; x++ {
			if x >= 0 && x < w && y >= 0 && y < h {
				img.Set(x, y, color.RGBA{R: 0x2D, G: 0x2D, B: 0x44, A: 0xFF})
			}
		}
	}

	// Draw W as vertical bars connected at bottom
	barWidth := thickness
	// Left vertical bar
	fillRect(img, c, left, t, barWidth, b-t)
	// Left-center diagonal (approximated as steps)
	drawThickLine(img, c, left+barWidth, b, mid, t+((b-t)/3), barWidth)
	// Right-center diagonal
	drawThickLine(img, c, mid, t+((b-t)/3), right-barWidth, b, barWidth)
	// Right vertical bar
	fillRect(img, c, right-barWidth, t, barWidth, b-t)
}

func fillRect(img *image.RGBA, c color.Color, x, y, w, h int) {
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			px, py := x+dx, y+dy
			if px >= 0 && px < img.Bounds().Dx() && py >= 0 && py < img.Bounds().Dy() {
				img.Set(px, py, c)
			}
		}
	}
}

func drawLine(img *image.RGBA, c color.Color, x0, y0, x1, y1, thickness int) {
	// Bresenham's line algorithm
	dx := abs(x1 - x0)
	dy := -abs(y1 - y0)
	sx := 1
	if x0 >= x1 {
		sx = -1
	}
	sy := 1
	if y0 >= y1 {
		sy = -1
	}
	err := dx + dy

	for {
		for ty := -thickness / 2; ty <= thickness/2; ty++ {
			for tx := -thickness / 2; tx <= thickness/2; tx++ {
				px, py := x0+tx, y0+ty
				if px >= 0 && px < img.Bounds().Dx() && py >= 0 && py < img.Bounds().Dy() {
					img.Set(px, py, c)
				}
			}
		}
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func drawThickLine(img *image.RGBA, c color.Color, x0, y0, x1, y1, thickness int) {
	drawLine(img, c, x0, y0, x1, y1, thickness)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
