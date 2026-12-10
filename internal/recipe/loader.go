package recipe

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed all:recipes
var embeddedRecipes embed.FS

// Loader loads and matches recipes from embedded and user directories.
type Loader struct {
	recipes []Recipe
}

// NewLoader creates a Loader by loading embedded recipes and optionally
// merging user recipes from the given directory path. User recipes override
// embedded recipes with the same name.
func NewLoader(userRecipesDir string) (*Loader, error) {
	l := &Loader{}

	embedded, err := loadFromFS(embeddedRecipes, "recipes")
	if err != nil {
		return nil, fmt.Errorf("recipe: loading embedded recipes: %w", err)
	}

	byName := make(map[string]Recipe, len(embedded))
	for _, r := range embedded {
		byName[r.Name] = r
	}

	if userRecipesDir != "" {
		userRecipes, err := loadFromDir(userRecipesDir)
		if err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("recipe: loading user recipes from %s: %w", userRecipesDir, err)
		}
		for _, r := range userRecipes {
			byName[r.Name] = r
		}
	}

	l.recipes = make([]Recipe, 0, len(byName))
	for _, r := range byName {
		l.recipes = append(l.recipes, r)
	}

	return l, nil
}

// NewLoaderFromRecipes creates a Loader from an explicit set of recipes (useful for testing).
func NewLoaderFromRecipes(recipes []Recipe) (*Loader, error) {
	for i := range recipes {
		if err := recipes[i].Validate(); err != nil {
			return nil, err
		}
	}
	return &Loader{recipes: recipes}, nil
}

// Recipes returns all loaded recipes.
func (l *Loader) Recipes() []Recipe {
	return l.recipes
}

// MatchInput holds the PE inspection data used for recipe matching.
type MatchInput struct {
	ExeName    string
	DLLs       []string
	IsDotNet   bool
	Arch       string
}

// Match returns an ExecutionPlan for the given input by matching all loaded recipes.
func (l *Loader) Match(input MatchInput) ExecutionPlan {
	var matched []Recipe

	for _, r := range l.recipes {
		if matchesRecipe(r, input) {
			matched = append(matched, r)
		}
	}

	sort.Slice(matched, func(i, j int) bool {
		if matched[i].Priority != matched[j].Priority {
			return matched[i].Priority < matched[j].Priority
		}
		return matched[i].Name < matched[j].Name
	})

	plan := ExecutionPlan{
		Recipes:      matched,
		DLLOverrides: make(map[string]string),
		Env:          make(map[string]string),
	}

	seenVerbs := make(map[string]struct{})
	for _, r := range matched {
		for _, verb := range r.Actions.Winetricks {
			lower := strings.ToLower(verb)
			if _, ok := seenVerbs[lower]; ok {
				continue
			}
			seenVerbs[lower] = struct{}{}
			plan.Winetricks = append(plan.Winetricks, verb)
		}
		for k, v := range r.Actions.DLLOverrides {
			if existing, ok := plan.DLLOverrides[k]; ok && existing != v {
				// Last writer wins (higher priority recipe overrides).
			}
			plan.DLLOverrides[k] = v
		}
		for k, v := range r.Actions.Env {
			if existing, ok := plan.Env[k]; ok && existing != v {
				// Last writer wins.
			}
			plan.Env[k] = v
		}
	}

	return plan
}

func matchesRecipe(r Recipe, input MatchInput) bool {
	if r.Match.Arch != "" && !strings.EqualFold(r.Match.Arch, input.Arch) {
		return false
	}

	if r.Match.RequiresDotNet != nil {
		if *r.Match.RequiresDotNet != input.IsDotNet {
			return false
		}
	}

	if len(r.Match.ExeNames) > 0 {
		matched := false
		for _, pattern := range r.Match.ExeNames {
			if ok, _ := filepath.Match(strings.ToLower(pattern), strings.ToLower(input.ExeName)); ok {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	if len(r.Match.DLLs) > 0 {
		inputDLLs := make(map[string]struct{}, len(input.DLLs))
		for _, d := range input.DLLs {
			inputDLLs[strings.ToLower(d)] = struct{}{}
		}
		found := false
		for _, dll := range r.Match.DLLs {
			if _, ok := inputDLLs[strings.ToLower(dll)]; ok {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// If no match criteria are specified at all, the recipe never matches
	// (avoid silently matching everything).
	if len(r.Match.ExeNames) == 0 && len(r.Match.DLLs) == 0 &&
		r.Match.RequiresDotNet == nil && r.Match.Arch == "" {
		return false
	}

	return true
}

func loadFromFS(fsys fs.FS, dir string) ([]Recipe, error) {
	var recipes []Recipe

	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf("reading embedded dir %s: %w", dir, err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		data, err := fs.ReadFile(fsys, path.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("reading embedded recipe %s: %w", entry.Name(), err)
		}
		r, err := parseRecipe(data)
		if err != nil {
			return nil, fmt.Errorf("parsing embedded recipe %s: %w", entry.Name(), err)
		}
		recipes = append(recipes, r)
	}

	return recipes, nil
}

func loadFromDir(dir string) ([]Recipe, error) {
	var recipes []Recipe

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("reading user recipe %s: %w", entry.Name(), err)
		}
		r, err := parseRecipe(data)
		if err != nil {
			return nil, fmt.Errorf("parsing user recipe %s: %w", entry.Name(), err)
		}
		recipes = append(recipes, r)
	}

	return recipes, nil
}

func parseRecipe(data []byte) (Recipe, error) {
	var r Recipe
	if err := yaml.Unmarshal(data, &r); err != nil {
		return r, fmt.Errorf("yaml unmarshal: %w", err)
	}
	if err := r.Validate(); err != nil {
		return r, err
	}
	return r, nil
}
