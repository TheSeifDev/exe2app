package recipe

import (
	"os"
	"path/filepath"
	"testing"
)

func boolPtr(b bool) *bool { return &b }

func TestRecipeValidate_EmptyName(t *testing.T) {
	r := Recipe{Name: ""}
	if err := r.Validate(); err == nil {
		t.Error("expected error for empty name")
	}
}

func TestRecipeValidate_InvalidWineArch(t *testing.T) {
	r := Recipe{Name: "test", Actions: Actions{WineArch: "arm"}}
	if err := r.Validate(); err == nil {
		t.Error("expected error for invalid wine_arch")
	}
}

func TestRecipeValidate_InvalidMatchArch(t *testing.T) {
	r := Recipe{Name: "test", Match: Match{Arch: "x86"}}
	if err := r.Validate(); err == nil {
		t.Error("expected error for invalid match arch")
	}
}

func TestRecipeValidate_EmptyDLLOverrideKey(t *testing.T) {
	r := Recipe{Name: "test", Actions: Actions{DLLOverrides: map[string]string{"": "native"}}}
	if err := r.Validate(); err == nil {
		t.Error("expected error for empty dll_overrides key")
	}
}

func TestRecipeValidate_EmptyDLLOverrideValue(t *testing.T) {
	r := Recipe{Name: "test", Actions: Actions{DLLOverrides: map[string]string{"d3d11": ""}}}
	if err := r.Validate(); err == nil {
		t.Error("expected error for empty dll_overrides value")
	}
}

func TestRecipeValidate_Valid(t *testing.T) {
	r := Recipe{
		Name:     "test",
		Priority: 10,
		Match:    Match{DLLs: []string{"foo.dll"}, Arch: "win32"},
		Actions:  Actions{WineArch: "win32", DLLOverrides: map[string]string{"foo": "native,builtin"}},
	}
	if err := r.Validate(); err != nil {
		t.Errorf("unexpected validation error: %v", err)
	}
}

