// Package ui provides CLI formatting and output helpers.
package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Printer handles formatted CLI output.
type Printer struct {
	out     io.Writer
	verbose bool

	// Styles
	titleStyle   lipgloss.Style
	successStyle lipgloss.Style
	warnStyle    lipgloss.Style
	errorStyle   lipgloss.Style
	dimStyle     lipgloss.Style
	labelStyle   lipgloss.Style
}

// NewPrinter creates a new Printer writing to stdout.
func NewPrinter(verbose bool) *Printer {
	return &Printer{
		out:     os.Stdout,
		verbose: verbose,
		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")),
		successStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")),
		warnStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")),
		errorStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("196")),
		dimStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")),
		labelStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("252")),
	}
}

// Title prints a styled title/header line.
func (p *Printer) Title(text string) {
	fmt.Fprintln(p.out, p.titleStyle.Render(text))
}

// Success prints a success message.
func (p *Printer) Success(text string) {
	fmt.Fprintln(p.out, p.successStyle.Render("✓ "+text))
}

// Warn prints a warning message.
func (p *Printer) Warn(text string) {
	fmt.Fprintln(p.out, p.warnStyle.Render("⚠ "+text))
}

// Error prints an error message.
func (p *Printer) Error(text string) {
	fmt.Fprintln(p.out, p.errorStyle.Render("✗ "+text))
}

// Info prints an informational message.
func (p *Printer) Info(text string) {
	fmt.Fprintln(p.out, text)
}

// Dim prints a dimmed/secondary message.
func (p *Printer) Dim(text string) {
	fmt.Fprintln(p.out, p.dimStyle.Render(text))
}

// Label prints a label-value pair.
func (p *Printer) Label(label, value string) {
	fmt.Fprintf(p.out, "%s %s\n", p.labelStyle.Render(label+":"), value)
}

// Verbose prints a message only if verbose mode is enabled.
func (p *Printer) Verbose(text string) {
	if p.verbose {
		fmt.Fprintln(p.out, p.dimStyle.Render(text))
	}
}

// Blank prints a blank line.
func (p *Printer) Blank() {
	fmt.Fprintln(p.out)
}

// InspectReport prints a formatted PE inspection report.
func (p *Printer) InspectReport(exePath string, arch, subsystem string, dlls []string, isDotNet bool, recipeNames []string) {
	p.Title("PE Inspection Report")
	p.Blank()
	p.Label("File", exePath)
	p.Label("Architecture", arch)
	p.Label("Subsystem", subsystem)
	if isDotNet {
		p.Label(".NET", "yes")
	}
	p.Blank()

	if len(dlls) > 0 {
		p.Label("Imported DLLs", fmt.Sprintf("%d", len(dlls)))
		for _, dll := range dlls {
			fmt.Fprintf(p.out, "  %s\n", p.dimStyle.Render(dll))
		}
	} else {
		p.Label("Imported DLLs", "none detected")
	}
	p.Blank()

	if len(recipeNames) > 0 {
		p.Label("Matched Recipes", fmt.Sprintf("%d", len(recipeNames)))
		for _, name := range recipeNames {
			fmt.Fprintf(p.out, "  %s\n", p.successStyle.Render(name))
		}
	} else {
		p.Label("Matched Recipes", "none")
	}
}

// DryRunReport prints a formatted dry-run execution plan.
func (p *Printer) DryRunReport(exePath, name, prefixPath string, winetricks []string, dllOverrides, env map[string]string) {
	p.Title("Dry Run — Execution Plan")
	p.Blank()
	p.Label("Executable", exePath)
	p.Label("App Name", name)
	p.Label("Prefix", prefixPath)
	p.Blank()

	p.Label("Steps", "")
	fmt.Fprintf(p.out, "  %s Initialize Wine prefix\n", p.dimStyle.Render("1."))
	if len(winetricks) > 0 {
		fmt.Fprintf(p.out, "  %s Run winetricks: %s\n",
			p.dimStyle.Render("2."),
			p.successStyle.Render(strings.Join(winetricks, ", ")))
	}
	if len(dllOverrides) > 0 {
		fmt.Fprintf(p.out, "  %s Apply DLL overrides: %s\n",
			p.dimStyle.Render("3."),
			p.successStyle.Render(formatMap(dllOverrides)))
	}
	fmt.Fprintf(p.out, "  %s Extract icon\n", p.dimStyle.Render("4."))
	fmt.Fprintf(p.out, "  %s Generate launcher & .desktop entry\n", p.dimStyle.Render("5."))
	p.Blank()

	if len(env) > 0 {
		p.Label("Environment", "")
		for k, v := range env {
			fmt.Fprintf(p.out, "  %s=%s\n", k, v)
		}
		p.Blank()
	}

	p.Dim("No changes were made. Remove --dry-run to execute.")
}

// RecipesList prints a list of loaded recipes.
func (p *Printer) RecipesList(recipes []RecipeInfo) {
	p.Title("Available Recipes")
	p.Blank()
	for _, r := range recipes {
		fmt.Fprintf(p.out, "  %s %s\n",
			p.labelStyle.Render(r.Name),
			p.dimStyle.Render(fmt.Sprintf("(priority: %d)", r.Priority)))
		if r.Description != "" {
			fmt.Fprintf(p.out, "    %s\n", r.Description)
		}
	}
}

// RecipeInfo holds recipe display info.
type RecipeInfo struct {
	Name        string
	Description string
	Priority    int
}

// PrintJSON outputs data as formatted JSON.
func (p *Printer) PrintJSON(v interface{}) error {
	enc := json.NewEncoder(p.out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func formatMap(m map[string]string) string {
	var parts []string
	for k, v := range m {
		parts = append(parts, fmt.Sprintf("%s=%s", k, v))
	}
	return strings.Join(parts, ", ")
}
