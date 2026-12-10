## Description

<!-- Please include a summary of the changes and which issue is fixed. -->
<!-- Please also include relevant motivation and context. -->

Fixes # (issue)

## Type of Change

<!-- Please delete options that are not relevant. -->

- [ ] 🐛 Bug fix (non-breaking change which fixes an issue)
- [ ] ✨ New feature (non-breaking change which adds functionality)
- [ ] 📝 New recipe (adds support for a new application/runtime)
- [ ] 💥 Breaking change (fix or feature that would cause existing functionality to not work as expected)
- [ ] 📚 Documentation update
- [ ] 🎨 Code style update (formatting, local variables)
- [ ] ♻️ Refactoring (no functional changes)
- [ ] ⚡ Performance improvement
- [ ] 🧪 Test update
- [ ] 🔧 Build/CI update

## Changes Made

<!-- Please describe the changes in detail -->

### Code Changes
- 
- 
- 

### Documentation Changes
- 
- 

## Testing

<!-- Please describe the tests that you ran to verify your changes. -->

### Test Environment
- OS: <!-- e.g., Ubuntu 22.04 LTS -->
- Wine version: <!-- e.g., wine-9.0 -->
- Go version: <!-- e.g., go1.22.0 -->

### Test Cases
<!-- Provide details on how you tested your changes -->

- [ ] Tested with `go test ./...`
- [ ] Tested with real Windows executable(s)
- [ ] Tested dry-run mode (`--dry-run`)
- [ ] Tested verbose mode (`--verbose`)
- [ ] Tested on multiple architectures (if applicable)

### Test Executables
<!-- If applicable, list the .exe files you tested with -->

- 
- 

## Recipe Changes (if applicable)

<!-- If you're adding or modifying a recipe, please provide details -->

### Recipe Name
<!-- e.g., vcrun2022, myapp-custom -->

### Application/Runtime
<!-- What Windows application or runtime does this recipe support? -->

### Testing Results
<!-- Did you test this recipe with the actual application? -->

- [ ] Recipe tested with actual Windows application
- [ ] Winetricks verbs verified
- [ ] DLL overrides tested
- [ ] Application launches successfully

## Checklist

<!-- Please check all that apply -->

### Code Quality
- [ ] My code follows the project's style guidelines
- [ ] I have performed a self-review of my code
- [ ] I have commented my code, particularly in hard-to-understand areas
- [ ] My changes generate no new warnings
- [ ] I have added tests that prove my fix is effective or that my feature works
- [ ] New and existing unit tests pass locally with my changes (`go test ./...`)
- [ ] Code is properly formatted (`gofmt -l .`)
- [ ] No `go vet` warnings (`go vet ./...`)

### Documentation
- [ ] I have updated the documentation accordingly
- [ ] I have updated the README.md (if needed)
- [ ] I have updated the CONTRIBUTING.md (if needed)
- [ ] I have added/updated code comments (if needed)

### Breaking Changes
- [ ] This is a breaking change
- [ ] I have updated the CHANGELOG.md
- [ ] I have documented the migration path

### Dependencies
- [ ] I have added new dependencies
- [ ] All new dependencies are documented and justified
- [ ] `go.mod` and `go.sum` are updated

## Screenshots (if applicable)

<!-- Add screenshots to help explain your changes -->

## Additional Context

<!-- Add any other context about the pull request here -->

## Related Issues

<!-- List any related issues here -->

Related: #

## For Maintainers

<!-- This section is for maintainers only -->

- [ ] Code review completed
- [ ] Tests pass on CI
- [ ] Documentation reviewed
- [ ] CHANGELOG.md updated
- [ ] Ready to merge

---

**Thank you for contributing to exe2app!** 🍷

<!-- 
Guidelines for PRs:
1. Keep PRs focused - one feature/fix per PR
2. Write clear commit messages
3. Reference related issues
4. Update documentation
5. Add tests for new functionality
6. Follow Go best practices
-->
