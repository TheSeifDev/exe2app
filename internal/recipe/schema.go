// Package recipe handles loading, validation, and matching of YAML recipe files.
package recipe

import "fmt"

// Recipe represents a single YAML recipe file.
type Recipe struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Priority    int      `yaml:"priority"`
	Match       Match    `yaml:"match"`
	Actions     Actions  `yaml:"actions"`
}

// Match defines the conditions under which a recipe is triggered.
type Match struct {
	ExeNames      []string `yaml:"exe_names"`
	DLLs          []string `yaml:"dlls"`
	RequiresDotNet *bool   `yaml:"requires_dotnet"`
	Arch          string   `yaml:"arch"`
}

// Actions defines the remediation steps a recipe prescribes.
type Actions struct {
	WineArch        string            `yaml:"wine_arch"`
	Winetricks      []string          `yaml:"winetricks"`
	DLLOverrides    map[string]string `yaml:"dll_overrides"`
	Env             map[string]string `yaml:"env"`
	PostInstallArgs []string          `yaml:"post_install_args"`
}

// ExecutionPlan is the merged result of all matched recipes for a given PE.
type ExecutionPlan struct {
	Recipes      []Recipe          `json:"recipes"`
	Winetricks   []string          `json:"winetricks"`
	DLLOverrides map[string]string `json:"dll_overrides"`
	Env          map[string]string `json:"env"`
}

// Validate checks that a recipe has valid fields.
func (r *Recipe) Validate() error {
	if r.Name == "" {
		return fmt.Errorf("recipe: name must not be empty")
	}
	if r.Actions.WineArch != "" && r.Actions.WineArch != "win32" && r.Actions.WineArch != "win64" {
		return fmt.Errorf("recipe %q: wine_arch must be \"win32\", \"win64\", or empty; got %q", r.Name, r.Actions.WineArch)
	}
	if r.Match.Arch != "" && r.Match.Arch != "win32" && r.Match.Arch != "amd64" {
		return fmt.Errorf("recipe %q: match.arch must be \"win32\", \"amd64\", or empty; got %q", r.Name, r.Match.Arch)
	}
	for k, v := range r.Actions.DLLOverrides {
		if k == "" {
			return fmt.Errorf("recipe %q: dll_overrides has empty key", r.Name)
		}
		if v == "" {
			return fmt.Errorf("recipe %q: dll_overrides key %q has empty value", r.Name, k)
		}
	}
	return nil
}
