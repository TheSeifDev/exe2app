# Contributing to exe2app

Thank you for your interest in contributing to exe2app! This guide will help you get started.

## Quick Start: Adding a New Recipe

The most common contribution is adding a new YAML recipe to support additional Windows software. **You can add a new recipe in under 5 minutes** — no Go knowledge required!

### Step 1: Fork and Clone

```bash
git clone https://github.com/TheSeifDev/exe2app.git
cd exe2app
```

### Step 2: Create Your Recipe

Create a new file in `recipes/` with a descriptive name (e.g., `recipes/myapp.yaml`):

```yaml
name: myapp-runtime
description: My Application runtime dependencies
priority: 50
match:
  exe_names:
    - "MyApp.exe"
    - "MyApp*.exe"
  dlls:
    - myruntime.dll
    - myhelper.dll
  requires_dotnet: false
  arch: ""  # "win32", "amd64", or "" for any
actions:
  wine_arch: ""  # "win32", "win64", or "" for auto
  winetricks:
    - vcrun2019
    - dotnet48
  dll_overrides:
    myruntime.dll: native,builtin
  env:
    MYAPP_CONFIG: "/opt/myapp/config"
  post_install_args: []
```

### Step 3: Test Your Recipe

```bash
# Build exe2app
go build -o exe2app ./cmd/exe2app

# Test with a real .exe
./exe2app inspect /path/to/MyApp.exe
./exe2app convert /path/to/MyApp.exe --dry-run
```

### Step 4: Submit a Pull Request

```bash
git add recipes/myapp.yaml
git commit -m "Add recipe for MyApp runtime"
git push origin main
```

Then open a PR on GitHub!

## Recipe Schema Reference

### Match Conditions

Recipes trigger when **any** of these conditions match:

- **`exe_names`**: Glob patterns matching the executable name (case-insensitive)
  - Examples: `"MyApp.exe"`, `"Setup*.exe"`, `"game_*.exe"`
  
- **`dlls`**: Imported DLL names (case-insensitive, any match triggers)
  - Examples: `"vcruntime140.dll"`, `"d3d11.dll"`, `"xinput1_3.dll"`
  
- **`requires_dotnet`**: Boolean — only match .NET assemblies
  - `true`: Only match .NET apps
  - `false`: Only match non-.NET apps
  - Omit: Match both
  
- **`arch`**: Architecture filter
  - `"win32"`: 32-bit only
  - `"amd64"`: 64-bit only
  - `""` or omit: Any architecture

**Important:** Recipes must specify at least one match condition. A recipe with no match criteria will never match any executable (this prevents accidentally matching everything).

### Actions

When a recipe matches, these actions are applied:

- **`wine_arch`**: Force Wine architecture (`"win32"`, `"win64"`, or `""` for auto)
  
- **`winetricks`**: List of winetricks verbs to run (in order)
  - Common verbs: `vcrun2019`, `vcrun2022`, `dotnet48`, `dxvk`, `corefonts`
  - See `winetricks list` for all options
  
- **`dll_overrides`**: Wine DLL override settings
  - Format: `"dll_name": "mode"`
  - Modes: `native`, `builtin`, `native,builtin`, `disabled`
  - Example: `{"d3d11": "native,builtin"}`
  
- **`env`**: Environment variables for the launcher
  - Format: `"VAR_NAME": "value"`
  
- **`post_install_args`**: Arguments passed to the .exe during setup mode

### Priority

- Lower numbers run first (default: 50)
- Use 10-20 for critical system runtimes
- Use 50 for application-specific recipes
- Use 80-100 for optional enhancements

## Testing Your Changes

### Run the Test Suite

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./...

# Run specific package tests
go test ./internal/pe/...
go test ./internal/recipe/...
```

### Manual Testing

```bash
# Inspect a PE file
./exe2app inspect /path/to/app.exe

# Dry-run conversion (no changes made)
./exe2app convert /path/to/app.exe --dry-run

# Full conversion
./exe2app convert /path/to/app.exe --name "My App"

# Build AppImage
./exe2app convert /path/to/app.exe --appimage --output ./dist
```

## Code Contributions

For Go code changes:

1. **Follow Go conventions**: Run `gofmt -w .` and `go vet ./...`
2. **Write tests**: All new code should have unit tests
3. **Update documentation**: Keep comments and README in sync
4. **Keep it focused**: One feature/fix per PR

### Project Structure

```
exe2app/
├── cmd/exe2app/          # CLI entrypoint
├── internal/
│   ├── pe/               # PE file inspection
│   ├── recipe/           # Recipe loading & matching
│   ├── wine/             # Wine prefix management
│   ├── icon/             # Icon extraction
│   ├── bundle/           # Desktop entry generation
│   └── ui/               # CLI formatting
├── recipes/              # YAML recipe files
└── .github/workflows/    # CI/CD
```

## Reporting Issues

When reporting bugs, include:

- **exe2app version**: `exe2app version`
- **OS**: `lsb_release -a` or `cat /etc/os-release`
- **Wine version**: `wine --version`
- **The .exe file**: Name, size, and what it's supposed to do
- **Command run**: The exact `exe2app` command you used
- **Output**: Full output with `--verbose` flag
- **Expected vs actual**: What you expected vs what happened

## Code of Conduct

Be respectful and constructive. We're all here to make Windows apps work better on Linux.

## Questions?

Open a GitHub Discussion or issue. We're happy to help!

---

**Thank you for contributing to exe2app!** 🍷
