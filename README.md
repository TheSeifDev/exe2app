<div align="center">

# 🍷 exe2app

### Run Windows apps on Linux — one command, zero config

**Inspect Windows executables, resolve dependencies automatically, and create native Linux launchers with isolated Wine prefixes.**

[![CI/CD](https://github.com/theseifdev/exe2app/actions/workflows/ci.yml/badge.svg)](https://github.com/theseifdev/exe2app/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/theseifdev/exe2app)](https://goreportcard.com/report/github.com/theseifdev/exe2app)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.22+-blue.svg)](https://go.dev/)

[Installation](#installation) • [Usage](#usage) • [Recipes](#creating-custom-recipes) • [Contributing](#contributing)

</div>

---

## ✨ Why exe2app?

**The problem:** Running Windows apps on Linux means wrestling with Wine prefixes, DLL overrides, winetricks verbs, and .desktop entries. Every app is different. Every setup is manual.

**The solution:** `exe2app` inspects your `.exe`, detects what it needs (Visual C++ runtimes, .NET, DirectX, etc.), provisions an isolated Wine prefix, and generates a native Linux launcher — **all in one command**.

```bash
# That's it. Really.
exe2app convert MyApp.exe
```

### 🎯 Features

- **🔍 Zero-config inspection** — Automatically detects architecture, subsystem, imported DLLs, and .NET assemblies
- **📦 Smart dependency resolution** — 3 built-in recipes for common runtimes (Visual C++, .NET, DirectX/DXVK)
- **🎨 Native integration** — Generates `.desktop` entries and launcher scripts that feel native
- **📱 Portable packaging** — Optional AppImage creation for distribution
- **🔧 Extensible recipes** — Add support for any app with a simple YAML file (no coding required)
- **🛡️ Isolated prefixes** — Each app gets its own Wine prefix — no pollution, no conflicts
- **⚡ Dry-run mode** — See what will happen before making changes

## 📺 Demo

<!-- TODO: Add terminal demo GIF here -->
<!-- ![exe2app demo](https://github.com/theseifdev/exe2app/assets/demo.gif) -->

```
$ exe2app convert GameSetup.exe --name "Epic Game"

🔍 Step 1: Inspecting PE file
   Architecture: amd64
   Subsystem: GUI
   Imported DLLs: 12
   .NET: detected

📦 Step 2: Resolving recipes
   Matched recipes: dotnet, d3d11-dxvk
   Winetricks verbs: dotnet48, dxvk

🔧 Step 3: Checking host tools
   ✓ Wine found: /usr/bin/wine
   ✓ Winetricks found: /usr/bin/winetricks

🍷 Step 4: Provisioning Wine prefix
   Prefix: ~/.local/share/exe2app/prefixes/epic-game
   ✓ Prefix initialized
   Running winetricks: dotnet48, dxvk
   ✓ Winetricks verbs applied

🎨 Step 5: Extracting icon
   ✓ Icon: ~/.local/share/exe2app/prefixes/epic-game/icons/epic-game.png (extracted)

🖥️  Step 6: Generating launcher & .desktop entry
   ✓ Launcher: ~/.local/bin/epic-game
   ✓ Desktop: ~/.local/share/applications/exe2app-epic-game.desktop

✅ Done!
   Epic Game is ready to launch.
```

## 🚀 Installation

### Option 1: Download Release (Recommended)

```bash
# Linux amd64
curl -LO https://github.com/theseifdev/exe2app/releases/latest/download/exe2app-*-linux-amd64
chmod +x exe2app-*-linux-amd64
sudo mv exe2app-*-linux-amd64 /usr/local/bin/exe2app

# Linux arm64
curl -LO https://github.com/theseifdev/exe2app/releases/latest/download/exe2app-*-linux-arm64
chmod +x exe2app-*-linux-arm64
sudo mv exe2app-*-linux-arm64 /usr/local/bin/exe2app
```

### Option 2: Go Install

```bash
go install github.com/theseifdev/exe2app/cmd/exe2app@latest
```

### Option 3: Build from Source

```bash
git clone https://github.com/theseifdev/exe2app.git
cd exe2app
go build -o exe2app ./cmd/exe2app
sudo mv exe2app /usr/local/bin/
```

### System Dependencies

**Required:**
- Wine (`sudo apt install wine`)

**Optional (auto-detected, with install hints if missing):**
- winetricks — for runtime installation (`sudo apt install winetricks`)
- icoutils — for icon extraction (`sudo apt install icoutils`)
- appimagetool — for AppImage creation ([download here](https://github.com/AppImage/appimagetool/releases))

## 📖 Usage

### Inspect a Windows Executable

```bash
# Human-readable output
exe2app inspect MyApp.exe

# JSON output for scripting
exe2app inspect MyApp.exe --json
```

**Output:**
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
# Basic conversion (auto-detects name from .exe)
exe2app convert MyApp.exe

# Custom app name
exe2app convert MyApp.exe --name "My Application"

# Dry-run (see what will happen without making changes)
exe2app convert MyApp.exe --dry-run

# Verbose output (show underlying commands)
exe2app convert MyApp.exe --verbose
```

### Create Portable AppImage

```bash
# Package everything into a standalone AppImage
exe2app convert MyApp.exe --appimage --output ./dist

# Result: ./dist/MyApp-x86_64.AppImage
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

## 🎨 Creating Custom Recipes

**Add support for any Windows app in under 5 minutes — no coding required!**

Create a YAML file in `~/.config/exe2app/recipes/` (or contribute it to the project!):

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

**Match conditions** (any match triggers the recipe):
- `exe_names` — Glob patterns for executable names (case-insensitive)
- `dlls` — Imported DLL names (case-insensitive)
- `requires_dotnet` — Boolean: only match .NET assemblies
- `arch` — Architecture filter: `"win32"`, `"amd64"`, or `""` for any

**Actions** (applied when recipe matches):
- `wine_arch` — Force Wine architecture: `"win32"`, `"win64"`, or `""` for auto
- `winetricks` — List of winetricks verbs to run
- `dll_overrides` — Wine DLL override settings
- `env` — Environment variables for the launcher
- `post_install_args` — Arguments for setup mode

**Priority:** Lower numbers run first (default: 50)

📚 **See [CONTRIBUTING.md](CONTRIBUTING.md) for the complete recipe guide!**

## 🏗️ Architecture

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

**Key design decisions:**
- **Modular packages** — Each component is independently testable
- **Mock-friendly** — `CommandRunner` interface enables testing without Wine
- **Embedded recipes** — Built-in recipes via `//go:embed`, user recipes override
- **Graceful degradation** — Missing tools produce actionable errors, not crashes

## 🤝 Contributing

**We love contributions!** Whether it's:
- 📝 Adding a new recipe (5 minutes, no coding!)
- 🐛 Fixing a bug
- ✨ Adding a feature
- 📖 Improving documentation

See [CONTRIBUTING.md](CONTRIBUTING.md) for details.

### Development Setup

```bash
# Clone the repository
git clone https://github.com/theseifdev/exe2app.git
cd exe2app

# Run tests
go test ./...

# Build
go build -o exe2app ./cmd/exe2app

# Run with verbose output
./exe2app convert test.exe --verbose
```

## 📝 License

MIT © 2024 exe2app contributors

See [LICENSE](LICENSE) for details.

## 🙏 Acknowledgments

- **[Wine](https://www.winehq.org/)** — Making Windows apps possible on Linux
- **[winetricks](https://github.com/Winetricks/winetricks)** — Automated runtime installation
- **[AppImage](https://appimage.org/)** — Portable Linux applications
- **[cobra](https://github.com/spf13/cobra)** — CLI framework
- **[lipgloss](https://github.com/charmbracelet/lipgloss)** — Beautiful CLI styling

## 📮 Contact

- **Issues:** [GitHub Issues](https://github.com/theseifdev/exe2app/issues)
- **Discussions:** [GitHub Discussions](https://github.com/theseifdev/exe2app/discussions)

---

<div align="center">

**Made with ❤️ for the Linux gaming community**

[Star this repo](https://github.com/theseifdev/exe2app) if you find it useful! ⭐

</div>
