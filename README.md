<div align="center">

# exe2app

### Run Windows Applications on Linux — One Command, Zero Configuration

**Inspect Windows executables, resolve dependencies automatically, and create native Linux launchers with isolated Wine prefixes.**

[![CI/CD](https://github.com/TheSeifDev/exe2app/actions/workflows/ci.yml/badge.svg)](https://github.com/TheSeifDev/exe2app/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/TheSeifDev/exe2app)](https://goreportcard.com/report/github.com/TheSeifDev/exe2app)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.22+-blue.svg)](https://go.dev/)
[![GitHub Stars](https://img.shields.io/github/stars/TheSeifDev/exe2app?style=social)](https://github.com/TheSeifDev/exe2app/stargazers)
[![GitHub Issues](https://img.shields.io/github/issues/TheSeifDev/exe2app)](https://github.com/TheSeifDev/exe2app/issues)
[![GitHub Discussions](https://img.shields.io/github/discussions/TheSeifDev/exe2app)](https://github.com/TheSeifDev/exe2app/discussions)
[![Downloads](https://img.shields.io/github/downloads/TheSeifDev/exe2app/total)](https://github.com/TheSeifDev/exe2app/releases)

[Installation](#installation) · [Usage](#usage) · [Recipes](#creating-custom-recipes) · [Contributing](#contributing) · [Discussions](https://github.com/TheSeifDev/exe2app/discussions) · [Issues](https://github.com/TheSeifDev/exe2app/issues)

</div>

---

## Overview

Running Windows applications on Linux traditionally requires manual configuration of Wine prefixes, DLL overrides, winetricks verbs, and desktop entries. Each application presents unique challenges, making the process time-consuming and error-prone.

**exe2app** automates this entire workflow. The tool inspects Windows executables, detects required dependencies (Visual C++ runtimes, .NET Framework, DirectX, etc.), provisions isolated Wine prefixes, and generates native Linux launchers—all through a single command.

```bash
exe2app convert MyApp.exe
```

### Core Features

- **Automated Inspection** — Detects architecture, subsystem, imported DLLs, and .NET assemblies without manual configuration
- **Intelligent Dependency Resolution** — Three built-in recipes for common runtimes (Visual C++, .NET, DirectX/DXVK)
- **Native Desktop Integration** — Generates `.desktop` entries and launcher scripts that integrate seamlessly with Linux environments
- **Portable Packaging** — Optional AppImage creation for distribution
- **Extensible Recipe System** — Add support for any application using simple YAML configuration files
- **Isolated Prefixes** — Each application receives its own Wine prefix, preventing conflicts and system pollution
- **Dry-Run Mode** — Preview all operations before execution
- **Smart Installer Detection** — Automatically identifies and launches installed applications
- **Hardware-Aware Optimization** — Detects Vulkan support and optimizes DXVK usage accordingly
- **Quick-Run Command** — Launch installed applications by name

### Comparison

| Feature | exe2app | Manual Wine | Lutris | Bottles | PlayOnLinux |
|---------|---------|-------------|--------|---------|-------------|
| One-command install | Full | None | Partial | Partial | Partial |
| Zero configuration | Full | None | None | Partial | None |
| Isolated prefixes | Full | Partial | Full | Full | Full |
| Auto dependency detection | Full | None | Partial | Partial | Partial |
| Native .desktop integration | Full | None | Partial | Full | Full |
| AppImage packaging | Full | None | None | None | None |
| Extensible recipes | Full | None | Partial | None | None |
| Hardware optimization | Full | None | Partial | Partial | None |
| CLI-first design | Full | Full | None | None | None |
| Lightweight footprint | Full | Full | None | None | None |

**Legend:** Full = Complete support | Partial = Manual intervention required | None = Not supported

### Use Cases

**Ideal Applications:**
- Windows games running on Linux
- Windows-exclusive productivity software
- Design and creative tools (Photoshop, etc.)
- Mobile development environments
- Enterprise applications with Windows-only requirements
- Educational software limited to Windows platforms

**Not Designed For:**
- Windows kernel-mode drivers
- Anti-cheat protected games (use Proton instead)
- Scenarios where native Linux alternatives exist

### Project Metrics

<div align="center">

| Metric | Value |
|--------|-------|
| GitHub Stars | Growing |
| Downloads | [![Downloads](https://img.shields.io/github/downloads/TheSeifDev/exe2app/total)](https://github.com/TheSeifDev/exe2app/releases) |
| Test Coverage | 70+ tests |
| Built-in Recipes | 3 |
| Architecture Support | amd64, arm64 |
| Documentation Pages | 7 |
| Issues Resolved | [![Issues](https://img.shields.io/github/issues-closed/TheSeifDev/exe2app)](https://github.com/TheSeifDev/exe2app/issues?q=is%3Aissue+is%3Aclosed) |
| Community Discussions | [Active](https://github.com/TheSeifDev/exe2app/discussions) |

</div>

## Demonstration

```
$ exe2app convert GameSetup.exe --name "Epic Game"

Step 1: Inspecting PE file
   Architecture: amd64
   Subsystem: GUI
   Imported DLLs: 12
   .NET: detected

Step 2: Resolving recipes
   Matched recipes: dotnet, d3d11-dxvk
   Winetricks verbs: dotnet48, dxvk

Step 3: Checking host tools
   [OK] Wine found: /usr/bin/wine
   [OK] Winetricks found: /usr/bin/winetricks

Step 4: Provisioning Wine prefix
   Prefix: ~/.local/share/exe2app/prefixes/epic-game
   [OK] Prefix initialized
   Running winetricks: dotnet48, dxvk
   [OK] Winetricks verbs applied

Step 5: Extracting icon
   [OK] Icon: ~/.local/share/exe2app/prefixes/epic-game/icons/epic-game.png (extracted)

Step 6: Generating launcher & .desktop entry
   [OK] Launcher: ~/.local/bin/epic-game
   [OK] Desktop: ~/.local/share/applications/exe2app-epic-game.desktop

Complete: Epic Game is ready to launch.
```

## Installation

### Automated Installation (Recommended)

```bash
curl -fsSL https://raw.githubusercontent.com/TheSeifDev/exe2app/main/install.sh | sudo bash
```

The installation script performs the following operations:
- Detects system architecture (amd64/arm64)
- Downloads the latest release
- Installs Wine, winetricks, and icoutils if not present
- Configures exe2app in `/usr/local/bin`

### Alternative Installation Methods

<details>
<summary><b>Download Release Binary</b></summary>

```bash
# Linux amd64
curl -LO https://github.com/TheSeifDev/exe2app/releases/latest/download/exe2app-linux-amd64
chmod +x exe2app-linux-amd64
sudo mv exe2app-linux-amd64 /usr/local/bin/exe2app

# Linux arm64
curl -LO https://github.com/TheSeifDev/exe2app/releases/latest/download/exe2app-linux-arm64
chmod +x exe2app-linux-arm64
sudo mv exe2app-linux-arm64 /usr/local/bin/exe2app
```
</details>

<details>
<summary><b>Debian/Ubuntu Package</b></summary>

```bash
# Download .deb package from releases
curl -LO https://github.com/TheSeifDev/exe2app/releases/latest/download/exe2app_*_linux_amd64.deb
sudo dpkg -i exe2app_*_linux_amd64.deb
```
</details>

<details>
<summary><b>Go Install</b></summary>

```bash
go install github.com/TheSeifDev/exe2app/cmd/exe2app@latest
```
</details>

<details>
<summary><b>Build from Source</b></summary>

```bash
git clone https://github.com/TheSeifDev/exe2app.git
cd exe2app
go build -o exe2app ./cmd/exe2app
sudo mv exe2app /usr/local/bin/
```
</details>

### System Dependencies

**Required:**
- Wine (`sudo apt install wine`)

**Optional (auto-detected with installation guidance):**
- winetricks — Runtime installation (`sudo apt install winetricks`)
- icoutils — Icon extraction (`sudo apt install icoutils`)
- appimagetool — AppImage creation ([download](https://github.com/AppImage/appimagetool/releases))

## Usage

### Inspect Windows Executables

```bash
# Human-readable output
exe2app inspect MyApp.exe

# JSON output for scripting
exe2app inspect MyApp.exe --json
```

**Sample Output:**
```
PE Inspection Report

File:         MyApp.exe
Architecture: amd64
Subsystem:    GUI
Imported DLLs: 8
  kernel32.dll
  user32.dll
  vcruntime140.dll
  ...

Matched Recipes: 1
  vcrun2022
```

### Convert to Native Linux Launcher

```bash
# Basic conversion (auto-detects name from executable)
exe2app convert MyApp.exe

# Custom application name
exe2app convert MyApp.exe --name "My Application"

# Dry-run mode (preview operations without execution)
exe2app convert MyApp.exe --dry-run

# Verbose output (display underlying commands)
exe2app convert MyApp.exe --verbose
```

### Install Windows Applications

The `install` command provides intelligent installer handling:

```bash
# Install application (automatic installer detection)
exe2app install Setup.exe

# Custom application name
exe2app install Setup.exe --name "My Application"

# Verbose output
exe2app install Setup.exe --verbose
```

**Installation Process:**
1. Evaluates system capabilities (Vulkan support for DXVK)
2. Inspects executable and resolves dependencies
3. Applies smart DXVK handling (uses DXVK if Vulkan available, falls back to WineD3D otherwise)
4. Creates isolated Wine prefix and installs dependencies
5. Snapshots existing files before installer execution
6. Runs installer (user completes installation in Wine window)
7. Detects newly installed executables automatically
8. Creates launcher targeting the installed application

**Example Workflow:**
```bash
$ exe2app install CapCutSetup.exe --name "CapCut"

Step 1: Checking system capabilities
   [OK] Vulkan detected (1.3.0)

Step 2: Inspecting PE file
   Architecture: amd64
   Subsystem: GUI

Step 3: Resolving recipes
   Matched recipes: vcrun2022, d3d11-dxvk

Step 4: Checking host tools
   [OK] Wine found: /usr/bin/wine
   [OK] Winetricks found: /usr/bin/winetricks

Step 5: Provisioning Wine prefix
   Prefix: ~/.local/share/exe2app/prefixes/capcut
   [OK] Prefix initialized

Step 6: Snapshotting existing binaries
   Found 0 existing executables

Step 7: Installing dependencies
   Running winetricks: vcrun2022, dxvk
   [OK] Dependencies installed

Step 8: Running application
   Launching installer/application...
   Complete the installation in the Wine window.

Step 9: Discovering installed binaries
   Found 15 newly installed executables
   Primary executable: ~/.local/share/exe2app/prefixes/capcut/drive_c/Program Files/CapCut/CapCut.exe

Step 10: Extracting icon
   [OK] Icon: ~/.local/share/exe2app/prefixes/capcut/icons/capcut.png (extracted)

Step 11: Generating launcher
   [OK] Launcher: ~/.local/bin/capcut
   [OK] Desktop: ~/.local/share/applications/exe2app-capcut.desktop

Installation complete.
CapCut is ready to launch.
Execute 'capcut' to start the application.
```

### Quick-Run Applications

```bash
# Execute .exe directly
exe2app run /path/to/app.exe

# Launch installed application by name
exe2app run CapCut

# Quick-launch applications
exe2app run mygame
```

The `run` command functionality:
- Executes `.exe` files directly when provided with a path
- Locates and launches installed applications by name
- Searches `Program Files` for matching executables
- Provides guidance when applications are not found

### Create Portable AppImage

```bash
# Package into standalone AppImage
exe2app convert MyApp.exe --appimage --output ./dist

# Output: ./dist/MyApp-x86_64.AppImage
```

### Advanced Options

```bash
# Custom prefix location
exe2app convert MyApp.exe --prefix-dir /opt/wine-prefixes

# Custom recipes directory
exe2app convert MyApp.exe --recipes-dir ~/.config/exe2app/recipes

# Skip .desktop entry creation
exe2app convert MyApp.exe --no-desktop
```

### List Available Recipes

```bash
exe2app recipes list
```

**Output:**
```
Available Recipes

  vcrun2022 (priority: 50)
    Microsoft Visual C++ 2015-2022 Redistributable runtime
  dotnet (priority: 40)
    Microsoft .NET Framework runtime
  d3d11-dxvk (priority: 60)
    DirectX 11 / DXGI - DXVK translation layer
```

## Creating Custom Recipes

Add support for any Windows application in minutes without coding.

Create a YAML file in `~/.config/exe2app/recipes/`:

```yaml
# ~/.config/exe2app/recipes/mygame.yaml
name: mygame-runtime
description: My Game runtime dependencies
priority: 50

match:
  exe_names:
    - "MyGame.exe"
    - "MyGame*.exe"
  dlls:
    - xinput1_3.dll
    - x3daudio1_7.dll
  requires_dotnet: false
  arch: ""

actions:
  wine_arch: ""
  winetricks:
    - xinput
    - directmusic
  dll_overrides:
    xinput1_3.dll: native,builtin
  env: {}
  post_install_args: []
```

### Recipe Schema

**Match Conditions** (any match triggers the recipe):
- `exe_names` — Glob patterns for executable names (case-insensitive)
- `dlls` — Imported DLL names (case-insensitive)
- `requires_dotnet` — Boolean: match only .NET assemblies
- `arch` — Architecture filter: `"win32"`, `"amd64"`, or `""` for any

**Note:** Recipes must specify at least one match condition to prevent accidentally matching all executables.

**Actions** (applied when recipe matches):
- `wine_arch` — Force Wine architecture: `"win32"`, `"win64"`, or `""` for auto
- `winetricks` — List of winetricks verbs to execute
- `dll_overrides` — Wine DLL override settings
- `env` — Environment variables for the launcher
- `post_install_args` — Arguments for setup mode

**Priority:** Lower numbers execute first (default: 50)

Refer to [CONTRIBUTING.md](CONTRIBUTING.md) for the complete recipe guide.

## Architecture

```
exe2app/
├── cmd/exe2app/          # CLI entrypoint (cobra)
├── internal/
│   ├── pe/               # PE file inspection (debug/pe)
│   ├── recipe/           # Recipe loading & matching
│   ├── wine/             # Wine prefix management
│   ├── icon/             # Icon extraction (wrestool/icotool)
│   ├── bundle/           # Desktop entry & AppImage generation
│   └── ui/               # CLI formatting (lipgloss)
├── recipes/              # Built-in YAML recipes
└── .github/workflows/    # CI/CD (GitHub Actions)
```

**Design Principles:**
- **Modular Packages** — Each component is independently testable
- **Mock-Friendly** — `CommandRunner` interface enables testing without Wine
- **Embedded Recipes** — Built-in recipes via `//go:embed`, user recipes override
- **Graceful Degradation** — Missing tools produce actionable errors, not crashes

## Contributing

Contributions are welcome in all forms:
- Adding new recipes (5 minutes, no coding required)
- Fixing bugs
- Implementing features
- Improving documentation

See [CONTRIBUTING.md](CONTRIBUTING.md) for detailed guidelines.

### Development Setup

```bash
# Clone the repository
git clone https://github.com/TheSeifDev/exe2app.git
cd exe2app

# Run tests
go test ./...

# Build
go build -o exe2app ./cmd/exe2app

# Run with verbose output
./exe2app convert test.exe --verbose
```

### Contributors

Thanks to all contributors who have helped shape this project.

<a href="https://github.com/TheSeifDev/exe2app/graphs/contributors">
  <img src="https://contrib.rocks/image/github/TheSeifDev/exe2app" alt="Contributors" />
</a>

[Made with contrib.rocks](https://contrib.rocks)

## Support the Project

If exe2app proves useful, consider supporting its development:

- **Star the repository** — Helps others discover the project
- **Report bugs** — Improves quality through [issue reports](https://github.com/TheSeifDev/exe2app/issues)
- **Suggest features** — Share ideas in [Discussions](https://github.com/TheSeifDev/exe2app/discussions)
- **Contribute recipes** — Extends support for Windows applications
- **Sponsor development** — Support ongoing work via [GitHub Sponsors](https://github.com/sponsors/TheSeifDev)
- **Share knowledge** — Inform colleagues about exe2app

## License

MIT © 2026 exe2app contributors

See [LICENSE](LICENSE) for details.

## Acknowledgments

- **[Wine](https://www.winehq.org/)** — Enables Windows application compatibility on Linux
- **[winetricks](https://github.com/Winetricks/winetricks)** — Automated runtime installation
- **[AppImage](https://appimage.org/)** — Portable Linux application format
- **[cobra](https://github.com/spf13/cobra)** — CLI framework
- **[lipgloss](https://github.com/charmbracelet/lipgloss)** — Terminal styling

## Contact & Community

- **Discussions:** [GitHub Discussions](https://github.com/TheSeifDev/exe2app/discussions) — Questions, ideas, and showcases
- **Issues:** [GitHub Issues](https://github.com/TheSeifDev/exe2app/issues) — Bug reports and feature requests
- **FAQ:** [FAQ.md](FAQ.md) — Frequently asked questions
- **Troubleshooting:** [TROUBLESHOOTING.md](TROUBLESHOOTING.md) — Common issues and solutions
- **Contributing:** [CONTRIBUTING.md](CONTRIBUTING.md) — Contribution guidelines
- **Security:** [SECURITY.md](SECURITY.md) — Security policy
- **Code of Conduct:** [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) — Community guidelines

## Documentation

- [README](README.md) — Current document
- [SPEC.md](SPEC.md) — Technical specification
- [CONTRIBUTING.md](CONTRIBUTING.md) — Contribution guide
- [FAQ.md](FAQ.md) — Frequently asked questions
- [TROUBLESHOOTING.md](TROUBLESHOOTING.md) — Troubleshooting guide
- [CHANGELOG.md](CHANGELOG.md) — Version history

---

<div align="center">

**Built for Linux users who need Windows applications.**

[Star this repository](https://github.com/TheSeifDev/exe2app) if you find it useful.

[Get Started](#installation) · [Join Discussions](https://github.com/TheSeifDev/exe2app/discussions) · [Report Issue](https://github.com/TheSeifDev/exe2app/issues) · [Sponsor](https://github.com/sponsors/TheSeifDev)

---

<sub>**Disclaimer:** exe2app is not affiliated with Microsoft, Wine, or any software mentioned. All trademarks belong to their respective owners.</sub>

</div>
