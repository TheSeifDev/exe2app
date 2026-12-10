# Frequently Asked Questions (FAQ)

Welcome to the exe2app FAQ! Find answers to common questions below.

## 🚀 Getting Started

### What is exe2app?

exe2app is a zero-config tool that makes running Windows applications on Linux as easy as:
```bash
exe2app install MyApp.exe
```

It automatically handles Wine prefixes, dependencies, DLL overrides, and creates native Linux launchers.

### Who is exe2app for?

- **Linux newcomers** switching from Windows who need their favorite apps
- **Gamers** wanting to run Windows games on Linux
- **Professionals** who need Windows-only software for work
- **Anyone** tired of manual Wine configuration

### What Linux distributions are supported?

- ✅ Ubuntu 22.04 LTS and later
- ✅ Ubuntu 24.04 LTS
- ✅ Debian 12 (Bookworm) and later
- ✅ Linux Mint 21 and later
- ✅ Pop!_OS 22.04 and later
- ⚠️ Other distributions: May work, but not officially tested

### What are the system requirements?

**Minimum:**
- 64-bit Linux (amd64 or arm64)
- 2 GB RAM
- 1 GB disk space
- Internet connection (for downloading dependencies)

**Recommended:**
- 4 GB RAM or more
- 10 GB free disk space
- Vulkan-capable GPU (for DXVK support)

---

## 📦 Installation

### How do I install exe2app?

**Quick method (recommended):**
```bash
curl -fsSL https://raw.githubusercontent.com/TheSeifDev/exe2app/main/install.sh | sudo bash
```

**Alternative methods:**
```bash
# Go install
go install github.com/TheSeifDev/exe2app/cmd/exe2app@latest

# Build from source
git clone https://github.com/TheSeifDev/exe2app.git
cd exe2app
go build -o exe2app ./cmd/exe2app
sudo mv exe2app /usr/local/bin/
```

### Do I need to install Wine first?

**No!** The install script automatically installs Wine and other dependencies.

If you install manually, you'll need:
```bash
sudo apt install wine winetricks icoutils
```

### Why does the install script need sudo?

The script needs sudo to:
1. Install system packages (wine, winetricks, icoutils)
2. Copy exe2app to `/usr/local/bin`

After installation, you run exe2app as a normal user (no sudo needed).

---

## 🎯 Usage

### What's the difference between `install` and `convert`?

**`exe2app install`** (recommended for installers):
- Smart installer detection
- Automatically finds the installed application
- Creates launcher for the installed app, not the installer
- Best for: Setup.exe, Install.exe, etc.

**`exe2app convert`** (for portable apps):
- Direct conversion without installer detection
- Creates launcher for the specific .exe
- Best for: Portable apps, single .exe files

### How do I run an installed application?

After installation, you have several options:

1. **Applications Menu**: Look for the app in your desktop environment's app launcher
2. **Command line**: Use the app name
   ```bash
   capcut
   photoshop
   mygame
   ```
3. **Quick run**: 
   ```bash
   exe2app run AppName
   ```

### Can I run multiple Windows apps at the same time?

**Yes!** Each app gets its own isolated Wine prefix, so they don't interfere with each other.

### How do I uninstall a Windows app?

exe2app doesn't have an uninstall command yet, but you can manually remove:

```bash
# Remove the prefix
rm -rf ~/.local/share/exe2app/prefixes/appname

# Remove the launcher
rm ~/.local/bin/appname

# Remove the .desktop file
rm ~/.local/share/applications/exe2app-appname.desktop
```

---

## 🔧 Troubleshooting

### "Wine not found" error

**Solution:**
```bash
sudo apt install wine
```

Or run the install script again:
```bash
curl -fsSL https://raw.githubusercontent.com/TheSeifDev/exe2app/main/install.sh | sudo bash
```

### Application crashes on launch

**Try these steps:**

1. **Check Vulkan support:**
   ```bash
   vulkaninfo | grep "Vulkan Instance Version"
   ```
   If not found, install Vulkan drivers:
   ```bash
   sudo apt install mesa-vulkan-drivers
   ```

2. **Run with verbose output:**
   ```bash
   exe2app install MyApp.exe --verbose
   ```

3. **Try WineD3D instead of DXVK:**
   Create a custom recipe that doesn't include DXVK:
   ```yaml
   name: myapp-no-dxvk
   match:
     exe_names: ["MyApp.exe"]
   actions:
     winetricks:
       - vcrun2022
     # No DXVK
   ```

### Installer doesn't complete

**Solutions:**

1. **Run the installer manually:**
   ```bash
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname wine Setup.exe
   ```

2. **Try a different Wine version:**
   ```bash
   sudo apt install wine64
   ```

3. **Check winetricks verbs:**
   ```bash
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks vcrun2022
   ```

