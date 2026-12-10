<div align="center">

<img src="https://readme-typing-svg.demolab.com?font=Fira+Code&size=25&pause=1000&color=00F73A&center=true&vCenter=true&width=600&lines=exe2app;Run+Windows+Apps+on+Linux;One+Command%2C+Zero+Config;Fast+•+Simple+•+Powerful" alt="Typing SVG" />

<br/>

**The ultimate tool for running Windows applications on Linux with zero configuration**

<br/>

<a href="https://github.com/theseifdev/exe2app/releases">
  <img src="https://img.shields.io/github/v/release/theseifdev/exe2app?style=for-the-badge&color=00F73A&labelColor=000000" alt="Release"/>
</a>
<a href="https://github.com/theseifdev/exe2app/actions/workflows/ci.yml">
  <img src="https://img.shields.io/github/actions/workflow/status/theseifdev/exe2app/ci.yml?style=for-the-badge&label=BUILD&color=00F73A&labelColor=000000" alt="Build"/>
</a>
<a href="https://goreportcard.com/report/github.com/theseifdev/exe2app">
  <img src="https://img.shields.io/badge/Go_Report_A+-00F73A?style=for-the-badge&labelColor=000000" alt="Go Report"/>
</a>
<a href="https://github.com/theseifdev/exe2app/blob/main/LICENSE">
  <img src="https://img.shields.io/github/license/theseifdev/exe2app?style=for-the-badge&color=00F73A&labelColor=000000" alt="License"/>
</a>

<br/>

<a href="https://github.com/theseifdev/exe2app">
  <img src="https://img.shields.io/github/stars/theseifdev/exe2app?style=for-the-badge&logo=github&color=FFD700&labelColor=000000" alt="Stars"/>
</a>
<a href="https://github.com/theseifdev/exe2app/issues">
  <img src="https://img.shields.io/github/issues/theseifdev/exe2app?style=for-the-badge&logo=github&color=FF6B6B&labelColor=000000" alt="Issues"/>
</a>
<a href="https://github.com/theseifdev/exe2app/network/members">
  <img src="https://img.shields.io/github/forks/theseifdev/exe2app?style=for-the-badge&logo=github&color=4ECDC4&labelColor=000000" alt="Forks"/>
</a>
<a href="https://github.com/theseifdev/exe2app/releases">
  <img src="https://img.shields.io/github/downloads/theseifdev/exe2app/total?style=for-the-badge&logo=github&color=95E1D3&labelColor=000000" alt="Downloads"/>
</a>

<br/>

<a href="#installation">
  <img src="https://img.shields.io/badge/⚡_Quick_Start-00F73A?style=for-the-badge&labelColor=000000" alt="Quick Start"/>
</a>
<a href="#documentation">
  <img src="https://img.shields.io/badge/📚_Documentation-4ECDC4?style=for-the-badge&labelColor=000000" alt="Documentation"/>
</a>
<a href="https://github.com/theseifdev/exe2app/discussions">
  <img src="https://img.shields.io/badge/💬_Discussions-FFD700?style=for-the-badge&labelColor=000000" alt="Discussions"/>
</a>

</div>

---

## 📑 Table of Contents

<details open>
<summary><b>Click to expand</b></summary>

