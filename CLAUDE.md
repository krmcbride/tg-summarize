# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`tg-summarize` is a CLI tool that parses and displays Terraform show JSON output from Terragrunt's `run-all` command. It provides a colorized tree view showing infrastructure changes at the attribute level, with automatic sensitive field detection.

## Build and Development Commands

### Building

```bash
make build              # Build binary to dist/tg-summarize
make install            # Build and install to ~/.local/bin
```

### Testing and Quality

```bash
make test               # Run all tests
make fmt                # Format code (runs gofumpt + goimports-reviser)
make lint               # Run golangci-lint
```

### Development Tools Setup

```bash
make tools              # Install all dev tools (formatters, linters)
make tool-gofumpt       # Install gofumpt only
make tool-goimports-reviser  # Install goimports-reviser only
make tool-golangci-lint # Install golangci-lint only
```

All dev tools are installed to `./bin` directory (configured via `LOCALBIN`).

### CI Commands

```bash
make test-ci            # Run tests with coverage
make format-ci          # Check formatting (fails if not formatted)
make lint-ci            # Run linters in CI mode
make build-ci           # Build without vendor mode
```

## Code Architecture

### Core Components

**Parser Pipeline** (`internal/parser/`)

- `parser.go`: Main parser that processes Terraform show JSON format only
- `show_parser.go`: Parses Terraform show format (one complete plan per line)
  - Extracts module names from resource addresses
  - Filters out data sources (mode == "data") and no-op changes
  - Builds `Before`/`After` attribute maps for change tracking
- `show_types.go`: Terraform show JSON structure definitions
  - Note: `BeforeSensitive`/`AfterSensitive` fields are `interface{}` (can be bool or map)
- `types.go`: Core domain types (`Module`, `Resource`, `ResourceChange`, `Changes`)

**Tree Builder** (`internal/tree/`)

- `tree.go`: Builds hierarchical tree from flat resource addresses
  - `BuildTree()`: Main entry point, constructs tree from module resources
  - `splitAddress()`: Parses resource addresses handling brackets (e.g., `resource[0]`)
  - `addToTree()`: Recursively builds tree structure
  - `extractChangedAttributes()`: Deep comparison of before/after values
    - Handles both JSON strings (policies) and native Go types (maps/slices)
    - Detects complex structures and triggers structured diff
  - `compareJSON()`: Recursive JSON diff for nested objects and arrays
    - `compareJSONObjects()`: Field-by-field comparison with sorted keys
    - `compareJSONArrays()`: Positional matching for same-length arrays, set-based for different lengths
    - Array changes labeled with "(array):" header and indented +/- items
  - Tree coloring: Green (+), Yellow (~), Red (-), Cyan (paths), Red→Green (before→after values)

**Output Formatters** (`internal/output/`)

- `formatter.go`: Main formatter orchestrator (tree vs summary mode)
- `tree.go`: Tree view with attribute-level changes
- `summary.go`: High-level statistics only
- `color.go`: Terminal color definitions

**CLI Entry Point**

- `cmd/tg-summarize/main.go`: Handles flags (`--summary`, `--no-color`, `--version`) and pipes stdin to parser

### Key Data Flow

1. **Input**: NDJSON from stdin (Terragrunt run-all show -json tfplan output)
   - Each line is a complete Terraform show JSON object for one module
2. **Parse**: `Parser.Parse()` reads all lines via `parseShow()`
   - Extracts resource changes with before/after attribute maps
   - Filters out data sources and no-op changes
3. **Build Tree**: Each `Module` → `tree.BuildTree()` → hierarchical `TreeNode` structure
4. **Extract Changes**: For update/replace actions, `extractChangedAttributes()` performs deep comparison
   - Detects JSON strings and native Go structures
   - Triggers structured diff for complex values
5. **Format**: `TreeFormatter.Format()` or `SummaryFormatter.Format()` renders output
   - Applies color scheme (red/green for diffs, cyan for paths)
6. **Output**: Colorized tree or summary to stdout

### Special Handling

**Sensitive Field Detection**

- Keywords: password, secret, token, key, credential, private, certificate, auth
- Sensitive values display as `(sensitive value changed)` instead of actual values

**JSON Diff Strategy** (in `tree.go`)

The tool handles two types of input values:
1. **JSON strings**: Policies and configs stored as JSON strings in Terraform state
2. **Native Go types**: Maps and slices directly from Terraform state

Diff behavior:
- **Simple values**: Show `before → after` with red (before) and green (after) colors
- **Complex JSON objects**: Structured diff showing changed paths (e.g., `Statement[2].Sid`)
- **Arrays - same length**: Positional comparison, shows what changed in each element
- **Arrays - different length**: Set-based diff showing added/removed items
  - Grouped under path with "(array):" label
  - All removals (`-`) shown first, then additions (`+`)
- **Large changes (>20 diff lines)**: Fall back to truncated simple view to avoid output explosion

Color scheme in diffs:
- **Cyan**: Paths and structural info (where changes occur)
- **Red**: Old/removed values
- **Green**: New/added values

**Module Name Extraction**

- Primary: Most common module from `module.X` patterns in resource addresses
- Fallback: Resource type name for root-level resources
- Last resort: `(root)` if no pattern found
