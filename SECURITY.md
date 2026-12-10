# Security Policy

## Supported Versions

We release security updates for the following versions:

| Version | Supported          |
| ------- | ------------------ |
| 0.1.x   | :white_check_mark: |

## Reporting a Vulnerability

We take security seriously. If you discover a security vulnerability in exe2app, please report it responsibly.

### How to Report

**DO NOT** create a public GitHub issue for security vulnerabilities.

Instead, please report via one of these methods:

1. **Email**: Send details to [security@TheSeifDev.com](mailto:security@TheSeifDev.com)
2. **GitHub Security Advisory**: Use the [private vulnerability reporting](https://github.com/TheSeifDev/exe2app/security/advisories/new) feature

### What to Include

Please include as much information as possible:

- Type of vulnerability (e.g., command injection, path traversal, etc.)
- Full path of the source file(s) affected
- Step-by-step instructions to reproduce the issue
- Proof-of-concept or exploit code (if available)
- Impact of the vulnerability (what an attacker could do)
- Suggested fix (if you have one)

### Response Timeline

- **Initial Response**: Within 48 hours
- **Status Update**: Within 7 days
- **Resolution Target**: Within 30 days (depending on severity)

### What to Expect

1. We will acknowledge receipt of your report
2. We will investigate and validate the issue
3. We will develop and test a fix
4. We will release a security update
5. We will publicly disclose the vulnerability (after users have had time to update)
6. We will credit you in the release notes (unless you prefer to remain anonymous)

### Scope

Security vulnerabilities in:
- exe2app source code
- YAML recipe parsing
- Wine prefix management
- File handling and path resolution
- Command execution

### Out of Scope

- Vulnerabilities in Wine itself (report to WineHQ)
- Vulnerabilities in winetricks (report to winetricks)
- Social engineering attacks
- Denial of service attacks
- Physical security issues

## Security Best Practices for Users

When using exe2app:

1. **Only use trusted .exe files** - exe2app runs Windows executables through Wine
2. **Review recipes** - Check YAML recipes before using them
3. **Keep updated** - Use the latest version of exe2app
4. **Isolated prefixes** - Each app gets its own Wine prefix (default behavior)
5. **Report issues** - If something seems wrong, report it

## Security Features

exe2app includes several security-conscious design decisions:

- ✅ Isolated Wine prefixes per application
- ✅ No modifications to system Wine configuration
- ✅ Validated YAML recipe parsing
- ✅ Safe file path handling
- ✅ No execution of untrusted code without user consent
- ✅ Transparent operation (verbose mode shows all commands)

## Acknowledgments

We appreciate responsible disclosure and will credit security researchers who help improve exe2app's security.

Thank you for keeping exe2app and its users safe! 🛡️
