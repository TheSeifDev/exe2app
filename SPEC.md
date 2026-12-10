
# Technical Specification: `exe2app`

## 1. Overview & Goals
`exe2app` is an open-source, zero-config Command-Line Interface (CLI) tool written in **Go** for **Ubuntu (Linux)** that inspects Windows `.exe` binaries, resolves runtime dependencies via extensible YAML recipes, provisions an isolated Wine prefix, extracts application icons, creates native `.desktop` launchers, and optionally packages the result into a portable `.AppImage`.

### Primary Goals
- **One-command usability:** Convert and register or bundle a Windows `.exe` with sensible defaults and clear feedback.
- **Extensible community recipes:** Decouple app- and runtime-specific workarounds from core Go code using declarative YAML files (`recipes/*.yaml`).
- **Predictable isolation:** Never pollute the user's default `~/.wine` prefix; isolate each application under a dedicated prefix directory.
- **Contributor-friendly codebase:** Clean modular packages, strict error handling, full `go test` coverage on non-Wine logic, and automated GitHub Actions release builds.

### Non-Goals (Out of Scope for v0.1.0)
- Full static or dynamic binary-to-native ELF recompilation.
- Heavy graphical desktop GUI (TUI/CLI output only in v0.1.0).
- Kernel-level anti-cheat or DRM bypassing.

---

## 2. Target Environment & System Dependencies
- **Target OS:** Ubuntu 22.04 LTS / 24.04 LTS (and compatible Debian/Linux distributions), `amd64` primary, `arm64` best-effort where Wine/Box86/Box64 applies.
- **Go Version:** Go 1.22+
- **External Host Binaries (checked at runtime with actionable install hints):**
  - `wine` / `wine64` (required for prefix setup and running `.exe`)
  - `winetricks` (optional/required when recipes specify winetricks verbs or DLL overrides)
  - `wrestool` & `icotool` from `icoutils` (optional, for extracting `.ico`/`.png` icons from PE resources; fallback to default icon if missing)
  - `appimagetool` (optional, required only when `--appimage` flag is used)

---

## 3. CLI Interface & UX Design
Use `github.com/spf13/cobra` for command routing and `github.com/charmbracelet/lipgloss` (or clean ANSI helpers) for clear status output, dry-run inspection, and error messages.

### Commands & Flags
```bash
exe2app inspect <path/to/app.exe> [flags]
exe2app convert <path/to/app.exe> [flags]
exe2app install <path/to/setup_or_app.exe> [flags]
exe2app run <name_or_exe> [flags]
exe2app recipes list [flags]
exe2app version

```

#### `exe2app inspect <exe>`

Parses and prints metadata without mutating prefixes or system files:

* Architecture (`win32` / `amd64` / `.NET IL`)
* Subsystem (`GUI` / `CUI` / `Unknown`)
* Imported DLLs (deduplicated, sorted)
* Matched YAML recipes and proposed winetricks verbs / DLL overrides
* `--json`: Output structured JSON for scripting/debugging

#### `exe2app convert <exe>`

Executes the full pipeline:

* `--name <string>`: Custom app name (defaults to sanitized `.exe` stem)
* `--prefix-dir <path>`: Override prefix storage directory (default: `~/.local/share/exe2app/prefixes/<slug>`)
* `--recipes-dir <path>`: Override or add custom recipes directory (default: built-in embedded recipes + `~/.config/exe2app/recipes`)
* `--desktop`: Generate a `.desktop` entry in `~/.local/share/applications/` and wrapper script in `~/.local/local/bin/` (default: `true` unless `--no-desktop` or `--appimage` only)
* `--no-desktop`: Skip `.desktop` entry creation
* `--appimage`: Package the prefix + launcher into a standalone `<name>-x86_64.AppImage` in the current or `--output` directory
* `--output <dir>`: Output directory for exported artifacts (default: `.`)
* `--dry-run`: Print planned steps, recipe matches, and shell commands without executing mutations
* `--verbose`: Print underlying command stdout/stderr

#### `exe2app install <exe>`

Smart installer handling with automatic binary discovery:

1. Checks system capabilities (Vulkan support, GPU info)
2. Inspects PE file and resolves recipes
3. Smart DXVK handling: disables DXVK if Vulkan unavailable (falls back to WineD3D)
4. Provisions Wine prefix and installs dependencies via winetricks
5. Snapshots existing `.exe` files in prefix before running installer
6. Runs the installer/application
7. Scans for newly installed/updated `.exe` files (filters out uninstallers)
8. Identifies primary installed executable using heuristics (name match, size, location)
9. Creates launcher pointing to installed binary (not installer)

