package parser

// Event represents a generic JSON event from Terragrunt output
type Event struct {
	Level     string `json:"@level"`
	Message   string `json:"@message"`
	Module    string `json:"@module"`
	Timestamp string `json:"@timestamp"`
	Type      string `json:"type"`
}

// PlannedChangeEvent represents a planned_change event
type PlannedChangeEvent struct {
	Event
	Change struct {
		Resource Resource `json:"resource"`
		Action   string   `json:"action"` // create, update, delete, replace, read
		Reason   string   `json:"reason,omitempty"`
	} `json:"change"`
}

// ChangeSummaryEvent represents a change_summary event (module boundary marker)
type ChangeSummaryEvent struct {
	Event
	Changes struct {
		Add       int    `json:"add"`
		Change    int    `json:"change"`
		Import    int    `json:"import"`
		Remove    int    `json:"remove"`
		Operation string `json:"operation"`
	} `json:"changes"`
}

// Resource represents a Terraform/OpenTofu resource
type Resource struct {
	Addr            string `json:"addr"`
	Module          string `json:"module"`
	Resource        string `json:"resource"`
	ImpliedProvider string `json:"implied_provider"`
	ResourceType    string `json:"resource_type"`
	ResourceName    string `json:"resource_name"`
	ResourceKey     any    `json:"resource_key"` // can be string or null
}

// Module represents a Terragrunt module with its changes
type Module struct {
	Name      string
	Changes   Changes
	Resources []ResourceChange
}

// Changes represents the change counts for a module
type Changes struct {
	Add    int
	Change int
	Remove int
}

// ResourceChange represents a single resource change
type ResourceChange struct {
	Resource Resource
	Action   string // create, update, delete, replace
	Reason   string
	// Before and After values (populated from show format, nil for plan format)
	Before map[string]interface{} `json:"before,omitempty"`
	After  map[string]interface{} `json:"after,omitempty"`
}

// HasChanges returns true if the module has any changes
func (m *Module) HasChanges() bool {
	return m.Changes.Add > 0 || m.Changes.Change > 0 || m.Changes.Remove > 0
}

// TotalChanges returns the total number of changes
func (c *Changes) TotalChanges() int {
	return c.Add + c.Change + c.Remove
}
