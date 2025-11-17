package parser

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
)

// Parser reads and parses NDJSON events from Terragrunt run-all plan output
type Parser struct {
	reader *bufio.Reader
}

// NewParser creates a new parser for the given reader
func NewParser(r io.Reader) *Parser {
	return &Parser{
		reader: bufio.NewReader(r),
	}
}

// Parse reads all events and returns a list of modules
func (p *Parser) Parse() ([]*Module, error) {
	var modules []*Module
	var currentResources []ResourceChange
	var moduleName string

	for {
		line, err := p.reader.ReadBytes('\n')
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading input: %w", err)
		}

		// Try to parse as a generic event first to get the type
		var event Event
		if err := json.Unmarshal(line, &event); err != nil {
			// Skip invalid JSON lines
			continue
		}

		switch event.Type {
		case "planned_change":
			// Parse as PlannedChangeEvent
			var pce PlannedChangeEvent
			if err := json.Unmarshal(line, &pce); err != nil {
				continue
			}

			// Skip "read" actions (data sources) as they don't represent infrastructure changes
			if pce.Change.Action == "read" {
				continue
			}

			// Extract module name from the first resource we see
			if moduleName == "" && pce.Change.Resource.Module != "" {
				moduleName = pce.Change.Resource.Module
			}

			// Add to current resources
			currentResources = append(currentResources, ResourceChange{
				Resource: pce.Change.Resource,
				Action:   pce.Change.Action,
				Reason:   pce.Change.Reason,
			})

		case "change_summary":
			// Parse as ChangeSummaryEvent - this marks the end of a module
			var cse ChangeSummaryEvent
			if err := json.Unmarshal(line, &cse); err != nil {
				continue
			}

			// Determine module name - if we didn't find one from resources, it's root
			if moduleName == "" {
				moduleName = inferModuleName(currentResources)
			}

			// Create module
			module := &Module{
				Name: moduleName,
				Changes: Changes{
					Add:    cse.Changes.Add,
					Change: cse.Changes.Change,
					Remove: cse.Changes.Remove,
				},
				Resources: currentResources,
			}

			modules = append(modules, module)

			// Reset for next module
			currentResources = nil
			moduleName = ""
		}
	}

	return modules, nil
}

// inferModuleName attempts to infer a module name from resources
// If all resources are in the root module (empty string), returns "root"
// Otherwise tries to find a common module name
func inferModuleName(resources []ResourceChange) string {
	if len(resources) == 0 {
		return "root"
	}

	// Check if all resources belong to the same module
	firstModule := resources[0].Resource.Module
	allSame := true
	for _, r := range resources[1:] {
		if r.Resource.Module != firstModule {
			allSame = false
			break
		}
	}

	if allSame {
		if firstModule == "" {
			return "root"
		}
		return firstModule
	}

	// If resources span multiple modules, use "mixed" (shouldn't happen in practice)
	return "mixed"
}