* `--name <string>`: Custom app name
* `--prefix-dir <path>`: Override prefix directory
* `--recipes-dir <path>`: Override recipes directory
* `--verbose`: Print underlying command output

**Smart Installer Detection:**
- Snapshots `drive_c/Program Files`, `drive_c/Program Files (x86)`, `drive_c/users/*/AppData` before running
- After execution, discovers newly created/updated `.exe` files
- Filters out uninstallers (`unins*.exe`, `uninstall*.exe`)
- Selects primary executable based on: name match, file size, Program Files preference

#### `exe2app run <name_or_exe>`

Quick-run a Windows application:

- If argument is a path to `.exe`: runs it directly with Wine
- If argument is an app name: finds installed app in prefix and launches it
- Searches `Program Files` for executables matching the app name
- Provides helpful error messages if app not found

* `--verbose`: Print underlying command output

**Examples:**
```bash
exe2app run /path/to/app.exe          # Run .exe directly
exe2app run MyApp                     # Launch installed app by name
exe2app run capcut                    # Quick-launch CapCut
```

---

## 4. Architecture & Project Layout

```text
exe2app/
├── .github/
│   └── workflows/
│       └── ci.yml                 # go vet, go test, multi-arch build, release artifacts
├── cmd/
│   └── exe2app/
│       └── main.go                # Entrypoint & Cobra root command
├── internal/
│   ├── pe/
│   │   ├── inspector.go           # PE header, arch, subsystem, .NET CLR, and DLL import parser
│   │   └── inspector_test.go      # Unit tests with synthetic/fixture PE bytes
│   ├── recipe/
│   │   ├── schema.go              # YAML schema structs & validation rules
│   │   ├── loader.go              # Embedded + user recipe loading & matching engine
│   │   └── loader_test.go         # Matching precedence & glob/DLL rule tests
│   ├── wine/
│   │   ├── runner.go              # Command execution wrapper, WINEARCH, WINEPREFIX env helpers
│   │   ├── prefix.go              # Prefix creation, winetricks runner, registry/DLL overrides
│   │   ├── discover.go            # Installer detection & binary discovery
│   │   ├── discover_test.go       # Tests for binary snapshot & discovery
│   │   ├── system_check.go        # Hardware & Vulkan capability detection
│   │   └── system_check_test.go   # Tests for system capability detection
│   ├── icon/
│   │   └── extractor.go           # Icon extraction via wrestool/icotool + fallback PNG generator
│   ├── bundle/
│   │   ├── desktop.go             # Launcher script & XDG .desktop file generator
│   │   └── appimage.go            # AppDir layout builder & appimagetool invocation
│   └── ui/
│       └── printer.go             # Formatted CLI output, warnings, and dry-run reporting
├── recipes/
│   ├── vcrun.yaml                 # Visual C++ runtimes (VCRUNTIME140.dll, MSVCP140.dll, etc.)
│   ├── dotnet.yaml                # .NET indicators (mscoree.dll / CLR header)
│   └── d3d11-dxvk.yaml            # DirectX 11 / DXGI hints
├── go.mod
├── go.sum
├── LICENSE                        # MIT License
├── CONTRIBUTING.md
└── README.md

```

---

## 5. YAML Recipe Schema & Matching Rules

Recipes allow contributors to add support for runtimes and specific apps without touching Go code.

### Schema (`recipes/*.yaml`)

```yaml
name: vcrun2022
description: Microsoft Visual C++ 2015-2022 Redistributable runtime
priority: 50
match:
  exe_names: []                     # Optional glob patterns (e.g., "Setup*.exe", "MyApp.exe")
  dlls:                             # Case-insensitive DLL match (any match triggers unless all_dlls is true)
    - vcruntime140.dll
    - vcruntime140_1.dll
    - msvcp140.dll
  requires_dotnet: false            # Optional bool pointer: nil = don't care, true/false = must match
  arch: ""                          # Optional: "win32" or "amd64" (empty = any)
actions:
  wine_arch: ""                     # Optional: "win32" or "win64" hint
  winetricks:
    - vcrun2022
  dll_overrides:                    # e.g., "d3d11": "native,builtin"
    {}
  env:                              # Extra environment variables for launcher/prefix
    {}
  post_install_args: []             # Optional args passed to target .exe during setup mode

```

