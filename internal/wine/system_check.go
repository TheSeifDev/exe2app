package wine

import (
	"fmt"
	"os/exec"
	"strings"
)

// SystemCapabilities holds detected hardware and software capabilities.
type SystemCapabilities struct {
	VulkanAvailable bool
	VulkanVersion   string
	GPUInfo         string
	WebView2Needed  bool
	Recommendations []string
}

// DetectSystemCapabilities checks host system capabilities.
func DetectSystemCapabilities(runner CommandRunner) (*SystemCapabilities, error) {
	caps := &SystemCapabilities{
		Recommendations: []string{},
	}

	// Detect Vulkan support
	detectVulkan(caps, runner)

	// Detect GPU information
	detectGPU(caps, runner)

	return caps, nil
}

// detectVulkan checks if Vulkan is available on the system.
func detectVulkan(caps *SystemCapabilities, runner CommandRunner) {
	// Try vulkaninfo first
	if output, err := runner.Output("vulkaninfo", "--summary"); err == nil {
		caps.VulkanAvailable = true
		// Extract version from output
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.Contains(line, "Vulkan Instance Version") {
				caps.VulkanVersion = strings.TrimSpace(strings.TrimPrefix(line, "Vulkan Instance Version:"))
				break
			}
		}
		return
	}

	// Fallback: check for Vulkan ICD files
	if output, err := runner.Output("ls", "/usr/share/vulkan/icd.d"); err == nil {
		if len(strings.TrimSpace(string(output))) > 0 {
			caps.VulkanAvailable = true
			caps.VulkanVersion = "detected via ICD"
			return
		}
	}

	caps.VulkanAvailable = false
	caps.Recommendations = append(caps.Recommendations,
		"Vulkan not detected. DXVK will be disabled. Install Vulkan drivers for better performance: sudo apt install mesa-vulkan-drivers")
}

// detectGPU attempts to gather GPU information.
func detectGPU(caps *SystemCapabilities, runner CommandRunner) {
	// Try lspci for GPU info
	if output, err := runner.Output("lspci"); err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			lower := strings.ToLower(line)
			if strings.Contains(lower, "vga") ||
				strings.Contains(lower, "3d controller") ||
				strings.Contains(lower, "display controller") {
				caps.GPUInfo = strings.TrimSpace(line)
				break
			}
		}
	}

	// Check for known problematic GPUs
	if caps.GPUInfo != "" {
		lower := strings.ToLower(caps.GPUInfo)
		if strings.Contains(lower, "vmware") ||
			strings.Contains(lower, "virtualbox") ||
			strings.Contains(lower, "qemu") {
			caps.Recommendations = append(caps.Recommendations,
				"Virtual machine GPU detected. Performance may be limited. Consider using WineD3D (OpenGL) instead of DXVK.")
		}
	}
}

// ShouldUseDXVK determines if DXVK should be enabled based on system capabilities.
func ShouldUseDXVK(caps *SystemCapabilities) bool {
	return caps.VulkanAvailable
}

// DetectWebView2Dependency checks if an executable likely needs WebView2/Chromium.
func DetectWebView2Dependency(exePath string, runner CommandRunner) bool {
	// Check for common WebView2/Chromium indicators in the binary
	// This is a heuristic check - we look for strings in the executable
	if output, err := runner.Output("strings", exePath); err == nil {
		content := string(output)
		indicators := []string{
			"WebView2",
			"chrome_elf.dll",
			"libcef.dll",
			"electron",
			"Chromium Embedded Framework",
		}
		for _, indicator := range indicators {
			if strings.Contains(content, indicator) {
				return true
			}
		}
	}
	return false
}

// GenerateSystemReport creates a human-readable system capability report.
func GenerateSystemReport(caps *SystemCapabilities) string {
	var report strings.Builder

	report.WriteString("System Capabilities Report\n")
	report.WriteString("==========================\n\n")

	// Vulkan status
	if caps.VulkanAvailable {
		report.WriteString(fmt.Sprintf("✓ Vulkan: Available (%s)\n", caps.VulkanVersion))
		report.WriteString("  DXVK can be used for DirectX 11/10/9 translation\n")
	} else {
		report.WriteString("✗ Vulkan: Not available\n")
		report.WriteString("  WineD3D (OpenGL) will be used instead\n")
	}
	report.WriteString("\n")

	// GPU info
	if caps.GPUInfo != "" {
		report.WriteString(fmt.Sprintf("GPU: %s\n", caps.GPUInfo))
		report.WriteString("\n")
	}

	// Recommendations
	if len(caps.Recommendations) > 0 {
		report.WriteString("Recommendations:\n")
		for _, rec := range caps.Recommendations {
			report.WriteString(fmt.Sprintf("  • %s\n", rec))
		}
	}

	return report.String()
}

// CheckWineInstallation verifies Wine is properly installed and accessible.
func CheckWineInstallation(runner CommandRunner) error {
	// Check if wine is in PATH
	if _, err := exec.LookPath("wine"); err != nil {
		return fmt.Errorf("wine not found in PATH. Install with: sudo apt install wine")
	}

	// Check wine version
	if _, err := runner.Output("wine", "--version"); err != nil {
		return fmt.Errorf("wine is installed but not working correctly. Try reinstalling: sudo apt install --reinstall wine")
	}

	return nil
}

// CheckWinetricksInstallation verifies winetricks is available.
func CheckWinetricksInstallation(runner CommandRunner) error {
	if _, err := exec.LookPath("winetricks"); err != nil {
		return fmt.Errorf("winetricks not found. Install with: sudo apt install winetricks")
	}
	return nil
}
