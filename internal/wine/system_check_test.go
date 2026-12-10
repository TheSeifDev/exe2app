package wine

import (
	"testing"
)

func TestDetectSystemCapabilities_VulkanAvailable(t *testing.T) {
	runner := &MockRunner{
		OutputFunc: func(cmd string, args ...string) ([]byte, error) {
			if cmd == "vulkaninfo" {
				return []byte("Vulkan Instance Version: 1.3.0\nGPU: NVIDIA RTX 3080"), nil
			}
			return nil, nil
		},
	}

	caps, err := DetectSystemCapabilities(runner)
	if err != nil {
		t.Fatalf("DetectSystemCapabilities failed: %v", err)
	}

	if !caps.VulkanAvailable {
		t.Error("Expected Vulkan to be available")
	}

	if caps.VulkanVersion != "1.3.0" {
		t.Errorf("Expected version 1.3.0, got %s", caps.VulkanVersion)
	}
}

func TestDetectSystemCapabilities_VulkanUnavailable(t *testing.T) {
	runner := &MockRunner{
		OutputFunc: func(cmd string, args ...string) ([]byte, error) {
			// Simulate vulkaninfo not found
			return nil, &MockError{msg: "command not found"}
		},
	}

	caps, err := DetectSystemCapabilities(runner)
	if err != nil {
		t.Fatalf("DetectSystemCapabilities failed: %v", err)
	}

	if caps.VulkanAvailable {
		t.Error("Expected Vulkan to be unavailable")
	}

	if len(caps.Recommendations) == 0 {
		t.Error("Expected recommendations when Vulkan unavailable")
	}
}

func TestShouldUseDXVK(t *testing.T) {
	tests := []struct {
		name     string
		caps     *SystemCapabilities
		expected bool
	}{
		{
			name:     "Vulkan available",
			caps:     &SystemCapabilities{VulkanAvailable: true},
			expected: true,
		},
		{
			name:     "Vulkan unavailable",
			caps:     &SystemCapabilities{VulkanAvailable: false},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ShouldUseDXVK(tt.caps)
			if result != tt.expected {
				t.Errorf("ShouldUseDXVK() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestDetectWebView2Dependency(t *testing.T) {
	runner := &MockRunner{
		OutputFunc: func(cmd string, args ...string) ([]byte, error) {
			if cmd == "strings" {
				return []byte("Some binary content\nWebView2\nMore content"), nil
			}
			return nil, nil
		},
	}

	result := DetectWebView2Dependency("/path/to/app.exe", runner)
	if !result {
		t.Error("Expected WebView2 dependency to be detected")
	}
}

func TestDetectWebView2Dependency_NotFound(t *testing.T) {
	runner := &MockRunner{
		OutputFunc: func(cmd string, args ...string) ([]byte, error) {
			if cmd == "strings" {
				return []byte("Some binary content\nNo webview here"), nil
			}
			return nil, nil
		},
	}

	result := DetectWebView2Dependency("/path/to/app.exe", runner)
	if result {
		t.Error("Expected no WebView2 dependency")
	}
}

func TestGenerateSystemReport(t *testing.T) {
	caps := &SystemCapabilities{
		VulkanAvailable: true,
		VulkanVersion:   "1.3.0",
		GPUInfo:         "NVIDIA RTX 3080",
		Recommendations: []string{"Test recommendation"},
	}

	report := GenerateSystemReport(caps)

	if report == "" {
		t.Error("Expected non-empty report")
	}

	// Check for key sections
	if !contains(report, "Vulkan: Available") {
		t.Error("Expected Vulkan status in report")
	}
	if !contains(report, "1.3.0") {
		t.Error("Expected Vulkan version in report")
	}
	if !contains(report, "NVIDIA RTX 3080") {
		t.Error("Expected GPU info in report")
	}
	if !contains(report, "Test recommendation") {
		t.Error("Expected recommendations in report")
	}
}

func TestGenerateSystemReport_NoVulkan(t *testing.T) {
	caps := &SystemCapabilities{
		VulkanAvailable: false,
		Recommendations: []string{"Install Vulkan drivers"},
	}

	report := GenerateSystemReport(caps)

	if !contains(report, "Vulkan: Not available") {
		t.Error("Expected Vulkan unavailable status")
	}
	if !contains(report, "WineD3D") {
		t.Error("Expected WineD3D fallback mention")
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || contains(s[1:], substr)))
}

// MockError for testing
type MockError struct {
	msg string
}

func (e *MockError) Error() string {
	return e.msg
}
