package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/krmcbride/tg-summarize/internal/parser"
)

// SummaryFormatter shows only high-level statistics
type SummaryFormatter struct {
	NoColor bool
}

// Format outputs the summary format
func (f *SummaryFormatter) Format(modules []*parser.Module, w io.Writer) error {
	changedModules := filterChanged(modules)
	unchangedCount := len(modules) - len(changedModules)

	fmt.Fprintln(w, colorize("Terragrunt Plan Summary", colorBlue, f.NoColor))
	fmt.Fprintln(w, strings.Repeat("═", 60))
	fmt.Fprintf(w, "Total modules analyzed: %s\n", colorize(fmt.Sprintf("%d", len(modules)), colorBlue, f.NoColor))
	fmt.Fprintf(w, "Modules with changes:   %s\n", colorize(fmt.Sprintf("%d", len(changedModules)), colorGreen, f.NoColor))
	fmt.Fprintf(w, "Modules without changes: %s\n", colorize(fmt.Sprintf("%d", unchangedCount), colorGray, f.NoColor))
	fmt.Fprintln(w)

	if len(changedModules) == 0 {
		fmt.Fprintln(w, colorize("No infrastructure changes detected.", colorGreen, f.NoColor))
		return nil
	}

	// Calculate and display total changes
	totalChanges := calculateTotalChanges(changedModules)
	fmt.Fprintln(w, "Total changes:")
	fmt.Fprintf(w, "  Resources to add:    %s\n", colorize(fmt.Sprintf("%d", totalChanges.Add), colorGreen, f.NoColor))
	fmt.Fprintf(w, "  Resources to change: %s\n", colorize(fmt.Sprintf("%d", totalChanges.Change), colorYellow, f.NoColor))
	fmt.Fprintf(w, "  Resources to remove: %s\n", colorize(fmt.Sprintf("%d", totalChanges.Remove), colorRed, f.NoColor))
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Overall: %s\n", formatChanges(totalChanges, f.NoColor))

	return nil
}
