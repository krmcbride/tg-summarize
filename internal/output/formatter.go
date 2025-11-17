package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/krmcbride/tg-summarize/internal/parser"
)

// Formatter defines the interface for output formatters
type Formatter interface {
	Format(modules []*parser.Module, w io.Writer) error
}

// Options holds formatting options
type Options struct {
	NoColor bool
	Verbose bool
	Summary bool
}

// NewFormatter creates the appropriate formatter based on options
func NewFormatter(opts Options) Formatter {
	if opts.Summary {
		return &SummaryFormatter{NoColor: opts.NoColor}
	}
	if opts.Verbose {
		return &VerboseFormatter{NoColor: opts.NoColor}
	}
	// Use tree formatter as default
	return NewTreeFormatter(!opts.NoColor)
}

// DefaultFormatter shows per-module changes with resource lists
type DefaultFormatter struct {
	NoColor bool
}

// Format outputs the default format
func (f *DefaultFormatter) Format(modules []*parser.Module, w io.Writer) error {
	// Filter to only modules with changes
	changedModules := filterChanged(modules)

	if len(changedModules) == 0 {
		fmt.Fprintln(w, colorize("No changes detected across all modules.", colorGray, f.NoColor))
		return nil
	}

	// Print each module
	for i, module := range changedModules {
		if i > 0 {
			fmt.Fprintln(w) // Blank line between modules
		}

		// Module header with name
		moduleName := formatModuleName(module.Name)
		fmt.Fprintf(w, "%s\n", colorize(moduleName, colorBlue, f.NoColor))

		// Change summary line
		changeLine := fmt.Sprintf("  Changes: %s", formatChanges(module.Changes, f.NoColor))
		fmt.Fprintln(w, changeLine)

		// Resources list
		if len(module.Resources) > 0 {
			fmt.Fprintln(w, "  Resources:")
			for _, rc := range module.Resources {
				fmt.Fprintf(w, "    %s\n", formatResourceChange(rc, f.NoColor, false))
			}
		}
	}

	// Total summary
	fmt.Fprintln(w)
	fmt.Fprintln(w, strings.Repeat("─", 60))
	totalChanges := calculateTotalChanges(changedModules)
	fmt.Fprintf(w, "Total: %d modules with changes %s\n",
		len(changedModules),
		formatChanges(totalChanges, f.NoColor))

	return nil
}

// formatModuleName formats the module name
func formatModuleName(name string) string {
	if name == "root" {
		return "Module: (root)"
	}
	// Strip "module." prefix if present
	name = strings.TrimPrefix(name, "module.")
	return fmt.Sprintf("Module: %s", name)
}

// formatChanges formats the change counts with color
func formatChanges(c parser.Changes, noColor bool) string {
	add := colorize(fmt.Sprintf("+%d", c.Add), colorGreen, noColor)
	change := colorize(fmt.Sprintf("~%d", c.Change), colorYellow, noColor)
	remove := colorize(fmt.Sprintf("-%d", c.Remove), colorRed, noColor)
	return fmt.Sprintf("%s %s %s", add, change, remove)
}

// formatResourceChange formats a single resource change
func formatResourceChange(rc parser.ResourceChange, noColor bool, verbose bool) string {
	symbol := actionSymbol(rc.Action)
	color := actionColor(rc.Action)

	// Format the resource address
	addr := rc.Resource.Addr
	if !verbose {
		// Use the simpler resource address for default mode
		if rc.Resource.Module != "" {
			addr = rc.Resource.Module + "." + rc.Resource.Resource
		} else {
			addr = rc.Resource.Resource
		}
	}

	result := colorize(symbol+" "+addr, color, noColor)

	// Add reason if present and action is replace or delete
	if verbose && rc.Reason != "" {
		result += colorize(fmt.Sprintf(" (%s)", rc.Reason), colorGray, noColor)
	}

	return result
}

// actionSymbol returns the symbol for an action
func actionSymbol(action string) string {
	switch action {
	case "create":
		return "+"
	case "update":
		return "~"
	case "delete":
		return "-"
	case "replace":
		return "±"
	case "read":
		return "→"
	default:
		return "?"
	}
}

// actionColor returns the color for an action
func actionColor(action string) string {
	switch action {
	case "create":
		return colorGreen
	case "update":
		return colorYellow
	case "delete":
		return colorRed
	case "replace":
		return colorYellow // Yellow for replace since it's update-like
	case "read":
		return colorGray
	default:
		return colorReset
	}
}

// filterChanged returns only modules with changes
func filterChanged(modules []*parser.Module) []*parser.Module {
	var result []*parser.Module
	for _, m := range modules {
		if m.HasChanges() {
			result = append(result, m)
		}
	}
	return result
}

// calculateTotalChanges sums up changes across all modules
func calculateTotalChanges(modules []*parser.Module) parser.Changes {
	var total parser.Changes
	for _, m := range modules {
		total.Add += m.Changes.Add
		total.Change += m.Changes.Change
		total.Remove += m.Changes.Remove
	}
	return total
}