func TestNewLoaderFromRecipes(t *testing.T) {
	recipes := []Recipe{
		{Name: "a", Priority: 10, Match: Match{DLLs: []string{"foo.dll"}}},
		{Name: "b", Priority: 20, Match: Match{DLLs: []string{"bar.dll"}}},
	}
	l, err := NewLoaderFromRecipes(recipes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(l.Recipes()) != 2 {
		t.Errorf("expected 2 recipes, got %d", len(l.Recipes()))
	}
}

func TestNewLoaderFromRecipes_InvalidRecipe(t *testing.T) {
	recipes := []Recipe{
		{Name: "", Priority: 10},
	}
	_, err := NewLoaderFromRecipes(recipes)
	if err == nil {
		t.Error("expected error for invalid recipe")
	}
}

func TestMatch_DLLMatch(t *testing.T) {
	recipes := []Recipe{
		{
			Name: "vcrun", Priority: 50,
			Match:   Match{DLLs: []string{"vcruntime140.dll"}},
			Actions: Actions{Winetricks: []string{"vcrun2022"}},
		},
	}
	l, _ := NewLoaderFromRecipes(recipes)

	plan := l.Match(MatchInput{DLLs: []string{"vcruntime140.dll", "kernel32.dll"}})
	if len(plan.Recipes) != 1 {
		t.Fatalf("expected 1 matched recipe, got %d", len(plan.Recipes))
	}
	if plan.Recipes[0].Name != "vcrun" {
		t.Errorf("expected matched recipe name 'vcrun', got %q", plan.Recipes[0].Name)
	}
	if len(plan.Winetricks) != 1 || plan.Winetricks[0] != "vcrun2022" {
		t.Errorf("expected winetricks [vcrun2022], got %v", plan.Winetricks)
	}
}

func TestMatch_DLLCaseInsensitive(t *testing.T) {
	recipes := []Recipe{
		{
			Name: "vcrun", Priority: 50,
			Match:   Match{DLLs: []string{"VCRUNTIME140.dll"}},
			Actions: Actions{Winetricks: []string{"vcrun2022"}},
		},
	}
	l, _ := NewLoaderFromRecipes(recipes)

	plan := l.Match(MatchInput{DLLs: []string{"vcruntime140.dll"}})
	if len(plan.Recipes) != 1 {
		t.Fatalf("expected case-insensitive DLL match, got %d recipes", len(plan.Recipes))
	}
}

func TestMatch_ExeNameGlob(t *testing.T) {
	recipes := []Recipe{
		{
			Name: "setup-helper", Priority: 10,
			Match:   Match{ExeNames: []string{"Setup*.exe"}},
			Actions: Actions{PostInstallArgs: []string{"/silent"}},
		},
	}
	l, _ := NewLoaderFromRecipes(recipes)

	plan := l.Match(MatchInput{ExeName: "setup_foo.exe"})
	if len(plan.Recipes) != 1 {
		t.Fatalf("expected glob match for setup_foo.exe, got %d recipes", len(plan.Recipes))
	}

	plan = l.Match(MatchInput{ExeName: "myapp.exe"})
	if len(plan.Recipes) != 0 {
		t.Fatalf("expected no match for myapp.exe, got %d recipes", len(plan.Recipes))
	}
}

func TestMatch_ExeNameCaseInsensitive(t *testing.T) {
	recipes := []Recipe{
		{
			Name: "myapp", Priority: 10,
			Match:   Match{ExeNames: []string{"MyApp.exe"}},
			Actions: Actions{},
		},
	}
	l, _ := NewLoaderFromRecipes(recipes)

	plan := l.Match(MatchInput{ExeName: "myapp.exe"})
	if len(plan.Recipes) != 1 {
		t.Fatalf("expected case-insensitive exe name match, got %d recipes", len(plan.Recipes))
	}
}

func TestMatch_RequiresDotNet(t *testing.T) {
	recipes := []Recipe{
		{
			Name: "dotnet", Priority: 40,
			Match:   Match{RequiresDotNet: boolPtr(true)},
			Actions: Actions{Winetricks: []string{"dotnet48"}},
		},
	}
	l, _ := NewLoaderFromRecipes(recipes)

	plan := l.Match(MatchInput{IsDotNet: true})
	if len(plan.Recipes) != 1 {
		t.Fatalf("expected dotnet match, got %d recipes", len(plan.Recipes))
	}

	plan = l.Match(MatchInput{IsDotNet: false})
	if len(plan.Recipes) != 0 {
		t.Fatalf("expected no match when not .NET, got %d recipes", len(plan.Recipes))
	}
}

func TestMatch_Arch(t *testing.T) {
	recipes := []Recipe{
		{
			Name: "amd64-only", Priority: 10,
			Match:   Match{Arch: "amd64", DLLs: []string{"foo.dll"}},
			Actions: Actions{},
		},
	}
	l, _ := NewLoaderFromRecipes(recipes)

	plan := l.Match(MatchInput{Arch: "amd64", DLLs: []string{"foo.dll"}})
	if len(plan.Recipes) != 1 {
		t.Fatalf("expected arch match, got %d recipes", len(plan.Recipes))
	}

	plan = l.Match(MatchInput{Arch: "win32", DLLs: []string{"foo.dll"}})
	if len(plan.Recipes) != 0 {
		t.Fatalf("expected no match for win32, got %d recipes", len(plan.Recipes))
	}
}

func TestMatch_SortByPriority(t *testing.T) {
	recipes := []Recipe{
		{Name: "b", Priority: 100, Match: Match{DLLs: []string{"foo.dll"}}, Actions: Actions{Winetricks: []string{"verb-b"}}},
		{Name: "a", Priority: 10, Match: Match{DLLs: []string{"foo.dll"}}, Actions: Actions{Winetricks: []string{"verb-a"}}},
		{Name: "c", Priority: 10, Match: Match{DLLs: []string{"foo.dll"}}, Actions: Actions{Winetricks: []string{"verb-c"}}},
	}
	l, _ := NewLoaderFromRecipes(recipes)

	plan := l.Match(MatchInput{DLLs: []string{"foo.dll"}})
	if len(plan.Recipes) != 3 {
		t.Fatalf("expected 3 matched recipes, got %d", len(plan.Recipes))
	}

	// Priority 10 first, then alphabetically: a, c, then b
	expected := []string{"a", "c", "b"}
	for i, name := range expected {
		if plan.Recipes[i].Name != name {
			t.Errorf("recipe[%d]: expected %q, got %q", i, name, plan.Recipes[i].Name)
		}
	}
}

func TestMatch_DeduplicateWinetricks(t *testing.T) {
	recipes := []Recipe{
		{Name: "a", Priority: 10, Match: Match{DLLs: []string{"foo.dll"}}, Actions: Actions{Winetricks: []string{"vcrun2022", "dxvk"}}},
		{Name: "b", Priority: 20, Match: Match{DLLs: []string{"foo.dll"}}, Actions: Actions{Winetricks: []string{"vcrun2022", "dotnet48"}}},
	}
	l, _ := NewLoaderFromRecipes(recipes)

	plan := l.Match(MatchInput{DLLs: []string{"foo.dll"}})

	// vcrun2022 should appear only once
	expected := []string{"vcrun2022", "dxvk", "dotnet48"}
	if len(plan.Winetricks) != len(expected) {
		t.Fatalf("expected %d winetricks verbs, got %d: %v", len(expected), len(plan.Winetricks), plan.Winetricks)
	}
	for i, v := range expected {
		if plan.Winetricks[i] != v {
			t.Errorf("winetricks[%d]: expected %q, got %q", i, v, plan.Winetricks[i])
		}
	}
}

func TestMatch_MergeDLLOverrides(t *testing.T) {
	recipes := []Recipe{
		{
			Name: "a", Priority: 10,
			Match:   Match{DLLs: []string{"foo.dll"}},
			Actions: Actions{DLLOverrides: map[string]string{"d3d11": "native,builtin"}},
		},
		{
			Name: "b", Priority: 20,
			Match:   Match{DLLs: []string{"foo.dll"}},
			Actions: Actions{DLLOverrides: map[string]string{"dxgi": "native"}},
		},
	}
	l, _ := NewLoaderFromRecipes(recipes)

	plan := l.Match(MatchInput{DLLs: []string{"foo.dll"}})
	if len(plan.DLLOverrides) != 2 {
		t.Fatalf("expected 2 dll_overrides, got %d: %v", len(plan.DLLOverrides), plan.DLLOverrides)
	}
	if plan.DLLOverrides["d3d11"] != "native,builtin" {
		t.Errorf("expected d3d11=native,builtin, got %q", plan.DLLOverrides["d3d11"])
	}
	if plan.DLLOverrides["dxgi"] != "native" {
		t.Errorf("expected dxgi=native, got %q", plan.DLLOverrides["dxgi"])
	}
}

func TestMatch_MergeEnv(t *testing.T) {
	recipes := []Recipe{
		{
			Name: "a", Priority: 10,
			Match:   Match{DLLs: []string{"foo.dll"}},
			Actions: Actions{Env: map[string]string{"FOO": "1"}},
		},
		{
			Name: "b", Priority: 20,
			Match:   Match{DLLs: []string{"foo.dll"}},
			Actions: Actions{Env: map[string]string{"BAR": "2"}},
		},
	}
	l, _ := NewLoaderFromRecipes(recipes)

	plan := l.Match(MatchInput{DLLs: []string{"foo.dll"}})
	if plan.Env["FOO"] != "1" || plan.Env["BAR"] != "2" {
		t.Errorf("expected merged env, got %v", plan.Env)
	}
}

func TestMatch_NoMatchCriteriaNeverMatches(t *testing.T) {
	recipes := []Recipe{
		{Name: "empty", Priority: 10, Match: Match{}, Actions: Actions{}},
	}
	l, _ := NewLoaderFromRecipes(recipes)

	plan := l.Match(MatchInput{DLLs: []string{"foo.dll"}})
	if len(plan.Recipes) != 0 {
		t.Fatalf("recipe with no match criteria should not match, got %d", len(plan.Recipes))
	}
}

func TestNewLoader_EmbeddedRecipes(t *testing.T) {
	l, err := NewLoader("")
	if err != nil {
		t.Fatalf("NewLoader failed: %v", err)
	}

	recipes := l.Recipes()
	if len(recipes) < 3 {
		t.Fatalf("expected at least 3 embedded recipes, got %d", len(recipes))
	}

	names := make(map[string]bool)
	for _, r := range recipes {
		names[r.Name] = true
	}
	for _, expected := range []string{"vcrun2022", "dotnet", "d3d11-dxvk"} {
		if !names[expected] {
			t.Errorf("expected embedded recipe %q not found", expected)
		}
	}
}

func TestNewLoader_UserOverride(t *testing.T) {
	dir := t.TempDir()

	// Write a user recipe that overrides the embedded vcrun2022
	userYAML := `name: vcrun2022
description: Custom override
priority: 5
match:
  dlls:
    - vcruntime140.dll
  requires_dotnet: false
actions:
  winetricks:
    - vcrun2019
`
	if err := os.WriteFile(filepath.Join(dir, "vcrun.yaml"), []byte(userYAML), 0644); err != nil {
		t.Fatal(err)
	}

	l, err := NewLoader(dir)
	if err != nil {
		t.Fatalf("NewLoader failed: %v", err)
	}

	var found bool
	for _, r := range l.Recipes() {
		if r.Name == "vcrun2022" {
			found = true
			if r.Priority != 5 {
				t.Errorf("expected overridden priority 5, got %d", r.Priority)
			}
			if len(r.Actions.Winetricks) != 1 || r.Actions.Winetricks[0] != "vcrun2019" {
				t.Errorf("expected overridden winetricks [vcrun2019], got %v", r.Actions.Winetricks)
			}
		}
	}
	if !found {
		t.Error("overridden recipe vcrun2022 not found")
	}
}

func TestNewLoader_NonexistentUserDir(t *testing.T) {
	l, err := NewLoader("/nonexistent/path/that/does/not/exist")
	if err != nil {
		t.Fatalf("NewLoader should not fail for nonexistent user dir: %v", err)
	}
	if len(l.Recipes()) < 3 {
		t.Errorf("expected at least 3 embedded recipes, got %d", len(l.Recipes()))
	}
}

func TestMatch_RequiresDotNet_NilDoesNotCare(t *testing.T) {
	recipes := []Recipe{
		{
			Name: "any", Priority: 10,
			Match:   Match{DLLs: []string{"foo.dll"}, RequiresDotNet: nil},
			Actions: Actions{},
		},
	}
	l, _ := NewLoaderFromRecipes(recipes)

	plan := l.Match(MatchInput{DLLs: []string{"foo.dll"}, IsDotNet: true})
	if len(plan.Recipes) != 1 {
		t.Errorf("nil requires_dotnet should match .NET=true, got %d", len(plan.Recipes))
	}

	plan = l.Match(MatchInput{DLLs: []string{"foo.dll"}, IsDotNet: false})
	if len(plan.Recipes) != 1 {
		t.Errorf("nil requires_dotnet should match .NET=false, got %d", len(plan.Recipes))
	}
}
