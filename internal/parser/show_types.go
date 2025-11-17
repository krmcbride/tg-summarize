package parser

// TerraformShow represents the top-level structure of Terraform show JSON output
// This follows the Terraform JSON plan format v1.2
type TerraformShow struct {
	FormatVersion    string               `json:"format_version"`
	TerraformVersion string               `json:"terraform_version"`
	ResourceChanges  []ShowResourceChange `json:"resource_changes"`
	Errored          bool                 `json:"errored"`
}

// ShowResourceChange represents a resource change in show format
type ShowResourceChange struct {
	Address       string     `json:"address"`
	ModuleAddress string     `json:"module_address,omitempty"`
	Mode          string     `json:"mode"`
	Type          string     `json:"type"`
	Name          string     `json:"name"`
	Index         any        `json:"index,omitempty"`
	ProviderName  string     `json:"provider_name"`
	Change        ShowChange `json:"change"`
}

// ShowChange contains the before/after values and action for a resource
type ShowChange struct {
	Actions         []string               `json:"actions"`
	Before          map[string]interface{} `json:"before"`
	After           map[string]interface{} `json:"after"`
	AfterUnknown    map[string]interface{} `json:"after_unknown,omitempty"`
	BeforeSensitive interface{}            `json:"before_sensitive,omitempty"`
	AfterSensitive  interface{}            `json:"after_sensitive,omitempty"`
}
