package tree

import (
	"fmt"
	"strings"

	"github.com/krmcbride/tg-summarize/internal/parser"
)

// AttributeChange represents a change to a resource attribute
type AttributeChange struct {
	Name      string
	Before    string
	After     string
	Sensitive bool
}

// TreeNode represents a node in the resource address tree
type TreeNode struct {
	Name         string
	Action       string            // create, update, delete, replace (only for leaf nodes)
	Children     []*TreeNode
	IsLeaf       bool
	ChangedAttrs []AttributeChange // Only populated for update/replace actions
}

// Tree represents a complete tree for a module
type Tree struct {
	Roots           []*TreeNode
	ProminentModule string
	Changes         parser.Changes
	TotalResources  int
}

// BuildTree creates a tree structure from a module's resources
func BuildTree(module *parser.Module) *Tree {
	tree := &Tree{
		Roots:          []*TreeNode{},
		Changes:        module.Changes,
		TotalResources: len(module.Resources),
	}

	// Build the tree from resource addresses
	for _, resource := range module.Resources {
		if resource.Action == "read" {
			continue // Skip data sources
		}

		parts := splitAddress(resource.Resource.Addr)
		addToTree(tree, parts, &resource)
	}

	// Determine the most prominent module name
	tree.ProminentModule = determineProminentModule(tree, module.Resources)

	return tree
}

// splitAddress splits a resource address into hierarchical parts
// Example: "module.foo.aws_instance.bar[0]" -> ["module", "foo", "aws_instance", "bar[0]"]
func splitAddress(address string) []string {
	var parts []string
	var current strings.Builder
	inBracket := false

	for _, char := range address {
		switch char {
		case '[':
			inBracket = true
			current.WriteRune(char)
		case ']':
			inBracket = false
			current.WriteRune(char)
		case '.':
			if !inBracket {
				if current.Len() > 0 {
					parts = append(parts, current.String())
					current.Reset()
				}
			} else {
				current.WriteRune(char)
			}
		default:
			current.WriteRune(char)
		}
	}

	// Add the last part
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}

	return parts
}

// addToTree adds a resource to the tree structure
func addToTree(tree *Tree, parts []string, resource *parser.ResourceChange) {
	if len(parts) == 0 {
		return
	}

	// Find or create root node
	var root *TreeNode
	for _, r := range tree.Roots {
		if r.Name == parts[0] {
			root = r
			break
		}
	}
	if root == nil {
		root = &TreeNode{
			Name:     parts[0],
			Children: []*TreeNode{},
		}
		tree.Roots = append(tree.Roots, root)
	}

	// Navigate/create the rest of the path
	current := root
	for i := 1; i < len(parts); i++ {
		isLast := i == len(parts)-1

		// Find or create child node
		var child *TreeNode
		for _, c := range current.Children {
			if c.Name == parts[i] {
				child = c
				break
			}
		}
		if child == nil {
			child = &TreeNode{
				Name:     parts[i],
				Children: []*TreeNode{},
				IsLeaf:   isLast,
			}
			current.Children = append(current.Children, child)
		}

		if isLast {
			child.Action = resource.Action
			child.IsLeaf = true

			// Extract changed attributes for update/replace actions
			if resource.Action == "update" || resource.Action == "replace" {
				child.ChangedAttrs = extractChangedAttributes(resource)
			}
		}

		current = child
	}
}

// extractChangedAttributes compares before/after values and returns changed attributes
func extractChangedAttributes(resource *parser.ResourceChange) []AttributeChange {
	var changes []AttributeChange

	// Only works with show format (has Before/After maps)
	if resource.Before == nil || resource.After == nil {
		return changes
	}

	// Find all keys that exist in either before or after
	allKeys := make(map[string]bool)
	for key := range resource.Before {
		allKeys[key] = true
	}
	for key := range resource.After {
		allKeys[key] = true
	}

	// Compare values for each key
	for key := range allKeys {
		beforeVal := resource.Before[key]
		afterVal := resource.After[key]

		// Check if values are different
		beforeStr := fmt.Sprintf("%v", beforeVal)
		afterStr := fmt.Sprintf("%v", afterVal)

		if beforeStr != afterStr {
			// Check if this is a sensitive field
			sensitive := isSensitiveField(key)

			// Truncate long values
			if len(beforeStr) > 100 {
				beforeStr = beforeStr[:100] + "..."
			}
			if len(afterStr) > 100 {
				afterStr = afterStr[:100] + "..."
			}

			changes = append(changes, AttributeChange{
				Name:      key,
				Before:    beforeStr,
				After:     afterStr,
				Sensitive: sensitive,
			})
		}
	}

	return changes
}

// isSensitiveField checks if a field name indicates sensitive data
func isSensitiveField(name string) bool {
	sensitiveKeywords := []string{
		"password", "secret", "token", "key", "credential",
		"private", "certificate", "auth",
	}

	lowerName := strings.ToLower(name)
	for _, keyword := range sensitiveKeywords {
		if strings.Contains(lowerName, keyword) {
			return true
		}
	}
	return false
}

