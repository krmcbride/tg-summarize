package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/krmcbride/tg-summarize/internal/parser"
)

// VerboseFormatter shows detailed information including resource types and reasons
type VerboseFormatter struct {
	NoColor bool
}

// Format outputs the verbose format
func (f *VerboseFormatter) Format(modules []*parser.Module, w io.Writer) error {
	// Filter to only modules with changes
	changedModules := filterChanged(modules)

	if len(changedModules) == 0 {
		fmt.Fprintln(w, colorize("No changes detected across all modules.", colorGray, f.NoColor))
		return nil
	}

	fmt.Fprintln(w, colorize("Terragrunt Plan Details", colorBlue, f.NoColor))
	fmt.Fprintln(w, strings.Repeat("═", 80))
	fmt.Fprintln(w)

	// Print each module with full details
	for i, module := range changedModules {
		if i > 0 {
			fmt.Fprintln(w)
			fmt.Fprintln(w, strings.Repeat("─", 80))
			fmt.Fprintln(w)
		}

		// Module header
		moduleName := formatModuleName(module.Name)
		fmt.Fprintf(w, "%s\n", colorize(moduleName, colorBlue, f.NoColor))
		fmt.Fprintf(w, "  Change summary: %s\n", formatChanges(module.Changes, f.NoColor))
		fmt.Fprintf(w, "  Total resources affected: %s\n\n",
			colorize(fmt.Sprintf("%d", len(module.Resources)), colorYellow, f.NoColor))

		// Group resources by action for better organization
		grouped := groupResourcesByAction(module.Resources)

		// Display in order: create, update, replace, delete
		f.displayResourceGroup(w, "Resources to create", grouped["create"], colorGreen)
		f.displayResourceGroup(w, "Resources to update", grouped["update"], colorYellow)
		f.displayResourceGroup(w, "Resources to replace", grouped["replace"], colorYellow)
		f.displayResourceGroup(w, "Resources to delete", grouped["delete"], colorRed)
		f.displayResourceGroup(w, "Resources to read", grouped["read"], colorGray)
	}

	// Total summary
	fmt.Fprintln(w)
	fmt.Fprintln(w, strings.Repeat("═", 80))
	totalChanges := calculateTotalChanges(changedModules)
	fmt.Fprintf(w, "Summary: %d modules with changes, %s\n",
		len(changedModules),
		formatChanges(totalChanges, f.NoColor))

	return nil
}

// displayResourceGroup displays a group of resources with the same action
func (f *VerboseFormatter) displayResourceGroup(w io.Writer, title string, resources []parser.ResourceChange, titleColor string) {
	if len(resources) == 0 {
		return
	}

	fmt.Fprintf(w, "  %s:\n", colorize(title, titleColor, f.NoColor))
	for _, rc := range resources {
		// Full resource address
		fmt.Fprintf(w, "    • %s\n", rc.Resource.Addr)
		fmt.Fprintf(w, "      Type: %s\n", colorize(rc.Resource.ResourceType, colorGray, f.NoColor))

		// Show resource key if present
		if rc.Resource.ResourceKey != nil {
			fmt.Fprintf(w, "      Key: %v\n", colorize(fmt.Sprintf("%v", rc.Resource.ResourceKey), colorGray, f.NoColor))
		}

		// Show reason if present
		if rc.Reason != "" {
			fmt.Fprintf(w, "      Reason: %s\n", colorize(rc.Reason, colorGray, f.NoColor))
		}
	}
	fmt.Fprintln(w)
}

// groupResourcesByAction groups resources by their action type
func groupResourcesByAction(resources []parser.ResourceChange) map[string][]parser.ResourceChange {
	grouped := make(map[string][]parser.ResourceChange)
	for _, rc := range resources {
		grouped[rc.Action] = append(grouped[rc.Action], rc)
	}
	return grouped
}