### Icon extraction failed

This is usually not critical. exe2app will use a fallback icon.

If you want proper icons:
```bash
sudo apt install icoutils
```

### Application runs but graphics are slow

**Solutions:**

1. **Check if DXVK is enabled:**
   ```bash
   exe2app inspect MyApp.exe --json | grep -i dxvk
   ```

2. **Install Vulkan drivers:**
   ```bash
   # NVIDIA
   sudo apt install nvidia-driver-535
   
   # AMD
   sudo apt install mesa-vulkan-drivers
   
   # Intel
   sudo apt install mesa-vulkan-drivers
   ```

3. **Verify Vulkan works:**
   ```bash
   vkcube
   ```

### "Permission denied" when running app

Make sure the launcher is executable:
```bash
chmod +x ~/.local/bin/appname
```

---

## 🎨 Recipes

### What are recipes?

Recipes are YAML files that tell exe2app how to handle specific Windows applications. They define:
- Which DLLs to look for
- Which winetricks verbs to run
- DLL overrides to apply
- Environment variables to set

### How do I create a custom recipe?

Create a file in `~/.config/exe2app/recipes/`:

```yaml
# ~/.config/exe2app/recipes/myapp.yaml
name: myapp-custom
description: MyApp with custom settings
priority: 50

match:
  exe_names:
    - "MyApp.exe"
  dlls:
    - myruntime.dll

actions:
  winetricks:
    - vcrun2022
    - corefonts
  dll_overrides:
    myruntime.dll: native,builtin
  env:
    MYAPP_CONFIG: "/path/to/config"
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for the full recipe schema.

### Where should I put custom recipes?

```bash
~/.config/exe2app/recipes/
```

exe2app automatically loads recipes from this directory.

### Can I share my recipes?

**Yes!** Please submit them:
1. Open an issue with the "Recipe Submission" template
2. Or create a pull request adding your recipe to `recipes/`

---

## 🔒 Security & Privacy

### Is exe2app safe to use?

**Yes!** exe2app is:
- Open source (MIT license)
- Transparent (use `--verbose` to see all commands)
- Isolated (each app gets its own Wine prefix)
- Non-invasive (doesn't modify system Wine config)

### Does exe2app collect any data?

**No.** exe2app:
- Doesn't phone home
- Doesn't collect analytics
- Doesn't require an account
- Works completely offline (after installation)

### Can I trust the install script?

**Yes!** The install script:
- Is open source (review it [here](install.sh))
- Only downloads from official GitHub releases
- Uses SHA256 checksums
- Only installs from trusted repositories

---

## 🆘 Getting Help

### Where can I get help?

1. **GitHub Discussions**: [Ask questions](https://github.com/TheSeifDev/exe2app/discussions)
2. **GitHub Issues**: [Report bugs](https://github.com/TheSeifDev/exe2app/issues)
3. **README**: Check the [documentation](README.md)
4. **FAQ**: You're reading it! 😊

### How do I report a bug?

Use the [bug report template](https://github.com/TheSeifDev/exe2app/issues/new?template=bug_report.yml) and include:
- exe2app version (`exe2app version`)
- OS version (`lsb_release -a`)
- Wine version (`wine --version`)
- The .exe file you're trying to use
- Full output with `--verbose` flag

### How can I contribute?

See [CONTRIBUTING.md](CONTRIBUTING.md) for details on:
- Submitting recipes
- Reporting bugs
- Suggesting features
- Contributing code

---

## 🎓 Advanced Topics

### How do I use a custom Wine prefix?

```bash
exe2app install MyApp.exe --prefix-dir /path/to/custom/prefix
```

### How do I see what exe2app will do before it does it?

Use dry-run mode:
```bash
exe2app install MyApp.exe --dry-run
```

### How do I force 32-bit or 64-bit Wine?

Create a custom recipe:
```yaml
name: myapp-32bit
match:
  exe_names: ["MyApp.exe"]
actions:
  wine_arch: win32  # or win64
```

### How do I disable DXVK?

Create a recipe without DXVK:
```yaml
name: myapp-no-dxvk
match:
  exe_names: ["MyApp.exe"]
actions:
  winetricks:
    - vcrun2022
  # Don't include dxvk in winetricks
  # Don't include d3d11/dxgi in dll_overrides
```

---

## 📚 Additional Resources

- [README](README.md) - Main documentation
- [CONTRIBUTING.md](CONTRIBUTING.md) - Contribution guide
- [SPEC.md](SPEC.md) - Technical specification
- [WineHQ](https://www.winehq.org/) - Wine project
- [winetricks](https://github.com/Winetricks/winetricks) - winetricks project

---

**Still have questions?** [Ask in GitHub Discussions](https://github.com/TheSeifDev/exe2app/discussions) 💬
