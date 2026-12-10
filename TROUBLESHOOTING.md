# Troubleshooting Guide

This guide helps you diagnose and fix common issues with exe2app.

## Table of Contents

- [Installation Issues](#installation-issues)
- [Wine Issues](#wine-issues)
- [Application Issues](#application-issues)
- [Graphics Issues](#graphics-issues)
- [Performance Issues](#performance-issues)
- [Recipe Issues](#recipe-issues)
- [Getting Help](#getting-help)

---

## Installation Issues

### "command not found: exe2app"

**Problem:** exe2app is installed but not in PATH.

**Solution:**
```bash
# Check if exe2app is installed
which exe2app

# If not found, add to PATH
export PATH="$HOME/.local/bin:$PATH"

# Add to ~/.bashrc or ~/.zshrc for persistence
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

### "Permission denied" during installation

**Problem:** Install script needs sudo privileges.

**Solution:**
```bash
# Run with sudo
curl -fsSL https://raw.githubusercontent.com/TheSeifDev/exe2app/main/install.sh | sudo bash

# Or install manually without sudo
go install github.com/TheSeifDev/exe2app/cmd/exe2app@latest
```

### Installation fails on ARM64

**Problem:** Wine or dependencies not available for ARM64.

**Solution:**
```bash
# Install Box64 for running x86_64 binaries
sudo apt install box64

# Or use a different installation method
go install github.com/TheSeifDev/exe2app/cmd/exe2app@latest
```

---

## Wine Issues

### "Wine not found"

**Problem:** Wine is not installed or not in PATH.

**Solution:**
```bash
# Install Wine
sudo apt update
sudo apt install wine

# Verify installation
wine --version

# If still not found, check PATH
echo $PATH
```

### "Wine prefix initialization failed"

**Problem:** Wine cannot create or initialize a prefix.

**Solutions:**

1. **Check disk space:**
   ```bash
   df -h ~/.local/share/exe2app/
   ```

2. **Check permissions:**
   ```bash
   ls -ld ~/.local/share/exe2app/
   # Fix if needed
   chmod 755 ~/.local/share/exe2app/
   ```

3. **Remove corrupted prefix:**
   ```bash
   rm -rf ~/.local/share/exe2app/prefixes/appname
   # Then retry
   ```

4. **Test Wine manually:**
   ```bash
   WINEPREFIX=/tmp/test-wine wine wineboot --init
   ```

### "Winetricks command failed"

**Problem:** Winetricks is not installed or a verb failed.

**Solutions:**

1. **Install winetricks:**
   ```bash
   sudo apt install winetricks
   ```

2. **Update winetricks:**
   ```bash
   sudo winetricks --self-update
   ```

3. **Run verb manually to see error:**
   ```bash
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks vcrun2022
   ```

4. **Try alternative verb:**
   ```bash
   # Instead of vcrun2022, try individual packages
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks vcrun2019
   ```

### Wine crashes or hangs

**Problem:** Wine process freezes or crashes.

**Solutions:**

1. **Kill Wine processes:**
   ```bash
   wineserver -k
   pkill -9 wine
   ```

2. **Check for conflicting processes:**
   ```bash
   ps aux | grep wine
   ```

3. **Try a different Wine version:**
   ```bash
   # Install Wine staging
   sudo apt install wine-staging
   
   # Or use system Wine
   sudo apt install wine64
   ```

4. **Clear Wine cache:**
   ```bash
   rm -rf ~/.cache/wine
   ```

---

## Application Issues

### Application crashes on launch

**Problem:** Windows application crashes immediately after launch.

**Diagnostic steps:**

1. **Run with verbose output:**
   ```bash
   exe2app run AppName --verbose
   ```

2. **Check Wine debug output:**
   ```bash
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname WINEDEBUG=+all wine app.exe 2>&1 | tee wine-debug.log
   ```

3. **Check for missing dependencies:**
   ```bash
   exe2app inspect app.exe
   # Look at "Matched Recipes" section
   ```

4. **Try installing additional runtimes:**
   ```bash
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks vcrun2022 dotnet48 corefonts
   ```

**Common solutions:**

- **Missing Visual C++ runtime:**
  ```bash
  WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks vcrun2022
  ```

- **Missing .NET Framework:**
  ```bash
  WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks dotnet48
  ```

- **Missing fonts:**
  ```bash
  WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks corefonts allfonts
  ```

### Installer doesn't complete

**Problem:** Windows installer hangs or doesn't finish.

**Solutions:**

1. **Run installer manually:**
   ```bash
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname wine Setup.exe
   ```

2. **Try silent install:**
   ```bash
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname wine Setup.exe /S /v/qn
   ```

3. **Check installer logs:**
   ```bash
   # Look for log files in the prefix
   find ~/.local/share/exe2app/prefixes/appname -name "*.log" -exec tail -f {} \;
   ```

4. **Try a different installer version:**
   - Download an older/newer version of the installer
   - Try a portable version instead

### Application runs but doesn't work properly

**Problem:** Application launches but features don't work.

**Diagnostic steps:**

1. **Check for missing DLLs:**
   ```bash
   exe2app inspect app.exe --json | grep -i dll
   ```

2. **Install additional components:**
   ```bash
   # Common components
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks directx9
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks vcrun2022
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks dotnet48
   ```

3. **Check application logs:**
   ```bash
   # Look in the prefix for log files
   find ~/.local/share/exe2app/prefixes/appname -name "*.log" -o -name "*.txt"
   ```

4. **Try different Wine settings:**
   ```bash
   # Disable DXVK
   unset WINEDLLOVERRIDES
   
   # Use Windows XP mode
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks winxp
   ```

---

## Graphics Issues

### "Vulkan not detected"

**Problem:** exe2app reports no Vulkan support.

**Solutions:**

1. **Install Vulkan drivers:**
   ```bash
   # NVIDIA
   sudo apt install nvidia-driver-535 nvidia-vulkan-dev
   
   # AMD
   sudo apt install mesa-vulkan-drivers libvulkan1
   
   # Intel
   sudo apt install mesa-vulkan-drivers libvulkan1
   ```

2. **Verify Vulkan installation:**
   ```bash
   sudo apt install vulkan-tools
   vulkaninfo | head -20
   vkcube  # Test window
   ```

3. **Check GPU support:**
   ```bash
   lspci | grep -i vga
   ```

4. **Use WineD3D instead:**
   Create a recipe without DXVK:
   ```yaml
   name: myapp-wined3d
   match:
     exe_names: ["MyApp.exe"]
   actions:
     winetricks:
       - vcrun2022
     # No DXVK
   ```

### Graphics are slow or laggy

**Problem:** Application runs but graphics performance is poor.

**Solutions:**

1. **Enable DXVK (if not already):**
   ```bash
   exe2app inspect app.exe
   # Check if d3d11-dxvk recipe is matched
   ```

2. **Install DXVK manually:**
   ```bash
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks dxvk
   ```

3. **Check GPU drivers:**
   ```bash
   # NVIDIA
   nvidia-smi
   
   # AMD/Intel
   glxinfo | grep "OpenGL renderer"
   ```

4. **Adjust DXVK settings:**
   ```bash
   # In launcher script or environment
   export DXVK_HUD=fps,frametimes
   export DXVK_STATE_CACHE=1
   ```

5. **Lower in-game graphics settings:**
   - Reduce resolution
   - Lower texture quality
   - Disable anti-aliasing

### Black screen or graphical glitches

**Problem:** Application shows black screen or visual artifacts.

**Solutions:**

1. **Disable DXVK:**
   ```bash
   # Remove DXVK DLL overrides
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks renderer=gdi
   ```

2. **Try different renderer:**
   ```bash
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks renderer=gl
   ```

3. **Update GPU drivers:**
   ```bash
   sudo apt update
   sudo apt upgrade
   ```

4. **Check Wine version:**
   ```bash
   wine --version
   # Consider updating to latest Wine
   ```

---

## Performance Issues

### Application is very slow

**Problem:** Windows application runs much slower than expected.

**Solutions:**

1. **Check CPU usage:**
   ```bash
   top
   htop
   ```

2. **Enable DXVK for graphics:**
   ```bash
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks dxvk
   ```

3. **Allocate more RAM to Wine:**
   ```bash
   # In launcher script
   export WINEESYNC=1
   export WINEFSYNC=1
   ```

4. **Use a lighter desktop environment:**
   - Disable compositing
   - Use a lighter window manager

5. **Check for background processes:**
   ```bash
   ps aux | grep wine
   ```

### High CPU usage

**Problem:** Wine process uses 100% CPU.

**Solutions:**

1. **Enable performance tweaks:**
   ```bash
   export WINEESYNC=1
   export WINEFSYNC=1
   export WINEDEBUG=-all
   ```

2. **Limit FPS:**
   ```bash
   export DXVK_FRAME_RATE=60
   ```

3. **Check for infinite loops:**
   ```bash
   # Run with debug output
   WINEDEBUG=+all wine app.exe 2>&1 | grep -i "loop\|repeat"
   ```

### High memory usage

**Problem:** Wine process uses too much RAM.

**Solutions:**

1. **Monitor memory:**
   ```bash
   free -h
   htop
   ```

2. **Reduce Wine memory:**
   ```bash
   # Limit Wine's memory usage
   ulimit -v 4000000  # 4GB limit
   ```

3. **Close other applications:**
   ```bash
   # Free up memory
   sudo sync
   echo 3 | sudo tee /proc/sys/vm/drop_caches
   ```

---

## Recipe Issues

### Recipe doesn't match my application

**Problem:** exe2app doesn't detect the right dependencies.

**Solutions:**

1. **Check DLL imports:**
   ```bash
   exe2app inspect app.exe
   # Look at imported DLLs
   ```

2. **Create a custom recipe:**
   ```yaml
   # ~/.config/exe2app/recipes/myapp.yaml
   name: myapp-custom
   description: Custom recipe for MyApp
   priority: 50
   
   match:
     exe_names:
       - "MyApp.exe"
       - "myapp*.exe"
     dlls:
       - myruntime.dll
   
   actions:
     winetricks:
       - vcrun2022
       - dotnet48
     dll_overrides:
       myruntime.dll: native,builtin
   ```

3. **Test recipe matching:**
   ```bash
   exe2app inspect app.exe --json
   # Check "MatchedRecipes" field
   ```

### Winetricks verb fails

**Problem:** A winetricks verb in the recipe fails.

**Solutions:**

1. **Run verb manually:**
   ```bash
   WINEPREFIX=~/.local/share/exe2app/prefixes/appname winetricks verb_name
   ```

2. **Check verb name:**
   ```bash
   winetricks list-all | grep keyword
   ```

3. **Try alternative verb:**
   ```bash
   # Edit recipe to use different verb
   # e.g., vcrun2019 instead of vcrun2022
   ```

4. **Skip the verb:**
   ```yaml
   actions:
     winetricks:
       - vcrun2022
       # - problematic-verb  # Comment out
   ```

---

## Getting Help

### Before asking for help

1. **Check this guide** - Your issue might be listed above
2. **Check the FAQ** - [FAQ.md](FAQ.md)
3. **Search existing issues** - [GitHub Issues](https://github.com/TheSeifDev/exe2app/issues)
4. **Search discussions** - [GitHub Discussions](https://github.com/TheSeifDev/exe2app/discussions)

### Gathering diagnostic information

Run these commands and save the output:

```bash
# System info
uname -a
lsb_release -a

# exe2app version
exe2app version

# Wine version
wine --version

# Winetricks version
winetricks --version

# GPU info
lspci | grep -i vga
vulkaninfo | head -20

# exe2app output (with verbose)
exe2app install MyApp.exe --verbose 2>&1 | tee exe2app-output.log

# Wine debug output
WINEPREFIX=~/.local/share/exe2app/prefixes/appname WINEDEBUG=+all wine app.exe 2>&1 | tee wine-debug.log
```

### Reporting a bug

1. Go to [GitHub Issues](https://github.com/TheSeifDev/exe2app/issues/new/choose)
2. Choose "Bug Report" template
3. Fill in all required fields
4. Attach diagnostic information
5. Provide steps to reproduce

### Asking a question

1. Go to [GitHub Discussions](https://github.com/TheSeifDev/exe2app/discussions)
2. Choose appropriate category (Q&A, Help, etc.)
3. Describe your issue clearly
4. Include relevant information
5. Be patient for responses

---

## Additional Resources

- [README](README.md) - Main documentation
- [FAQ](FAQ.md) - Frequently asked questions
- [CONTRIBUTING.md](CONTRIBUTING.md) - Contribution guide
- [WineHQ AppDB](https://appdb.winehq.org/) - Application compatibility database
- [Winetricks](https://github.com/Winetricks/winetricks) - Winetricks documentation

---

**Still stuck?** [Ask in GitHub Discussions](https://github.com/TheSeifDev/exe2app/discussions) 💬