// determineProminentModule finds the most meaningful module name from the tree
func determineProminentModule(tree *Tree, resources []parser.ResourceChange) string {
	// Count occurrences of each module in the resources
	moduleCounts := make(map[string]int)

	for _, resource := range resources {
		if resource.Action == "read" {
			continue
		}

		// Extract module name from resource address
		parts := splitAddress(resource.Resource.Addr)

		// Look for module.X pattern
		for i := 0; i < len(parts)-1; i++ {
			if parts[i] == "module" && i+1 < len(parts) {
				moduleName := parts[i+1]
				moduleCounts[moduleName]++
			}
		}

		// If no module found, check if it's a root-level resource with a meaningful name
		if len(moduleCounts) == 0 && len(parts) > 0 {
			// Use the resource type as a fallback (e.g., "aws_launch_template")
			if !strings.HasPrefix(parts[0], "module") {
				moduleCounts[parts[0]]++
			}
		}
	}

	// Find the most common module
	var prominentModule string
	maxCount := 0
	for module, count := range moduleCounts {
		if count > maxCount {
			maxCount = count
			prominentModule = module
		}
	}

	// If still no module found, use "(root)"
	if prominentModule == "" {
		prominentModule = "(root)"
	}

	return prominentModule
}

// FormatTree returns a string representation of the tree
func FormatTree(tree *Tree, useColor bool) string {
	var sb strings.Builder

	// Header with prominent module and changes
	header := fmt.Sprintf("%s (%s)", tree.ProminentModule, formatChanges(tree.Changes, useColor))
	sb.WriteString(header)
	sb.WriteString("\n")

	// Print each root node
	for i, root := range tree.Roots {
		isLast := i == len(tree.Roots)-1
		printNode(&sb, root, "", isLast, useColor)
	}

	return sb.String()
}

// printNode recursively prints a tree node with proper formatting
func printNode(sb *strings.Builder, node *TreeNode, prefix string, isLast bool, useColor bool) {
	// Determine the connector symbol
	connector := "├─"
	if isLast {
		connector = "└─"
	}

	// Print the current node
	sb.WriteString(prefix)
	sb.WriteString(connector)
	sb.WriteString(" ")
	sb.WriteString(node.Name)

	// Add action symbol for leaf nodes
	if node.IsLeaf && node.Action != "" {
		sb.WriteString(" ")
		sb.WriteString(formatAction(node.Action, useColor))
	}

	sb.WriteString("\n")

	// Prepare prefix for children
	childPrefix := prefix
	if isLast {
		childPrefix += "   "
	} else {
		childPrefix += "│  "
	}

	// Print changed attributes if this is a leaf node with changes
	if node.IsLeaf && len(node.ChangedAttrs) > 0 {
		printChangedAttributes(sb, node.ChangedAttrs, childPrefix, useColor)
	}

	// Print children
	for i, child := range node.Children {
		isLastChild := i == len(node.Children)-1
		printNode(sb, child, childPrefix, isLastChild, useColor)
	}
}

// printChangedAttributes prints the changed attributes under a resource node
func printChangedAttributes(sb *strings.Builder, attrs []AttributeChange, prefix string, useColor bool) {
	if len(attrs) == 0 {
		return
	}

	// Add header
	sb.WriteString(prefix)
	sb.WriteString("Changed attributes:\n")

	// Print each changed attribute
	for _, attr := range attrs {
		sb.WriteString(prefix)
		sb.WriteString("  • ")
		sb.WriteString(attr.Name)
		sb.WriteString(": ")

		if attr.Sensitive {
			// For sensitive fields, just indicate it changed
			grayColor := "\033[90m"
			reset := "\033[0m"
			if !useColor {
				sb.WriteString("(sensitive value changed)")
			} else {
				sb.WriteString(grayColor)
				sb.WriteString("(sensitive value changed)")
				sb.WriteString(reset)
			}
		} else {
			// Show before -> after for non-sensitive fields
			grayColor := "\033[90m"
			reset := "\033[0m"

			if useColor {
				sb.WriteString(grayColor)
			}
			sb.WriteString(attr.Before)
			if useColor {
				sb.WriteString(reset)
			}

			sb.WriteString(" → ")

			if useColor {
				sb.WriteString(grayColor)
			}
			sb.WriteString(attr.After)
			if useColor {
				sb.WriteString(reset)
			}
		}

		sb.WriteString("\n")
	}
}

// formatChanges formats the change counts with optional colors
func formatChanges(changes parser.Changes, useColor bool) string {
	add := fmt.Sprintf("+%d", changes.Add)
	change := fmt.Sprintf("~%d", changes.Change)
	remove := fmt.Sprintf("-%d", changes.Remove)

	if useColor {
		add = fmt.Sprintf("\033[32m+%d\033[0m", changes.Add)
		change = fmt.Sprintf("\033[33m~%d\033[0m", changes.Change)
		remove = fmt.Sprintf("\033[31m-%d\033[0m", changes.Remove)
	}

	return fmt.Sprintf("%s %s %s", add, change, remove)
}

// formatAction returns the colored action symbol
func formatAction(action string, useColor bool) string {
	symbol := ""
	switch action {
	case "create":
		symbol = "+"
		if useColor {
			symbol = "\033[32m+\033[0m"
		}
	case "update":
		symbol = "~"
		if useColor {
			symbol = "\033[33m~\033[0m"
		}
	case "delete":
		symbol = "-"
		if useColor {
			symbol = "\033[31m-\033[0m"
		}
	case "replace":
		symbol = "±"
		if useColor {
			symbol = "\033[33m±\033[0m"
		}
	}
	return symbol
}
