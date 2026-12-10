# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Planned
- GUI configuration interface for recipes
- Batch conversion support
- Automatic update checking
- Wine version management
- Prefix backup/restore commands

## [0.1.0] - 2024-12-11

### ✨ Added

#### Core Features
- **PE File Inspection**: Complete Windows executable analysis
  - Architecture detection (win32/amd64)
  - Subsystem detection (GUI/CUI)
  - Imported DLL parsing (custom implementation)
  - .NET assembly detection
  - JSON output support for scripting

- **Recipe System**: Extensible YAML-based dependency resolution
  - 3 built-in recipes: vcrun2022, dotnet, d3d11-dxvk
  - User recipe override support
  - Priority-based matching
  - Glob pattern matching for executable names
  - Case-insensitive DLL matching
  - Winetricks verb deduplication
  - DLL override merging

- **Wine Prefix Management**: Isolated, per-application Wine prefixes
  - Automatic prefix initialization
  - WINEARCH configuration (win32/win64)
  - Winetricks integration
  - Environment variable management
  - DLL override application

- **Smart Installer Detection** (Phase 5):
  - Binary snapshot before installation
  - Post-install binary discovery
  - Automatic primary executable selection
  - Uninstaller filtering
  - Heuristic-based exe selection (name match, size, location)

- **Hardware Detection** (Phase 5):
  - Vulkan capability detection
  - GPU information gathering
  - Smart DXVK fallback (Vulkan → WineD3D)
  - WebView2 dependency detection

- **Quick Run Command** (Phase 5):
  - Direct .exe execution
  - App name-based launching
  - Program Files search
  - Helpful error messages

- **Icon Extraction**:
  - wrestool/icotool integration
  - Pure-Go fallback PNG generator
  - 64x64 default icons

- **Desktop Integration**:
  - XDG .desktop file generation
  - Launcher script creation
  - Automatic menu integration
  - Icon association

- **AppImage Packaging**:
  - Complete AppDir structure assembly
  - appimagetool integration
  - Portable distribution support

- **CLI Interface**:
  - Beautiful colored output (lipgloss)
  - Dry-run mode
  - Verbose mode
  - JSON output
  - Progress indicators

#### Commands
- `exe2app inspect` - Analyze Windows executables
- `exe2app convert` - Convert .exe to native Linux launcher
- `exe2app install` - Smart installer handling
- `exe2app run` - Quick application launching
- `exe2app recipes list` - List available recipes
- `exe2app version` - Show version information

#### Installation
- One-line install script (`install.sh`)
- Multi-architecture support (amd64/arm64)
- Debian package (.deb) support
- Go install support
- Build from source instructions

#### Documentation
- Comprehensive README with examples
- Technical specification (SPEC.md)
- Contributing guide (CONTRIBUTING.md)
- Recipe creation guide
- FAQ (FAQ.md)
- Security policy (SECURITY.md)
- Code of Conduct (CODE_OF_CONDUCT.md)

#### Development
- Full test suite (70+ tests)
- Mock-friendly architecture (CommandRunner interface)
- CI/CD pipeline (GitHub Actions)
- Automated releases (GoReleaser)
- Multi-architecture builds
- SHA256 checksums

#### Community
- Issue templates (bug report, feature request, recipe submission)
- Pull request template
- GitHub Discussions integration
- Security vulnerability reporting
- Contributor Covenant Code of Conduct

### 🔧 Technical Details

#### Dependencies
- `github.com/spf13/cobra` - CLI framework
- `gopkg.in/yaml.v3` - YAML parsing
- `github.com/charmbracelet/lipgloss` - Terminal styling
- Standard library: `debug/pe`, `embed`, `os/exec`, `path/filepath`

#### Architecture
```
exe2app/
├── cmd/exe2app/          # CLI entrypoint
├── internal/
│   ├── pe/               # PE file inspection
│   ├── recipe/           # Recipe loading & matching
│   ├── wine/             # Wine prefix management
│   ├── icon/             # Icon extraction
│   ├── bundle/           # Desktop & AppImage generation
│   └── ui/               # CLI formatting
├── recipes/              # Built-in YAML recipes
└── .github/workflows/    # CI/CD
```

#### Testing
- Unit tests for all packages
- MockRunner for Wine command testing
- t.TempDir() for filesystem isolation
- Race condition detection (`go test -race`)

### 📊 Statistics
- **Lines of Code**: ~3,500
- **Test Coverage**: 70+ tests
- **Built-in Recipes**: 3
- **Supported Architectures**: 2 (amd64, arm64)
- **CLI Commands**: 6
- **Documentation Pages**: 7

### 🎯 Key Achievements
- ✅ Zero-config usability
- ✅ Isolated Wine prefixes (no pollution)
- ✅ Extensible recipe system
- ✅ Smart installer detection
- ✅ Hardware-aware DXVK handling
- ✅ Native Linux integration
- ✅ Comprehensive documentation
- ✅ Professional CI/CD pipeline
- ✅ Community-ready infrastructure

### 🐛 Known Issues
- Icon extraction may fail on some packed executables (fallback icon used)
- Some installers require manual intervention
- ARM64 support is best-effort (depends on Wine/Box64 availability)

### 📝 Notes
- This is the initial public release (v0.1.0)
- Focus on Ubuntu/Debian compatibility
- Community feedback welcome for future development
- Recipe contributions encouraged!

---

## Version History

### Versioning Scheme
- **Major** (X.0.0): Breaking changes
- **Minor** (0.X.0): New features, backwards compatible
- **Patch** (0.0.X): Bug fixes, no new features

### Release Schedule
- **Major releases**: As needed for breaking changes
- **Minor releases**: Every 2-3 months
- **Patch releases**: As needed for critical fixes

---

## Contributing

Want to see a feature in the next release? Check out:
- [CONTRIBUTING.md](CONTRIBUTING.md) - How to contribute
- [GitHub Issues](https://github.com/TheSeifDev/exe2app/issues) - Report bugs or request features
- [GitHub Discussions](https://github.com/TheSeifDev/exe2app/discussions) - Ask questions or share ideas

---

**Full changelog format**: [Keep a Changelog](https://keepachangelog.com/)