### Matching & Resolution Rules

1. Validate all YAML fields on load (reject empty `name`, invalid `wine_arch`, or malformed `dll_overrides`).
2. User recipes in `~/.config/exe2app/recipes` override built-in recipes with the same `name`.
3. Sort matching recipes by `priority` ascending (lower runs first), then alphabetically by `name`.
4. Deduplicate `winetricks` verbs while preserving first-seen order.
5. Merge `dll_overrides` and `env` deterministically; log a warning if two matching recipes conflict on the same key.

---

## 6. Execution Pipeline & Error Handling

1. **Preflight Check:** Verify input `.exe` exists and is a regular file; verify `wine` is in `PATH`.
2. **PE Inspection (`internal/pe`):**
* Use Go's standard library `debug/pe` to open the file safely and defer `Close()`.
* Detect `IMAGE_FILE_MACHINE_I386` (`win32`) vs `IMAGE_FILE_MACHINE_AMD64` (`amd64`).
* Check imported DLLs via `(*pe.File).ImportedLibraries()` (handle errors gracefully on packed/obfuscated binaries and report partial findings).
* Inspect data directories / CLR runtime header presence when available to flag `.NET` assemblies.


3. **Recipe Resolution (`internal/recipe`):** Match against loaded recipes and build an `ExecutionPlan`.
4. **Dry-Run Exit:** If `--dry-run` is set, print the `ExecutionPlan` and exit `0` without touching disk prefixes.
5. **Prefix & Runtime Provisioning (`internal/wine`):**
* Set `WINEPREFIX` and `WINEARCH` (`win32` for `win32` binaries/hints, `win64` for `amd64`).
* Initialize prefix cleanly (`wineboot -u` or `wine wineboot --init`) if not already initialized.
* If `winetricks` verbs exist, verify `winetricks` is installed; if missing, return a clear error explaining how to install `winetricks` on Ubuntu (`sudo apt install winetricks`) or rerun with `--no-winetricks` (if added).
* Apply DLL overrides via Wine registry (`reg add`) or documented `WINEDLLOVERRIDES` in the generated launcher.


6. **Icon & Packaging (`internal/icon`, `internal/bundle`):**
* Attempt icon extraction (`wrestool` -> `icotool`); if unavailable or no icon resource exists, generate a clean fallback PNG icon so `.desktop` and `AppImage` still have a valid icon path.
* Generate launcher script (`~/.local/local/bin/<slug>`) that sets `WINEPREFIX`, `WINEDLLOVERRIDES`, and recipe env vars, then runs `wine "<exe_path>" "$@"`.
* Write `~/.local/share/applications/exe2app-<slug>.desktop` and run `update-desktop-database` if available.
* If `--appimage` is requested, build an `AppDir` containing the launcher, prefix/app payload, `.desktop` file, and icon, then invoke `appimagetool` (returning a clear error with install instructions if `appimagetool` is not installed).



### Error Handling Standards

* Wrap errors with context using `fmt.Errorf("...: %w", err)`.
* Never swallow `Close()` or file-write errors silently in critical paths.
* Return non-zero exit codes on fatal errors; print actionable remediation steps for missing system tools.

---

## 7. Testing & CI/CD Requirements

* **Unit Tests:** Every package (`pe`, `recipe`, `wine`, `bundle`, `icon`) must have `*_test.go` tests. Use `t.TempDir()` for all filesystem and prefix tests; avoid relying on a real Wine installation in unit tests by abstracting command execution behind an interface (`CommandRunner`).
* **GitHub Actions (`.github/workflows/ci.yml`):**
* Run `gofmt -l .`, `go vet ./...`, and `go test -race ./...` on every push and pull request.
* Build `linux/amd64` and `linux/arm64` binaries on tag pushes (`v*`) and attach them + SHA256 checksums to GitHub Releases.



---

## 8. Coding Conventions for AI Agent

* Write idiomatic, well-structured Go following standard `gofmt` formatting.
* Keep functions focused and modular; split large files before they exceed ~300–400 lines.
* Include doc comments on exported types, functions, and CLI commands.
* Prefer standard library packages (`debug/pe`, `embed`, `os/exec`, `path/filepath`, `encoding/json`) and minimal, well-maintained external dependencies (`spf13/cobra`, `gopkg.in/yaml.v3`, `charmbracelet/lipgloss`).
