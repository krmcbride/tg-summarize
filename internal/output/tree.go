package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/krmcbride/tg-summarize/internal/parser"
	"github.com/krmcbride/tg-summarize/internal/tree"
)

// TreeFormatter formats output as a tree structure
type TreeFormatter struct {
	useColor bool
}

// NewTreeFormatter creates a new tree formatter
func NewTreeFormatter(useColor bool) *TreeFormatter {
	return &TreeFormatter{
		useColor: useColor,
	}
}

// Format outputs modules in tree format
func (f *TreeFormatter) Format(modules []*parser.Module, w io.Writer) error {
	// Filter modules with changes
	var modulesWithChanges []*parser.Module
	for _, module := range modules {
		if module.HasChanges() {
			modulesWithChanges = append(modulesWithChanges, module)
		}
	}

	if len(modulesWithChanges) == 0 {
		fmt.Fprintln(w, "No changes detected")
		return nil
	}

	// Print title
	title := "Terragrunt Plan"
	if f.useColor {
		title = colorize(title, colorBlue, !f.useColor)
	}
	fmt.Fprintln(w, title)
	fmt.Fprintln(w, strings.Repeat("═", 80))
	fmt.Fprintln(w)

	// Build and print tree for each module
	for i, module := range modulesWithChanges {
		if i > 0 {
			fmt.Fprintln(w)
			fmt.Fprintln(w, strings.Repeat("─", 80))
			fmt.Fprintln(w)
		}

		t := tree.BuildTree(module)
		treeStr := tree.FormatTree(t, f.useColor)
		fmt.Fprint(w, treeStr)
	}

	// Print summary
	fmt.Fprintln(w)
	fmt.Fprintln(w, strings.Repeat("═", 80))

	totalAdd, totalChange, totalRemove := 0, 0, 0
	for _, module := range modulesWithChanges {
		totalAdd += module.Changes.Add
		totalChange += module.Changes.Change
		totalRemove += module.Changes.Remove
	}

	add := fmt.Sprintf("+%d", totalAdd)
	change := fmt.Sprintf("~%d", totalChange)
	remove := fmt.Sprintf("-%d", totalRemove)

	if f.useColor {
		add = colorize(add, colorGreen, !f.useColor)
		change = colorize(change, colorYellow, !f.useColor)
		remove = colorize(remove, colorRed, !f.useColor)
	}

	fmt.Fprintf(w, "Summary: %d modules with changes, %s %s %s\n",
		len(modulesWithChanges), add, change, remove)

	return nil
}
