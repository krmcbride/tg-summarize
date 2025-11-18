package tree

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/krmcbride/tg-summarize/internal/parser"
)

// AttributeChange represents a change to a resource attribute
type AttributeChange struct {
	Name         string
	Before       string
	After        string
	Sensitive    bool
	IsStructured bool     // true if this is a JSON/complex diff
	DiffLines    []string // for structured diffs, each line of the diff
}

// TreeNode represents a node in the resource address tree
type TreeNode struct {
	Name         string
	Action       string // create, update, delete, replace (only for leaf nodes)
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

		// Check if values are different (use DeepEqual for complex types)
		if !reflect.DeepEqual(beforeVal, afterVal) {
			// Check if this is a sensitive field
			sensitive := isSensitiveField(key)

			change := AttributeChange{
				Name:      key,
				Sensitive: sensitive,
			}

			// Try to use structured diff for complex types or JSON strings
			var beforeJSON, afterJSON interface{}
			var useStructuredDiff bool

			// Check if values are already complex Go types
			beforeIsComplex := isComplexJSON(beforeVal)
			afterIsComplex := isComplexJSON(afterVal)

			if beforeIsComplex && afterIsComplex {
				// Both are already complex types (maps/slices)
				beforeJSON = beforeVal
				afterJSON = afterVal
				useStructuredDiff = true
			} else {
				// Try parsing as JSON strings
				beforeStr, beforeIsStr := beforeVal.(string)
				afterStr, afterIsStr := afterVal.(string)

				if beforeIsStr && afterIsStr {
					var beforeOk, afterOk bool
					beforeJSON, beforeOk = tryParseJSON(beforeStr)
					afterJSON, afterOk = tryParseJSON(afterStr)

					if beforeOk && afterOk && isComplexJSON(beforeJSON) && isComplexJSON(afterJSON) {
						useStructuredDiff = true
					}
				}
			}

			if useStructuredDiff && !sensitive {
				// Do structured comparison
				diffLines := compareJSON(beforeJSON, afterJSON, "")
				if len(diffLines) > 0 && len(diffLines) <= 20 {
					// Use structured diff if reasonable size
					change.IsStructured = true
					change.DiffLines = diffLines
				} else {
					// Fallback to truncated simple diff for huge changes
					beforeStr := formatValueForDisplay(beforeVal)
					afterStr := formatValueForDisplay(afterVal)
					change.Before = beforeStr
					change.After = afterStr
				}
			} else {
				// Simple value or sensitive, use simple before/after
				beforeStr := formatValueForDisplay(beforeVal)
				afterStr := formatValueForDisplay(afterVal)
				change.Before = beforeStr
				change.After = afterStr
			}

			changes = append(changes, change)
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

// tryParseJSON attempts to parse a string as JSON
func tryParseJSON(s string) (interface{}, bool) {
	var result interface{}
	if err := json.Unmarshal([]byte(s), &result); err != nil {
		return nil, false
	}
	return result, true
}

// isComplexJSON checks if a value is a complex JSON type (object or array)
func isComplexJSON(val interface{}) bool {
	switch val.(type) {
	case map[string]interface{}, []interface{}:
		return true
	default:
		return false
	}
}

// formatValueForDisplay formats a value for display, with truncation for long values
func formatValueForDisplay(val interface{}) string {
	// For complex types, try JSON encoding first for cleaner output
	switch val.(type) {
	case map[string]interface{}, []interface{}:
		if jsonBytes, err := json.Marshal(val); err == nil {
			jsonStr := string(jsonBytes)
			if len(jsonStr) > 100 {
				return jsonStr[:100] + "..."
			}
			return jsonStr
		}
	}

	// Fallback to Sprint formatting
	str := fmt.Sprintf("%v", val)
	if len(str) > 100 {
		return str[:100] + "..."
	}
	return str
}

// compareJSON recursively compares two JSON values and returns diff lines
func compareJSON(before, after interface{}, path string) []string {
	var diffs []string

	// If types are different, show the whole change
	if reflect.TypeOf(before) != reflect.TypeOf(after) {
		beforeStr := formatJSONValue(before)
		afterStr := formatJSONValue(after)
		diffs = append(diffs, fmt.Sprintf("%s:", path))
		diffs = append(diffs, fmt.Sprintf("  - %s", beforeStr))
		diffs = append(diffs, fmt.Sprintf("  + %s", afterStr))
		return diffs
	}

	switch beforeVal := before.(type) {
	case map[string]interface{}:
		afterVal := after.(map[string]interface{})
		diffs = append(diffs, compareJSONObjects(beforeVal, afterVal, path)...)

	case []interface{}:
		afterVal := after.([]interface{})
		diffs = append(diffs, compareJSONArrays(beforeVal, afterVal, path)...)

	default:
		// Primitive values - only add if different
		if !reflect.DeepEqual(before, after) {
			beforeStr := formatJSONValue(before)
			afterStr := formatJSONValue(after)
			diffs = append(diffs, fmt.Sprintf("%s: %s → %s", path, beforeStr, afterStr))
		}
	}

	return diffs
}

// compareJSONObjects compares two JSON objects
func compareJSONObjects(before, after map[string]interface{}, path string) []string {
	var diffs []string

	// Get all keys from both objects
	allKeys := make(map[string]bool)
	for key := range before {
		allKeys[key] = true
	}
	for key := range after {
		allKeys[key] = true
	}

	// Sort keys for consistent output
	var keys []string
	for key := range allKeys {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	// Compare each key
	for _, key := range keys {
		beforeVal, beforeExists := before[key]
		afterVal, afterExists := after[key]

		newPath := key
		if path != "" {
			newPath = path + "." + key
		}

		if !beforeExists {
			// Key added
			afterStr := formatJSONValue(afterVal)
			diffs = append(diffs, fmt.Sprintf("%s: + %s", newPath, afterStr))
		} else if !afterExists {
			// Key removed
			beforeStr := formatJSONValue(beforeVal)
			diffs = append(diffs, fmt.Sprintf("%s: - %s", newPath, beforeStr))
		} else {
			// Key exists in both, compare values
			diffs = append(diffs, compareJSON(beforeVal, afterVal, newPath)...)
		}
	}

	return diffs
}

// compareJSONArrays compares two JSON arrays
func compareJSONArrays(before, after []interface{}, path string) []string {
	var diffs []string

	// Strategy 1: If arrays are the same length, try positional comparison
	// This works well for arrays of objects that are being modified in place
	if len(before) == len(after) {
		// Compare element by element at each position
		allElementsSame := true
		for i := 0; i < len(before); i++ {
			newPath := fmt.Sprintf("%s[%d]", path, i)
			elementDiffs := compareJSON(before[i], after[i], newPath)
			if len(elementDiffs) > 0 {
				allElementsSame = false
				diffs = append(diffs, elementDiffs...)
			}
		}

		// If we found positional differences, return them
		if !allElementsSame {
			return diffs
		}

		// All elements are the same (shouldn't happen if caller checked, but handle it)
		return diffs
	}

	// Strategy 2: Arrays have different lengths
	// Check if the difference is small enough to show details
	lengthDiff := len(before) - len(after)
	if lengthDiff < 0 {
		lengthDiff = -lengthDiff
	}

	// If arrays differ by only a few elements and aren't huge, show set-based diff
	if lengthDiff <= 5 && len(before) <= 20 && len(after) <= 20 {
		// Build sets to find differences
		beforeSet := make(map[string]interface{})
		afterSet := make(map[string]interface{})

		for _, item := range before {
			key := fmt.Sprintf("%v", item)
			beforeSet[key] = item
		}
		for _, item := range after {
			key := fmt.Sprintf("%v", item)
			afterSet[key] = item
		}

		// Find removed items (in before but not in after)
		var removed []interface{}
		for key, item := range beforeSet {
			if _, exists := afterSet[key]; !exists {
				removed = append(removed, item)
			}
		}

		// Find added items (in after but not in before)
		var added []interface{}
		for key, item := range afterSet {
			if _, exists := beforeSet[key]; !exists {
				added = append(added, item)
			}
		}

		// If too many changes, show summary
		if len(removed) > 10 || len(added) > 10 {
			diffs = append(diffs, fmt.Sprintf("%s:", path))
			diffs = append(diffs, fmt.Sprintf("  - [%d items]", len(before)))
			diffs = append(diffs, fmt.Sprintf("  + [%d items]", len(after)))
			return diffs
		}

		// Show array changes with header and indentation
		if len(removed) > 0 || len(added) > 0 {
			// Add header to indicate array changes
			diffs = append(diffs, fmt.Sprintf("%s (array):", path))

			// Show removed items
			for _, item := range removed {
				itemStr := formatJSONValue(item)
				if len(itemStr) > 100 {
					itemStr = itemStr[:100] + "..."
				}
				diffs = append(diffs, fmt.Sprintf("  - %s", itemStr))
			}

			// Show added items
			for _, item := range added {
				itemStr := formatJSONValue(item)
				if len(itemStr) > 100 {
					itemStr = itemStr[:100] + "..."
				}
				diffs = append(diffs, fmt.Sprintf("  + %s", itemStr))
			}
		}

		return diffs
	}

	// Strategy 3: Arrays are very different - just show summary
	diffs = append(diffs, fmt.Sprintf("%s:", path))
	diffs = append(diffs, fmt.Sprintf("  - [%d items]", len(before)))
	diffs = append(diffs, fmt.Sprintf("  + [%d items]", len(after)))
	return diffs
}

// countArrayDifferences counts how many elements differ between two arrays
func countArrayDifferences(before, after []interface{}) int {
	count := 0
	maxLen := len(before)
	if len(after) > maxLen {
		maxLen = len(after)
	}

	for i := 0; i < maxLen; i++ {
		if i >= len(before) || i >= len(after) {
			count++
			continue
		}
		if !reflect.DeepEqual(before[i], after[i]) {
			count++
		}
	}
	return count
}

// formatJSONValue formats a JSON value as a compact string
func formatJSONValue(val interface{}) string {
	switch v := val.(type) {
	case string:
		return fmt.Sprintf(`"%s"`, v)
	case nil:
		return "null"
	case bool:
		return fmt.Sprintf("%t", v)
	case float64:
		// Format numbers without unnecessary decimals
		if v == float64(int64(v)) {
			return fmt.Sprintf("%d", int64(v))
		}
		return fmt.Sprintf("%v", v)
	case []interface{}:
		// Format array compactly
		if len(v) == 0 {
			return "[]"
		}
		if len(v) <= 3 {
			var items []string
			for _, item := range v {
				items = append(items, formatJSONValue(item))
			}
			return "[" + strings.Join(items, ", ") + "]"
		}
		return fmt.Sprintf("[...%d items...]", len(v))
	case map[string]interface{}:
		// Format object compactly
		if len(v) == 0 {
			return "{}"
		}
		return fmt.Sprintf("{...%d keys...}", len(v))
	default:
		return fmt.Sprintf("%v", v)
	}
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
			cyanColor := "\033[36m"
			reset := "\033[0m"
			if !useColor {
				sb.WriteString("(sensitive value changed)")
			} else {
				sb.WriteString(cyanColor)
				sb.WriteString("(sensitive value changed)")
				sb.WriteString(reset)
			}
			sb.WriteString("\n")
		} else if attr.IsStructured {
			// For structured diffs (JSON), show multiline diff
			sb.WriteString("\n")
			cyanColor := "\033[36m"
			greenColor := "\033[32m"
			redColor := "\033[31m"
			reset := "\033[0m"

			for _, line := range attr.DiffLines {
				sb.WriteString(prefix)
				sb.WriteString("      ")

				if useColor {
					// Color + lines green, - lines red
					if strings.HasPrefix(line, "  + ") {
						sb.WriteString(greenColor)
						sb.WriteString(line)
						sb.WriteString(reset)
					} else if strings.HasPrefix(line, "  - ") {
						sb.WriteString(redColor)
						sb.WriteString(line)
						sb.WriteString(reset)
					} else if strings.Contains(line, " → ") {
						// Lines with arrow: path in cyan, before in red, after in green
						// Format: "path: beforeValue → afterValue"
						colonIdx := strings.Index(line, ": ")
						if colonIdx != -1 {
							pathPart := line[:colonIdx+2] // Include the ": "
							valuePart := line[colonIdx+2:]

							// Split value part by arrow
							arrowParts := strings.SplitN(valuePart, " → ", 2)
							if len(arrowParts) == 2 {
								// Print path in cyan
								sb.WriteString(cyanColor)
								sb.WriteString(pathPart)
								sb.WriteString(reset)
								// Print before value in red
								sb.WriteString(redColor)
								sb.WriteString(arrowParts[0])
								sb.WriteString(reset)
								sb.WriteString(" → ")
								// Print after value in green
								sb.WriteString(greenColor)
								sb.WriteString(arrowParts[1])
								sb.WriteString(reset)
							} else {
								sb.WriteString(cyanColor)
								sb.WriteString(line)
								sb.WriteString(reset)
							}
						} else {
							sb.WriteString(cyanColor)
							sb.WriteString(line)
							sb.WriteString(reset)
						}
					} else {
						// Other lines (paths, headers) in cyan
						sb.WriteString(cyanColor)
						sb.WriteString(line)
						sb.WriteString(reset)
					}
				} else {
					sb.WriteString(line)
				}
				sb.WriteString("\n")
			}
		} else {
			// Show before -> after for simple non-sensitive fields
			redColor := "\033[31m"
			greenColor := "\033[32m"
			reset := "\033[0m"

			if useColor {
				sb.WriteString(redColor)
			}
			sb.WriteString(attr.Before)
			if useColor {
				sb.WriteString(reset)
			}

			sb.WriteString(" → ")

			if useColor {
				sb.WriteString(greenColor)
			}
			sb.WriteString(attr.After)
			if useColor {
				sb.WriteString(reset)
			}
			sb.WriteString("\n")
		}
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
