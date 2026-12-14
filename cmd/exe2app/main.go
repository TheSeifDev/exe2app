// Package main is the entrypoint for the exe2app CLI tool.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/theseifdev/exe2app/internal/bundle"
	"github.com/theseifdev/exe2app/internal/icon"
	"github.com/theseifdev/exe2app/internal/pe"
	"github.com/theseifdev/exe2app/internal/recipe"
	"github.com/theseifdev/exe2app/internal/ui"
	"github.com/theseifdev/exe2app/internal/wine"
)

var version = "0.1.0-dev"

func main() {
	if err := rootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "exe2app",
		Short:         "Convert Windows .exe files to native Linux app launchers",
		Long:          "exe2app inspects Windows executables, resolves runtime dependencies via YAML recipes, and creates isolated Wine prefixes with native .desktop launchers.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.AddCommand(inspectCmd())
	root.AddCommand(convertCmd())
	root.AddCommand(installCmd())
	root.AddCommand(runCmd())
	root.AddCommand(recipesCmd())
	root.AddCommand(versionCmd())

	return root
}

func inspectCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "inspect <path/to/app.exe>",
		Short: "Inspect a Windows .exe and print metadata",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			exePath := args[0]
			printer := ui.NewPrinter(false)

			info, err := pe.InspectFile(exePath)
			if err != nil {
				printer.Error(fmt.Sprintf("Failed to inspect %s: %v", exePath, err))
				return err
			}

			// Load recipes and match.
			loader, err := recipe.NewLoader("")
			if err != nil {
				printer.Warn(fmt.Sprintf("Failed to load recipes: %v", err))
			}

			var recipeNames []string
			if loader != nil {
				plan := loader.Match(recipe.MatchInput{
					ExeName:  filepath.Base(exePath),
					DLLs:     info.DLLs,
					IsDotNet: info.IsDotNet,
					Arch:     string(info.Architecture),
				})
				for _, r := range plan.Recipes {
					recipeNames = append(recipeNames, r.Name)
				}
			}

			if jsonOutput {
				report := struct {
					File         string   `json:"file"`
					Architecture string   `json:"architecture"`
					Subsystem    string   `json:"subsystem"`
					DLLs         []string `json:"dlls"`
					IsDotNet     bool     `json:"is_dotnet"`
					Recipes      []string `json:"recipes"`
				}{
					File:         exePath,
					Architecture: string(info.Architecture),
					Subsystem:    string(info.Subsystem),
					DLLs:         info.DLLs,
					IsDotNet:     info.IsDotNet,
					Recipes:      recipeNames,
				}
				return printer.PrintJSON(report)
			}

			printer.InspectReport(
				exePath,
				string(info.Architecture),
				string(info.Subsystem),
				info.DLLs,
				info.IsDotNet,
				recipeNames,
			)
			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output structured JSON for scripting/debugging")

	return cmd
}