- [🎯 Overview](#-overview)
- [✨ Features](#-features)
- [🚀 Quick Start](#-quick-start)
- [📦 Installation](#-installation)
- [📖 Usage](#-usage)
- [🎨 Custom Recipes](#-custom-recipes)
- [🏗️ Architecture](#-architecture)
- [🤝 Contributing](#-contributing)
- [📊 Statistics](#-statistics)
- [📚 Documentation](#-documentation)
- [🙏 Acknowledgments](#-acknowledgments)
- [📜 License](#-license)

</details>

---

## 🎯 Overview

<div align="center">

### 🔄 The Problem

Running Windows applications on Linux traditionally requires:
- ❌ Manual Wine prefix configuration
- ❌ Complex DLL override management
- ❌ Winetricks verb memorization
- ❌ Desktop entry creation
- ❌ Dependency troubleshooting

### ✅ The Solution

**exe2app** automates everything with a single command:

</div>

```bash
exe2app convert MyApp.exe
```

<div align="center">

**That's it. Really.**

</div>

---

## ✨ Features

<div align="center">

<table>
<tr>
<td width="33%" align="center">
<h3>🔍 Smart Detection</h3>
<p>Automatically detects architecture, subsystem, imported DLLs, and .NET assemblies</p>
</td>
<td width="33%" align="center">
<h3>📦 Dependency Resolution</h3>
<p>Three built-in recipes for Visual C++, .NET, and DirectX/DXVK runtimes</p>
</td>
<td width="33%" align="center">
<h3>🎨 Native Integration</h3>
<p>Generates .desktop entries and launcher scripts that feel native</p>
</td>
</tr>
<tr>
<td width="33%" align="center">
<h3>📱 Portable Packaging</h3>
<p>Optional AppImage creation for easy distribution</p>
</td>
<td width="33%" align="center">
<h3>🔧 Extensible Recipes</h3>
<p>Add support for any app with simple YAML configuration</p>
</td>
<td width="33%" align="center">
<h3>🛡️ Isolated Prefixes</h3>
<p>Each app gets its own Wine prefix - no conflicts</p>
</td>
</tr>
<tr>
<td width="33%" align="center">
<h3>⚡ Dry-Run Mode</h3>
<p>Preview all operations before execution</p>
</td>
<td width="33%" align="center">
<h3>🎮 Smart Installer</h3>
<p>Automatically detects and launches installed applications</p>
</td>
<td width="33%" align="center">
<h3>🖥️ Hardware-Aware</h3>
<p>Detects Vulkan support and optimizes DXVK usage</p>
</td>
</tr>
</table>

</div>

---

## 🚀 Quick Start

<div align="center">

### Get up and running in 30 seconds

</div>

```bash
# 1. Install exe2app
curl -fsSL https://raw.githubusercontent.com/TheSeifDev/exe2app/main/install.sh | sudo bash

# 2. Convert your first Windows app
exe2app convert MyApp.exe

# 3. Launch it!
myapp
```

<div align="center">

**That's all! Your Windows app is now running natively on Linux.** 🎉

</div>

---

## 📦 Installation

<div align="center">

### Choose your installation method

</div>

### 🎯 Recommended: One-Line Install

```bash
curl -fsSL https://raw.githubusercontent.com/TheSeifDev/exe2app/main/install.sh | sudo bash
```

<details>
<summary><b>📋 What the script does</b></summary>

- ✅ Detects your architecture (amd64/arm64)
- ✅ Downloads the latest release
- ✅ Installs Wine, winetricks, and icoutils if missing
- ✅ Sets up exe2app in `/usr/local/bin`
- ✅ Configures PATH automatically

</details>

### 📥 Alternative Methods

<details>
<summary><b>📦 Download Release Binary</b></summary>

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
<summary><b>🐧 Debian/Ubuntu Package</b></summary>

```bash
# Download .deb package
curl -LO https://github.com/TheSeifDev/exe2app/releases/latest/download/exe2app_*_linux_amd64.deb
sudo dpkg -i exe2app_*_linux_amd64.deb
```

</details>

<details>
<summary><b>🔧 Go Install</b></summary>

```bash
go install github.com/TheSeifDev/exe2app/cmd/exe2app@latest
```

</details>

<details>
<summary><b>🛠️ Build from Source</b></summary>

```bash
git clone https://github.com/TheSeifDev/exe2app.git
cd exe2app
go build -o exe2app ./cmd/exe2app
sudo mv exe2app /usr/local/bin/
```

</details>

### 🔧 System Dependencies

<div align="center">

| Dependency | Status | Installation |
|------------|--------|--------------|
| **Wine** | Required | `sudo apt install wine` |
| **winetricks** | Optional | `sudo apt install winetricks` |
| **icoutils** | Optional | `sudo apt install icoutils` |
| **appimagetool** | Optional | [Download here](https://github.com/AppImage/appimagetool/releases) |

</div>

---

## 📖 Usage

### 🔍 Inspect Windows Executables

```bash
# Human-readable output
exe2app inspect MyApp.exe

# JSON output for scripting
exe2app inspect MyApp.exe --json
```

<details>
<summary><b>📊 Sample Output</b></summary>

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

</details>

### 🔄 Convert to Native Linux Launcher

```bash
# Basic conversion
exe2app convert MyApp.exe

# Custom app name
exe2app convert MyApp.exe --name "My Application"

# Dry-run mode
exe2app convert MyApp.exe --dry-run

# Verbose output
exe2app convert MyApp.exe --verbose
```

### 📥 Install Windows Applications

```bash
# Smart installer handling
exe2app install Setup.exe

# Custom app name
exe2app install Setup.exe --name "My Application"
```

<details>
<summary><b>🎬 What happens during installation</b></summary>

1. ✅ Checks system capabilities (Vulkan support)
2. ✅ Inspects the .exe and resolves dependencies
3. ✅ Smart DXVK handling (Vulkan → WineD3D fallback)
4. ✅ Creates isolated Wine prefix
5. ✅ Snapshots existing files
6. ✅ Runs the installer
7. ✅ Detects newly installed executables
8. ✅ Creates launcher for the installed app

</details>

<details>
<summary><b>📺 Example Workflow</b></summary>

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
   Launching installer...

Step 9: Discovering installed binaries
   Found 15 newly installed executables
   Primary: ~/.local/share/exe2app/prefixes/capcut/drive_c/Program Files/CapCut/CapCut.exe

Step 10: Extracting icon
   [OK] Icon extracted

Step 11: Generating launcher
   [OK] Launcher: ~/.local/bin/capcut
   [OK] Desktop: ~/.local/share/applications/exe2app-capcut.desktop

Installation complete!
CapCut is ready to launch.
```

</details>

### ⚡ Quick-Run Applications

```bash
# Run .exe directly
exe2app run /path/to/app.exe

# Launch installed app by name
exe2app run CapCut

# Quick-launch
exe2app run mygame
```

### 📦 Create Portable AppImage

```bash
# Package into standalone AppImage
exe2app convert MyApp.exe --appimage --output ./dist
```

### 🎛️ Advanced Options

```bash
# Custom prefix location
exe2app convert MyApp.exe --prefix-dir /opt/wine-prefixes

# Custom recipes directory
exe2app convert MyApp.exe --recipes-dir ~/.config/exe2app/recipes

# Skip .desktop entry
exe2app convert MyApp.exe --no-desktop
```

---

## 🎨 Custom Recipes

<div align="center">

### Add support for any Windows app in 5 minutes

**No coding required!**

</div>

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

<details>
<summary><b>📋 Recipe Schema Reference</b></summary>

**Match Conditions:**
- `exe_names` — Glob patterns for executable names (case-insensitive)
- `dlls` — Imported DLL names (case-insensitive)
- `requires_dotnet` — Boolean: match only .NET assemblies
- `arch` — Architecture filter: `"win32"`, `"amd64"`, or `""` for any

**Actions:**
- `wine_arch` — Force Wine architecture: `"win32"`, `"win64"`, or `""` for auto
- `winetricks` — List of winetricks verbs to execute
- `dll_overrides` — Wine DLL override settings
- `env` — Environment variables for the launcher
- `post_install_args` — Arguments for setup mode

**Priority:** Lower numbers execute first (default: 50)

</details>

📚 **See [CONTRIBUTING.md](CONTRIBUTING.md) for the complete recipe guide!**

---

## 🏗️ Architecture

<div align="center">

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

</div>

<details>
<summary><b>🎯 Design Principles</b></summary>

- **Modular Packages** — Each component is independently testable
- **Mock-Friendly** — `CommandRunner` interface enables testing without Wine
- **Embedded Recipes** — Built-in recipes via `//go:embed`, user recipes override
- **Graceful Degradation** — Missing tools produce actionable errors, not crashes

</details>

---

## 🤝 Contributing

<div align="center">

### We love contributions!

</div>

Whether it's:
- 📝 Adding a new recipe (5 minutes, no coding!)
- 🐛 Fixing a bug
- ✨ Adding a feature
- 📖 Improving documentation

See [CONTRIBUTING.md](CONTRIBUTING.md) for details.

### 🛠️ Development Setup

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

<div align="center">

<a href="https://github.com/theseifdev/exe2app/graphs/contributors">
  <img src="https://contrib.rocks/image/github/theseifdev/exe2app?max=400&columns=20" alt="Contributors" />
</a>

</div>

---

## 📊 Statistics

<div align="center">

<table>
<tr>
<td align="center">
<h3>⭐ GitHub Stars</h3>
<h2>Growing!</h2>
</td>
<td align="center">
<h3>📦 Downloads</h3>
<h2><a href="https://github.com/theseifdev/exe2app/releases"><img src="https://img.shields.io/github/downloads/theseifdev/exe2app/total?style=for-the-badge&color=00F73A" alt="Downloads"/></a></h2>
</td>
<td align="center">
<h3>🧪 Tests</h3>
<h2>70+</h2>
</td>
</tr>
<tr>
<td align="center">
<h3>📝 Built-in Recipes</h3>
<h2>3</h2>
</td>
<td align="center">
<h3>🏗️ Architectures</h3>
<h2>amd64, arm64</h2>
</td>
<td align="center">
<h3>📖 Documentation</h3>
<h2>7 Pages</h2>
</td>
</tr>
<tr>
<td align="center">
<h3>🐛 Issues Resolved</h3>
<h2><a href="https://github.com/theseifdev/exe2app/issues?q=is%3Aissue+is%3Aclosed"><img src="https://img.shields.io/github/issues-closed/theseifdev/exe2app?style=for-the-badge&color=00F73A" alt="Issues"/></a></h2>
</td>
<td align="center">
<h3>💬 Discussions</h3>
<h2><a href="https://github.com/theseifdev/exe2app/discussions">Active</a></h2>
</td>
<td align="center">
<h3>📅 Last Updated</h3>
<h2><img src="https://img.shields.io/github/last-commit/theseifdev/exe2app?style=for-the-badge&color=00F73A" alt="Last Commit"/></h2>
</td>
</tr>
</table>

</div>

---

## 📚 Documentation

<div align="center">

<table>
<tr>
<td align="center" width="25%">
<a href="README.md">
<img src="https://img.shields.io/badge/README-00F73A?style=for-the-badge&logo=github&logoColor=white" alt="README"/>
</a>
<br/>
<b>You're reading it!</b>
</td>
<td align="center" width="25%">
<a href="SPEC.md">
<img src="https://img.shields.io/badge/SPEC-4ECDC4?style=for-the-badge&logo=github&logoColor=white" alt="SPEC"/>
</a>
<br/>
<b>Technical Specification</b>
</td>
<td align="center" width="25%">
<a href="CONTRIBUTING.md">
<img src="https://img.shields.io/badge/CONTRIBUTING-FFD700?style=for-the-badge&logo=github&logoColor=white" alt="CONTRIBUTING"/>
</a>
<br/>
<b>Contribution Guide</b>
</td>
<td align="center" width="25%">
<a href="FAQ.md">
<img src="https://img.shields.io/badge/FAQ-FF6B6B?style=for-the-badge&logo=github&logoColor=white" alt="FAQ"/>
</a>
<br/>
<b>FAQ</b>
</td>
</tr>
<tr>
<td align="center">
<a href="TROUBLESHOOTING.md">
<img src="https://img.shields.io/badge/TROUBLESHOOTING-95E1D3?style=for-the-badge&logo=github&logoColor=white" alt="TROUBLESHOOTING"/>
</a>
<br/>
<b>Troubleshooting</b>
</td>
<td align="center">
<a href="CHANGELOG.md">
<img src="https://img.shields.io/badge/CHANGELOG-F38181?style=for-the-badge&logo=github&logoColor=white" alt="CHANGELOG"/>
</a>
<br/>
<b>Version History</b>
</td>
<td align="center">
<a href="SECURITY.md">
<img src="https://img.shields.io/badge/SECURITY-AA96DA?style=for-the-badge&logo=github&logoColor=white" alt="SECURITY"/>
</a>
<br/>
<b>Security Policy</b>
</td>
<td align="center">
<a href="CODE_OF_CONDUCT.md">
<img src="https://img.shields.io/badge/CODE_OF_CONDUCT-FCBAD3?style=for-the-badge&logo=github&logoColor=white" alt="CODE_OF_CONDUCT"/>
</a>
<br/>
<b>Code of Conduct</b>
</td>
</tr>
</table>

</div>

---

## 🙏 Acknowledgments

<div align="center">

<table>
<tr>
<td align="center">
<a href="https://www.winehq.org/">
<img src="https://img.shields.io/badge/Wine-00F73A?style=for-the-badge&logo=wine&logoColor=white" alt="Wine"/>
</a>
<br/>
<small>Making Windows apps possible on Linux</small>
</td>
<td align="center">
<a href="https://github.com/Winetricks/winetricks">
<img src="https://img.shields.io/badge/winetricks-4ECDC4?style=for-the-badge&logo=github&logoColor=white" alt="winetricks"/>
</a>
<br/>
<small>Automated runtime installation</small>
</td>
<td align="center">
<a href="https://appimage.org/">
<img src="https://img.shields.io/badge/AppImage-FFD700?style=for-the-badge&logo=linux&logoColor=white" alt="AppImage"/>
</a>
<br/>
<small>Portable Linux applications</small>
</td>
</tr>
<tr>
<td align="center">
<a href="https://github.com/spf13/cobra">
<img src="https://img.shields.io/badge/cobra-FF6B6B?style=for-the-badge&logo=go&logoColor=white" alt="cobra"/>
</a>
<br/>
<small>CLI framework</small>
</td>
<td align="center">
<a href="https://github.com/charmbracelet/lipgloss">
<img src="https://img.shields.io/badge/lipgloss-95E1D3?style=for-the-badge&logo=go&logoColor=white" alt="lipgloss"/>
</a>
<br/>
<small>Beautiful CLI styling</small>
</td>
<td align="center">
<a href="https://go.dev/">
<img src="https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go"/>
</a>
<br/>
<small>Programming language</small>
</td>
</tr>
</table>

</div>

---

## 📜 License

<div align="center">

**MIT © 2024 exe2app contributors**

<a href="LICENSE">
<img src="https://img.shields.io/badge/License-MIT-00F73A?style=for-the-badge" alt="License"/>
</a>

</div>

---

<div align="center">

### 🍷 Built with ❤️ for Linux users

**Running Windows apps on Linux has never been easier.**

<br/>

<a href="#installation">
  <img src="https://img.shields.io/badge/⚡_Get_Started-00F73A?style=for-the-badge&labelColor=000000" alt="Get Started"/>
</a>
<a href="https://github.com/theseifdev/exe2app/discussions">
  <img src="https://img.shields.io/badge/💬_Join_Discussions-4ECDC4?style=for-the-badge&labelColor=000000" alt="Discussions"/>
</a>
<a href="https://github.com/theseifdev/exe2app/issues">
  <img src="https://img.shields.io/badge/🐛_Report_Issue-FF6B6B?style=for-the-badge&labelColor=000000" alt="Report Issue"/>
</a>
<a href="https://github.com/sponsors/TheSeifDev">
  <img src="https://img.shields.io/badge/💖_Sponsor-FFD700?style=for-the-badge&labelColor=000000" alt="Sponsor"/>
</a>

<br/>
<br/>

<a href="https://github.com/theseifdev/exe2app">
  <img src="https://img.shields.io/badge/⭐_Star_this_repo-FFD700?style=for-the-badge&logo=github&labelColor=000000" alt="Star"/>
</a>

<br/>
<br/>

<sub><b>Disclaimer:</b> exe2app is not affiliated with Microsoft, Wine, or any software mentioned. All trademarks belong to their respective owners.</sub>

</div>
