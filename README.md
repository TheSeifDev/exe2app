<div align="center">

# 🍷 exe2app

### Run Windows apps on Linux — one command, zero config

**Inspect Windows executables, resolve dependencies automatically, and create native Linux launchers with isolated Wine prefixes.**

[![CI/CD](https://github.com/theseifdev/exe2app/actions/workflows/ci.yml/badge.svg)](https://github.com/theseifdev/exe2app/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/theseifdev/exe2app)](https://goreportcard.com/report/github.com/theseifdev/exe2app)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.22+-blue.svg)](https://go.dev/)
[![GitHub Stars](https://img.shields.io/github/stars/theseifdev/exe2app?style=social)](https://github.com/theseifdev/exe2app/stargazers)
[![GitHub Issues](https://img.shields.io/github/issues/theseifdev/exe2app)](https://github.com/theseifdev/exe2app/issues)
[![GitHub Discussions](https://img.shields.io/github/discussions/theseifdev/exe2app)](https://github.com/theseifdev/exe2app/discussions)
[![Downloads](https://img.shields.io/github/downloads/theseifdev/exe2app/total)](https://github.com/theseifdev/exe2app/releases)

[🚀 Installation](#-installation) • [📖 Usage](#-usage) • [🎨 Recipes](#-creating-custom-recipes) • [🤝 Contributing](#-contributing) • [💬 Discussions](https://github.com/theseifdev/exe2app/discussions) • [🐛 Issues](https://github.com/theseifdev/exe2app/issues)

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
- **🎮 Smart installer detection** — Automatically finds installed applications
- **🖥️ Hardware-aware** — Detects Vulkan support and optimizes DXVK usage
- **⚡ Quick-run command** — Launch installed apps by name

### 📊 Comparison

| Feature | exe2app | Manual Wine | Lutris | Bottles | PlayOnLinux |
|---------|---------|-------------|--------|---------|-------------|
| One-command install | ✅ | ❌ | ⚠️ | ⚠️ | ⚠️ |
| Zero config | ✅ | ❌ | ❌ | ⚠️ | ❌ |
| Isolated prefixes | ✅ | ⚠️ | ✅ | ✅ | ✅ |
| Auto dependency detection | ✅ | ❌ | ⚠️ | ⚠️ | ⚠️ |
| Native .desktop integration | ✅ | ❌ | ⚠️ | ✅ | ✅ |
| AppImage packaging | ✅ | ❌ | ❌ | ❌ | ❌ |
| Extensible recipes | ✅ | ❌ | ⚠️ | ❌ | ❌ |
| Hardware optimization | ✅ | ❌ | ⚠️ | ⚠️ | ❌ |
| CLI-first | ✅ | ✅ | ❌ | ❌ | ❌ |
| Lightweight | ✅ | ✅ | ❌ | ❌ | ❌ |

✅ = Full support | ⚠️ = Partial/Manual | ❌ = Not supported

### 🎯 Use Cases

**Perfect for:**
- 🎮 Running Windows games on Linux
- 💼 Using Windows-only productivity software
- 🎨 Accessing Windows design tools (Photoshop, etc.)
- 📱 Running mobile development tools
- 🏢 Enterprise applications that only run on Windows
- 🎓 Educational software that's Windows-only

**Not designed for:**
- ❌ Running Windows kernel-mode drivers
- ❌ Anti-cheat protected games (use Proton instead)
- ❌ Replacing native Linux alternatives when available

### 📈 By the Numbers

<div align="center">

| Metric | Value |
|--------|-------|
| ⭐ GitHub Stars | Growing! |
| 📦 Downloads | [![Downloads](https://img.shields.io/github/downloads/theseifdev/exe2app/total)](https://github.com/theseifdev/exe2app/releases) |
| 🧪 Tests | 70+ |
| 📝 Built-in Recipes | 3 |
| 🏗️ Architecture Support | amd64, arm64 |
| 📖 Documentation Pages | 7 |
| 🐛 Issues Resolved | [![Issues](https://img.shields.io/github/issues-closed/theseifdev/exe2app)](https://github.com/theseifdev/exe2app/issues?q=is%3Aissue+is%3Aclosed) |
| 💬 Discussions | [Active](https://github.com/theseifdev/exe2app/discussions) |

</div>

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

### One-Line Install (Recommended)

```bash
curl -fsSL https://raw.githubusercontent.com/TheSeifDev/exe2app/main/install.sh | sudo bash
```

This script automatically:
- Detects your architecture (amd64/arm64)
- Downloads the latest release
- Installs Wine, winetricks, and icoutils if missing
- Sets up exe2app in `/usr/local/bin`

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

### Install Windows Applications (Smart Installer Handling)

The `install` command intelligently handles Windows installers:

```bash
# Install an application (handles installers automatically)
exe2app install Setup.exe

# Custom app name
exe2app install Setup.exe --name "My Application"

# Verbose output
exe2app install Setup.exe --verbose
```

**What happens:**
1. Checks system capabilities (Vulkan support for DXVK)
2. Inspects the .exe and resolves dependencies
3. Smart DXVK handling: uses DXVK if Vulkan available, falls back to WineD3D otherwise
4. Creates isolated Wine prefix and installs dependencies
5. Snapshots existing files before running installer
6. Runs the installer (you complete the installation in the Wine window)
7. Automatically detects newly installed executables
8. Creates launcher pointing to the installed app (not the installer)

**Example workflow:**
```bash
$ exe2app install CapCutSetup.exe --name "CapCut"

Step 1: Checking system capabilities
   ✓ Vulkan detected (1.3.0)

Step 2: Inspecting PE file
   Architecture: amd64
   Subsystem: GUI

Step 3: Resolving recipes
   Matched recipes: vcrun2022, d3d11-dxvk

Step 4: Checking host tools
   ✓ Wine found: /usr/bin/wine
   ✓ Winetricks found: /usr/bin/winetricks

Step 5: Provisioning Wine prefix
   Prefix: ~/.local/share/exe2app/prefixes/capcut
   ✓ Prefix initialized

Step 6: Snapshotting existing binaries
   Found 0 existing executables

Step 7: Installing dependencies
   Running winetricks: vcrun2022, dxvk
   ✓ Dependencies installed

Step 8: Running application
   Launching installer/application...
   Complete the installation in the Wine window that appears.

Step 9: Discovering installed binaries
   Found 15 newly installed executables
   Primary executable: ~/.local/share/exe2app/prefixes/capcut/drive_c/Program Files/CapCut/CapCut.exe

Step 10: Extracting icon
   ✓ Icon: ~/.local/share/exe2app/prefixes/capcut/icons/capcut.png (extracted)

Step 11: Generating launcher
   ✓ Launcher: ~/.local/bin/capcut
   ✓ Desktop: ~/.local/share/applications/exe2app-capcut.desktop

Installation complete!
CapCut is ready to launch.
Run 'capcut' to start the application.
```

### Quick-Run Applications

```bash
# Run a .exe directly
exe2app run /path/to/app.exe

# Launch an installed app by name
exe2app run CapCut

# Quick-launch games or apps
exe2app run mygame
```

The `run` command:
- Runs `.exe` files directly if given a path
- Finds and launches installed apps by name
- Searches `Program Files` for matching executables
- Provides helpful suggestions if app not found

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

### 🌟 Contributors

Thanks to all our amazing contributors!

<a href="https://github.com/theseifdev/exe2app/graphs/contributors">
  <img src="https://contrib.rocks/image/github/theseifdev/exe2app" alt="Contributors" />
</a>

[Made with contrib.rocks](https://contrib.rocks)

## 💖 Support the Project

If you find exe2app useful, consider supporting its development:

- ⭐ **Star the repository** — It helps others discover the project
- 🐛 **Report bugs** — Help us improve by [reporting issues](https://github.com/theseifdev/exe2app/issues)
- 💡 **Suggest features** — Share your ideas in [Discussions](https://github.com/theseifdev/exe2app/discussions)
- 📝 **Contribute recipes** — Add support for your favorite Windows apps
- 💰 **Sponsor the project** — Support development on [GitHub Sponsors](https://github.com/sponsors/TheSeifDev)
- 📢 **Spread the word** — Tell your friends and colleagues about exe2app

## 📝 License

MIT © 2024 exe2app contributors

See [LICENSE](LICENSE) for details.

## 🙏 Acknowledgments

- **[Wine](https://www.winehq.org/)** — Making Windows apps possible on Linux
- **[winetricks](https://github.com/Winetricks/winetricks)** — Automated runtime installation
- **[AppImage](https://appimage.org/)** — Portable Linux applications
- **[cobra](https://github.com/spf13/cobra)** — CLI framework
- **[lipgloss](https://github.com/charmbracelet/lipgloss)** — Beautiful CLI styling

## 📮 Contact & Community

- **💬 Discussions:** [GitHub Discussions](https://github.com/theseifdev/exe2app/discussions) — Ask questions, share ideas, show off your setups
- **🐛 Issues:** [GitHub Issues](https://github.com/theseifdev/exe2app/issues) — Report bugs and request features
- **📖 FAQ:** [FAQ.md](FAQ.md) — Frequently asked questions
- **🔧 Troubleshooting:** [TROUBLESHOOTING.md](TROUBLESHOOTING.md) — Common issues and solutions
- **📋 Contributing:** [CONTRIBUTING.md](CONTRIBUTING.md) — How to contribute
- **🔒 Security:** [SECURITY.md](SECURITY.md) — Security policy
- **📜 Code of Conduct:** [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) — Community guidelines

## 📚 Documentation

- [📘 README](README.md) — You're reading it!
- [📗 SPEC.md](SPEC.md) — Technical specification
- [📙 CONTRIBUTING.md](CONTRIBUTING.md) — Contribution guide
- [📕 FAQ.md](FAQ.md) — Frequently asked questions
- [📓 TROUBLESHOOTING.md](TROUBLESHOOTING.md) — Troubleshooting guide
- [📔 CHANGELOG.md](CHANGELOG.md) — Version history

---

<div align="center">

### 🍷 Made with ❤️ for Linux users

**Running Windows apps on Linux has never been easier.**

[⭐ Star this repo](https://github.com/theseifdev/exe2app) if you find it useful!

[🚀 Get Started](#-installation) • [💬 Join Discussions](https://github.com/theseifdev/exe2app/discussions) • [🐛 Report Issue](https://github.com/theseifdev/exe2app/issues) • [💖 Sponsor](https://github.com/sponsors/TheSeifDev)

---

<sub>**Disclaimer:** exe2app is not affiliated with Microsoft, Wine, or any software mentioned. All trademarks belong to their respective owners.</sub>

</div>