func convertCmd() *cobra.Command {
	var (
		name       string
		prefixDir  string
		recipesDir string
		desktop    bool
		noDesktop  bool
		appimage   bool
		outputDir  string
		dryRun     bool
		verbose    bool
	)

	cmd := &cobra.Command{
		Use:   "convert <path/to/app.exe>",
		Short: "Convert a Windows .exe to a native Linux launcher",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			exePath := args[0]
			printer := ui.NewPrinter(verbose)

			// Preflight: verify exe exists.
			if _, err := os.Stat(exePath); err != nil {
				printer.Error(fmt.Sprintf("Executable not found: %s", exePath))
				return err
			}

			// Step 1: PE Inspection.
			printer.Title("Step 1: Inspecting PE file")
			info, err := pe.InspectFile(exePath)
			if err != nil {
				printer.Error(fmt.Sprintf("PE inspection failed: %v", err))
				return err
			}
			printer.Label("Architecture", string(info.Architecture))
			printer.Label("Subsystem", string(info.Subsystem))
			printer.Label("Imported DLLs", fmt.Sprintf("%d", len(info.DLLs)))
			if info.IsDotNet {
				printer.Label(".NET", "detected")
			}
			printer.Blank()

			// Step 2: Recipe Resolution.
			printer.Title("Step 2: Resolving recipes")
			userRecipesDir := recipesDir
			if userRecipesDir == "" {
				home, _ := os.UserHomeDir()
				userRecipesDir = filepath.Join(home, ".config", "exe2app", "recipes")
			}
			loader, err := recipe.NewLoader(userRecipesDir)
			if err != nil {
				printer.Warn(fmt.Sprintf("Failed to load recipes: %v", err))
			}

			plan := recipe.ExecutionPlan{}
			if loader != nil {
				plan = loader.Match(recipe.MatchInput{
					ExeName:  filepath.Base(exePath),
					DLLs:     info.DLLs,
					IsDotNet: info.IsDotNet,
					Arch:     string(info.Architecture),
				})
			}

			if len(plan.Recipes) > 0 {
				names := make([]string, len(plan.Recipes))
				for i, r := range plan.Recipes {
					names[i] = r.Name
				}
				printer.Label("Matched recipes", strings.Join(names, ", "))
			} else {
				printer.Label("Matched recipes", "none")
			}
			if len(plan.Winetricks) > 0 {
				printer.Label("Winetricks verbs", strings.Join(plan.Winetricks, ", "))
			}
			printer.Blank()

			// Derive app name.
			appName := name
			if appName == "" {
				appName = strings.TrimSuffix(filepath.Base(exePath), filepath.Ext(exePath))
			}
			slug := wine.SlugFromName(appName)

			// Determine prefix directory.
			pBase := prefixDir
			if pBase == "" {
				home, _ := os.UserHomeDir()
				pBase = filepath.Join(home, ".local", "share", "exe2app", "prefixes")
			}
			prefixPath := filepath.Join(pBase, slug)

			// Determine Wine arch.
			wineArch := "win64"
			if info.Architecture == pe.ArchWin32 {
				wineArch = "win32"
			}
			for _, r := range plan.Recipes {
				if r.Actions.WineArch != "" {
					wineArch = r.Actions.WineArch
					break
				}
			}

			// Dry-run exit.
			if dryRun {
				printer.DryRunReport(exePath, appName, prefixPath, plan.Winetricks, plan.DLLOverrides, plan.Env)
				return nil
			}

			// Step 3: Detect host tools.
			printer.Title("Step 3: Checking host tools")
			needWinetricks := len(plan.Winetricks) > 0
			runner := wine.NewExecRunner()
			tools, err := wine.DetectHostTools(runner, needWinetricks)
			if err != nil {
				printer.Error(err.Error())
				return err
			}
			printer.Success("Wine found: " + tools.Wine)
			if needWinetricks {
				printer.Success("Winetricks found: " + tools.Winetricks)
			}
			printer.Blank()

			// Step 4: Prefix provisioning.
			printer.Title("Step 4: Provisioning Wine prefix")
			prefix, err := wine.NewPrefix(wine.PrefixConfig{
				Name:    appName,
				BaseDir: pBase,
				Arch:    wineArch,
			}, runner, tools)
			if err != nil {
				printer.Error(fmt.Sprintf("Prefix setup failed: %v", err))
				return err
			}

			printer.Info(fmt.Sprintf("Prefix: %s", prefix.Path))
			if err := prefix.Init(runner, tools); err != nil {
				printer.Error(fmt.Sprintf("Prefix init failed: %v", err))
				return err
			}
			printer.Success("Prefix initialized")

			if len(plan.Winetricks) > 0 {
				printer.Info(fmt.Sprintf("Running winetricks: %s", strings.Join(plan.Winetricks, ", ")))
				if err := prefix.RunWinetricks(runner, tools, plan.Winetricks); err != nil {
					printer.Error(fmt.Sprintf("Winetricks failed: %v", err))
					return err
				}
				printer.Success("Winetricks verbs applied")
			}
			printer.Blank()

			// Step 5: Icon extraction.
			printer.Title("Step 5: Extracting icon")
			iconDir := filepath.Join(prefix.Path, "icons")
			iconResult, err := icon.Extract(exePath, iconDir, slug, tools.Wrestool, tools.Icotool)
			if err != nil {
				printer.Warn(fmt.Sprintf("Icon extraction failed: %v (using fallback)", err))
			} else {
				printer.Success(fmt.Sprintf("Icon: %s (%s)", iconResult.Path, iconResult.Source))
			}
			iconPath := ""
			if iconResult != nil {
				iconPath = iconResult.Path
			}
			printer.Blank()

			// Step 6: Desktop entry.
			useDesktop := desktop && !noDesktop && !appimage
			if useDesktop {
				printer.Title("Step 6: Generating launcher & .desktop entry")
				absExePath, _ := filepath.Abs(exePath)
				result, err := bundle.GenerateDesktop(bundle.DesktopConfig{
					Name:         appName,
					Slug:         slug,
					ExePath:      absExePath,
					IconPath:     iconPath,
					PrefixPath:   prefix.Path,
					WineArch:     wineArch,
					DLLOverrides: plan.DLLOverrides,
					Env:          plan.Env,
					Terminal:     bundle.ShouldUseTerminal(absExePath, string(info.Subsystem)),
				})
				if err != nil {
					printer.Error(fmt.Sprintf("Desktop entry generation failed: %v", err))
					return err
				}
				printer.Success(fmt.Sprintf("Launcher: %s", result.LauncherPath))
				printer.Success(fmt.Sprintf("Desktop: %s", result.DesktopPath))
				printer.Blank()
			}

			// Step 7: AppImage (optional).
			if appimage {
				printer.Title("Step 7: Building AppImage")
				outDir := outputDir
				if outDir == "" {
					outDir = "."
				}
				if outDir == "." {
					outDir, _ = os.Getwd()
				}

				// For AppImage, we need a launcher and desktop file inside the AppDir.
				// Generate them into a temp area inside the output dir.
				tmpBundle := filepath.Join(outDir, ".exe2app-build-"+slug)
				os.MkdirAll(tmpBundle, 0755)

				absExePath, _ := filepath.Abs(exePath)
				deskResult, err := bundle.GenerateDesktop(bundle.DesktopConfig{
					Name:         appName,
					Slug:         slug,
					ExePath:      absExePath,
					IconPath:     iconPath,
					PrefixPath:   prefix.Path,
					WineArch:     wineArch,
					DLLOverrides: plan.DLLOverrides,
					Env:          plan.Env,
					Terminal:     bundle.ShouldUseTerminal(absExePath, string(info.Subsystem)),
				})
				if err != nil {
					printer.Error(fmt.Sprintf("Desktop entry generation failed: %v", err))
					return err
				}

				aiResult, err := bundle.BuildAppImage(bundle.AppImageConfig{
					Name:         appName,
					Slug:         slug,
					ExePath:      absExePath,
					IconPath:     iconPath,
					PrefixPath:   prefix.Path,
					LauncherPath: deskResult.LauncherPath,
					DesktopPath:  deskResult.DesktopPath,
					OutputDir:    outDir,
					AppImageTool: tools.Appimagetool,
				})
				if err != nil {
					printer.Error(fmt.Sprintf("AppImage build failed: %v", err))
					return err
				}
				printer.Success(fmt.Sprintf("AppImage: %s", aiResult.Path))
				printer.Blank()
			}

			printer.Title("Done!")
			printer.Success(fmt.Sprintf("%s is ready to launch.", appName))

			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Custom app name (defaults to sanitized .exe stem)")
	cmd.Flags().StringVar(&prefixDir, "prefix-dir", "", "Override prefix storage directory")
	cmd.Flags().StringVar(&recipesDir, "recipes-dir", "", "Override or add custom recipes directory")
	cmd.Flags().BoolVar(&desktop, "desktop", true, "Generate a .desktop entry (default: true)")
	cmd.Flags().BoolVar(&noDesktop, "no-desktop", false, "Skip .desktop entry creation")
	cmd.Flags().BoolVar(&appimage, "appimage", false, "Package into a standalone .AppImage")
	cmd.Flags().StringVar(&outputDir, "output", "", "Output directory for exported artifacts")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Print planned steps without executing")
	cmd.Flags().BoolVar(&verbose, "verbose", false, "Print underlying command output")

	return cmd
}

func installCmd() *cobra.Command {
	var (
		name       string
		prefixDir  string
		recipesDir string
		verbose    bool
	)

	cmd := &cobra.Command{
		Use:   "install <path/to/setup_or_app.exe>",
		Short: "Install a Windows application (handles installers intelligently)",
		Long: `Install a Windows application with smart installer detection.
If the .exe is an installer, it will run the installer and automatically detect
the installed application, then create a launcher for the installed binary.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			exePath := args[0]
			printer := ui.NewPrinter(verbose)

			// Preflight checks
			if _, err := os.Stat(exePath); err != nil {
				printer.Error(fmt.Sprintf("Executable not found: %s", exePath))
				return err
			}

			// Derive app name
			appName := name
			if appName == "" {
				appName = strings.TrimSuffix(filepath.Base(exePath), filepath.Ext(exePath))
			}
			slug := wine.SlugFromName(appName)

			// Determine prefix directory
			pBase := prefixDir
			if pBase == "" {
				home, _ := os.UserHomeDir()
				pBase = filepath.Join(home, ".local", "share", "exe2app", "prefixes")
			}

			// Step 1: System capability check
			printer.Title("Step 1: Checking system capabilities")
			runner := wine.NewExecRunner()
			caps, err := wine.DetectSystemCapabilities(runner)
			if err != nil {
				printer.Warn(fmt.Sprintf("System check failed: %v", err))
			} else {
				if caps.VulkanAvailable {
					printer.Success(fmt.Sprintf("Vulkan detected (%s)", caps.VulkanVersion))
				} else {
					printer.Warn("Vulkan not available - will use WineD3D (OpenGL)")
				}
			}
			printer.Blank()

			// Step 2: PE Inspection
			printer.Title("Step 2: Inspecting PE file")
			info, err := pe.InspectFile(exePath)
			if err != nil {
				printer.Error(fmt.Sprintf("PE inspection failed: %v", err))
				return err
			}
			printer.Label("Architecture", string(info.Architecture))
			printer.Label("Subsystem", string(info.Subsystem))
			printer.Blank()

			// Step 3: Recipe Resolution
			printer.Title("Step 3: Resolving recipes")
			userRecipesDir := recipesDir
			if userRecipesDir == "" {
				home, _ := os.UserHomeDir()
				userRecipesDir = filepath.Join(home, ".config", "exe2app", "recipes")
			}
			loader, err := recipe.NewLoader(userRecipesDir)
			if err != nil {
				printer.Warn(fmt.Sprintf("Failed to load recipes: %v", err))
			}

			plan := recipe.ExecutionPlan{}
			if loader != nil {
				plan = loader.Match(recipe.MatchInput{
					ExeName:  filepath.Base(exePath),
					DLLs:     info.DLLs,
					IsDotNet: info.IsDotNet,
					Arch:     string(info.Architecture),
				})
			}

			// Smart DXVK handling based on Vulkan availability
			if !caps.VulkanAvailable {
				// Remove DXVK-related overrides if Vulkan not available
				delete(plan.DLLOverrides, "d3d11")
				delete(plan.DLLOverrides, "d3d10")
				delete(plan.DLLOverrides, "d3d9")
				delete(plan.DLLOverrides, "dxgi")

				// Remove dxvk from winetricks
				var filteredVerbs []string
				for _, v := range plan.Winetricks {
					if v != "dxvk" {
						filteredVerbs = append(filteredVerbs, v)
					}
				}
				plan.Winetricks = filteredVerbs

				printer.Warn("DXVK disabled (Vulkan not available)")
			}

			if len(plan.Recipes) > 0 {
				names := make([]string, len(plan.Recipes))
				for i, r := range plan.Recipes {
					names[i] = r.Name
				}
				printer.Label("Matched recipes", strings.Join(names, ", "))
			}
			printer.Blank()

			// Step 4: Detect host tools
			printer.Title("Step 4: Checking host tools")
			needWinetricks := len(plan.Winetricks) > 0
			tools, err := wine.DetectHostTools(runner, needWinetricks)
			if err != nil {
				printer.Error(err.Error())
				return err
			}
			printer.Success("Wine found: " + tools.Wine)
			if needWinetricks {
				printer.Success("Winetricks found: " + tools.Winetricks)
			}
			printer.Blank()

			// Step 5: Prefix provisioning
			printer.Title("Step 5: Provisioning Wine prefix")
			wineArch := "win64"
			if info.Architecture == pe.ArchWin32 {
				wineArch = "win32"
			}

			prefix, err := wine.NewPrefix(wine.PrefixConfig{
				Name:    appName,
				BaseDir: pBase,
				Arch:    wineArch,
			}, runner, tools)
			if err != nil {
				printer.Error(fmt.Sprintf("Prefix setup failed: %v", err))
				return err
			}

			printer.Info(fmt.Sprintf("Prefix: %s", prefix.Path))
			if err := prefix.Init(runner, tools); err != nil {
				printer.Error(fmt.Sprintf("Prefix init failed: %v", err))
				return err
			}
			printer.Success("Prefix initialized")
			printer.Blank()

			// Step 6: Snapshot existing binaries
			printer.Title("Step 6: Snapshotting existing binaries")
			before, err := wine.SnapshotPrefix(prefix.Path, runner)
			if err != nil {
				printer.Warn(fmt.Sprintf("Snapshot failed: %v", err))
			} else {
				printer.Info(fmt.Sprintf("Found %d existing executables", len(before.Executables)))
			}
			printer.Blank()

			// Step 7: Run winetricks if needed
			if len(plan.Winetricks) > 0 {
				printer.Title("Step 7: Installing dependencies")
				printer.Info(fmt.Sprintf("Running winetricks: %s", strings.Join(plan.Winetricks, ", ")))
				if err := prefix.RunWinetricks(runner, tools, plan.Winetricks); err != nil {
					printer.Error(fmt.Sprintf("Winetricks failed: %v", err))
					return err
				}
				printer.Success("Dependencies installed")
				printer.Blank()
			}

			// Step 8: Run the installer/application
			printer.Title("Step 8: Running application")
			printer.Info("Launching installer/application...")
			printer.Dim("Complete the installation in the Wine window that appears.")
			printer.Dim("exe2app will automatically detect installed files.")
			printer.Blank()

			absExePath, _ := filepath.Abs(exePath)
			env := prefix.LauncherEnv(plan.DLLOverrides, plan.Env)
			if err := runner.RunWithEnv(env, tools.Wine, absExePath); err != nil {
				printer.Warn(fmt.Sprintf("Application exited with error: %v", err))
			}
			printer.Blank()

			// Step 9: Discover installed binaries
			printer.Title("Step 9: Discovering installed binaries")
			installed, err := wine.DiscoverInstalledBinaries(prefix.Path, before, runner)
			if err != nil {
				printer.Warn(fmt.Sprintf("Discovery failed: %v", err))
			}

			targetExe := absExePath
			if len(installed) > 0 {
				printer.Success(fmt.Sprintf("Found %d newly installed executables", len(installed)))
				primary := wine.FindPrimaryExecutable(installed, appName)
				if primary != "" {
					printer.Info(fmt.Sprintf("Primary executable: %s", primary))
					targetExe = primary
				}
			} else {
				printer.Info("No new executables detected - using original .exe")
			}
			printer.Blank()

			// Step 10: Icon extraction
			printer.Title("Step 10: Extracting icon")
			iconDir := filepath.Join(prefix.Path, "icons")
			iconResult, err := icon.Extract(targetExe, iconDir, slug, tools.Wrestool, tools.Icotool)
			if err != nil {
				printer.Warn(fmt.Sprintf("Icon extraction failed: %v (using fallback)", err))
			} else {
				printer.Success(fmt.Sprintf("Icon: %s (%s)", iconResult.Path, iconResult.Source))
			}
			iconPath := ""
			if iconResult != nil {
				iconPath = iconResult.Path
			}
			printer.Blank()

			// Step 11: Generate launcher
			printer.Title("Step 11: Generating launcher")
			targetSubsystem := string(info.Subsystem)
			if targetExe != exePath {
				if targetInfo, inspectErr := pe.InspectFile(targetExe); inspectErr == nil {
					targetSubsystem = string(targetInfo.Subsystem)
				}
			}
			result, err := bundle.GenerateDesktop(bundle.DesktopConfig{
				Name:         appName,
				Slug:         slug,
				ExePath:      targetExe,
				IconPath:     iconPath,
				PrefixPath:   prefix.Path,
				WineArch:     wineArch,
				DLLOverrides: plan.DLLOverrides,
				Env:          plan.Env,
				Terminal:     bundle.ShouldUseTerminal(targetExe, targetSubsystem),
			})
			if err != nil {
				printer.Error(fmt.Sprintf("Launcher generation failed: %v", err))
				return err
			}
			printer.Success(fmt.Sprintf("Launcher: %s", result.LauncherPath))
			printer.Success(fmt.Sprintf("Desktop: %s", result.DesktopPath))
			printer.Blank()

			printer.Title("Installation complete!")
			printer.Success(fmt.Sprintf("%s is ready to launch.", appName))
			printer.Info(fmt.Sprintf("Run '%s' to start the application.", slug))

			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Custom app name")
	cmd.Flags().StringVar(&prefixDir, "prefix-dir", "", "Override prefix directory")
	cmd.Flags().StringVar(&recipesDir, "recipes-dir", "", "Override recipes directory")
	cmd.Flags().BoolVar(&verbose, "verbose", false, "Verbose output")

	return cmd
}

func runCmd() *cobra.Command {
	var verbose bool

	cmd := &cobra.Command{
		Use:   "run <name_or_exe>",
		Short: "Quick-run a Windows application",
		Long:  "Quickly run a Windows application by name or path. If the app is already installed, it launches directly. Otherwise, it runs the .exe.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := args[0]
			printer := ui.NewPrinter(verbose)
			runner := wine.NewExecRunner()

			// Check if target is a path to an .exe
			if strings.HasSuffix(strings.ToLower(target), ".exe") {
				if _, err := os.Stat(target); err == nil {
					// It's a valid .exe path, run it directly
					printer.Info(fmt.Sprintf("Running %s...", target))
					absPath, _ := filepath.Abs(target)
					return runner.Run("wine", absPath)
				}
			}

			// Try to find installed app by name
			home, _ := os.UserHomeDir()
			prefixBase := filepath.Join(home, ".local", "share", "exe2app", "prefixes")
			slug := wine.SlugFromName(target)
			prefixPath := filepath.Join(prefixBase, slug)

			if _, err := os.Stat(prefixPath); err == nil {
				// Prefix exists, try to find the main executable
				printer.Info(fmt.Sprintf("Found installed app: %s", target))

				// Look for executables in Program Files
				programFiles := filepath.Join(prefixPath, "drive_c", "Program Files")
				var foundExe string
				filepath.Walk(programFiles, func(path string, info os.FileInfo, err error) error {
					if err != nil {
						return nil
					}
					if !info.IsDir() && strings.ToLower(filepath.Ext(path)) == ".exe" {
						if strings.Contains(strings.ToLower(filepath.Base(path)), strings.ToLower(slug)) {
							foundExe = path
							return filepath.SkipAll
						}
					}
					return nil
				})

				if foundExe != "" {
					printer.Info(fmt.Sprintf("Launching: %s", foundExe))
					env := []string{
						"WINEPREFIX=" + prefixPath,
						"HOME=" + home,
						"PATH=" + os.Getenv("PATH"),
					}
					return runner.RunWithEnv(env, "wine", foundExe)
				}
			}

			// Not found, suggest using install command
			printer.Error(fmt.Sprintf("Application '%s' not found.", target))
			printer.Info("If this is an installer, use: exe2app install " + target)
			printer.Info("If this is a .exe file, provide the full path: exe2app run /path/to/app.exe")

			return fmt.Errorf("application not found")
		},
	}

	cmd.Flags().BoolVar(&verbose, "verbose", false, "Verbose output")

	return cmd
}

func recipesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recipes",
		Short: "Manage recipes",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List all available recipes",
		RunE: func(cmd *cobra.Command, args []string) error {
			printer := ui.NewPrinter(false)

			home, _ := os.UserHomeDir()
			userDir := filepath.Join(home, ".config", "exe2app", "recipes")
			loader, err := recipe.NewLoader(userDir)
			if err != nil {
				printer.Error(fmt.Sprintf("Failed to load recipes: %v", err))
				return err
			}

			var recipes []ui.RecipeInfo
			for _, r := range loader.Recipes() {
				recipes = append(recipes, ui.RecipeInfo{
					Name:        r.Name,
					Description: r.Description,
					Priority:    r.Priority,
				})
			}

			printer.RecipesList(recipes)
			return nil
		},
	}

	cmd.AddCommand(listCmd)
	return cmd
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version of exe2app",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("exe2app version %s\n", version)
		},
	}
}

// Ensure json import is used.
var _ = json.Marshal
