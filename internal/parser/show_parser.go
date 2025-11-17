package parser

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// parseShow parses Terraform show JSON format output
// Format: one complete Terraform plan per line (one line = one module)
func parseShow(reader *bufio.Reader) ([]*Module, error) {
	var modules []*Module
	lineNum := 0

	for {
		line, err := reader.ReadBytes('\n')
		lineNum++
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading input: %w", err)
		}

		// Parse the Terraform show JSON structure
		var show TerraformShow
		if err := json.Unmarshal(line, &show); err != nil {
			// Skip invalid JSON lines
			continue
		}

		// Skip if errored or no resource changes
		if show.Errored {
			continue
		}
		if len(show.ResourceChanges) == 0 {
			continue
		}

		// Extract module name and build resource changes
		var moduleName string
		var resources []ResourceChange
		var add, change, remove int

		for _, rc := range show.ResourceChanges {
			// Skip data sources (mode == "data")
			if rc.Mode == "data" {
				continue
			}

			// Skip no-op changes
			if len(rc.Change.Actions) == 1 && rc.Change.Actions[0] == "no-op" {
				continue
			}

			// Extract module name from first resource if not set
			if moduleName == "" {
				moduleName = extractModuleName(rc.Address)
			}

			// Determine primary action and count it
			action := determineAction(rc.Change.Actions)
			switch action {
			case "create":
				add++
			case "update":
				change++
			case "delete":
				remove++
			case "replace":
				// Replace counts as both delete and create
				add++
				remove++
			}

			// Build Resource struct
			resource := Resource{
				Addr:         rc.Address,
				Module:       extractModulePrefix(rc.Address),
				Resource:     extractResourcePart(rc.Address),
				ResourceType: rc.Type,
				ResourceName: rc.Name,
				ResourceKey:  rc.Index,
			}

			// Add resource change with before/after values
			resources = append(resources, ResourceChange{
				Resource: resource,
				Action:   action,
				Before:   rc.Change.Before,
				After:    rc.Change.After,
			})
		}

		// Only create module if there are actual changes
		if add > 0 || change > 0 || remove > 0 {
			if moduleName == "" {
				moduleName = "root"
			}

			module := &Module{
				Name: moduleName,
				Changes: Changes{
					Add:    add,
					Change: change,
					Remove: remove,
				},
				Resources: resources,
			}

			modules = append(modules, module)
		}
	}

	return modules, nil
}

// extractModuleName extracts the module name from a resource address
// Example: "module.eks_cluster.aws_eks_cluster.eks" -> "eks_cluster"
// Example: "aws_instance.web" -> "root"
func extractModuleName(address string) string {
	if !strings.HasPrefix(address, "module.") {
		return "root"
	}

	// Strip "module." prefix
	rest := strings.TrimPrefix(address, "module.")

	// Take everything up to the next dot
	parts := strings.SplitN(rest, ".", 2)
	if len(parts) > 0 {
		return parts[0]
	}

	return "root"
}

// extractModulePrefix extracts the module prefix for the Resource.Module field
// Example: "module.eks_cluster.aws_eks_cluster.eks" -> "module.eks_cluster"
// Example: "aws_instance.web" -> ""
func extractModulePrefix(address string) string {
	if !strings.HasPrefix(address, "module.") {
		return ""
	}

	// Find the second dot (after "module.name")
	parts := strings.SplitN(address, ".", 3)
	if len(parts) >= 2 {
		return strings.Join(parts[:2], ".")
	}

	return ""
}

// extractResourcePart extracts the resource part (after module prefix)
// Example: "module.eks_cluster.aws_eks_cluster.eks" -> "aws_eks_cluster.eks"
// Example: "aws_instance.web" -> "aws_instance.web"
func extractResourcePart(address string) string {
	if !strings.HasPrefix(address, "module.") {
		return address
	}

	// Skip past "module.name."
	parts := strings.SplitN(address, ".", 3)
	if len(parts) >= 3 {
		return parts[2]
	}

	return address
}

// determineAction converts Terraform actions array to a single action string
// Terraform uses arrays like ["create"], ["update"], ["delete", "create"] for replace
func determineAction(actions []string) string {
	if len(actions) == 0 {
		return "no-op"
	}

	// Single action
	if len(actions) == 1 {
		return actions[0]
	}

	// Multiple actions typically means replace (delete + create)
	if len(actions) == 2 {
		// Check for delete+create pattern
		hasDelete := false
		hasCreate := false
		for _, a := range actions {
			if a == "delete" {
				hasDelete = true
			}
			if a == "create" {
				hasCreate = true
			}
		}
		if hasDelete && hasCreate {
			return "replace"
		}
	}

	// Fallback to first action
	return actions[0]
}
