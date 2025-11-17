# tg-summarize

A simple CLI tool to parse and summarize multiline JSON output from Terragrunt's `run-all plan` command.

## Motivation

This project was inspired by [tf-summarize](https://github.com/dineshba/tf-summarize), which doesn't have proper multi-module Terragrunt support. `tg-summarize` provides a clean, colorized terminal output showing which modules would change infrastructure when running `terragrunt run-all plan`.

## Installation

### Install to ~/.local/bin

```bash
git clone https://github.com/krmcbride/tg-summarize.git
cd tg-summarize
make install
```

This will build the binary and install it to `~/.local/bin/tg-summarize`. Make sure `~/.local/bin` is in your `PATH`.

### Build from source

```bash
git clone https://github.com/krmcbride/tg-summarize.git
cd tg-summarize
make build
```

The binary will be created at `dist/tg-summarize`.

## Usage

`tg-summarize` supports both Terraform **plan** and **show** JSON formats and automatically detects which format you're using.

### Recommended: Show Format (Richer Data)

The show format provides more detailed information including before/after values for changed resources:

```bash
# Generate plan file
terragrunt run-all plan -out=tfplan

# Generate and summarize show output
terragrunt run-all show -json tfplan | tg-summarize
```

Or save the show output to a file:

```bash
terragrunt run-all show -json tfplan > plan-show.json
tg-summarize < plan-show.json
```

### Alternative: Plan Format (Streaming)

The plan format works directly with streaming plan output:

```bash
terragrunt run-all plan -json | tg-summarize
```

Or save the plan output to a file:

```bash
terragrunt run-all plan -json > plan.json
tg-summarize < plan.json
```

**Note:** Both formats work identically from a usage perspective. The tool automatically detects and parses the correct format.

### Output Modes

**Default mode**: Shows per-module changes with resource lists

```bash
terragrunt run-all plan -json | tg-summarize
```

Example output:
```
Module: eks_cluster
  Changes: +1 ~1 -1
  Resources:
    ~ module.eks_cluster.aws_eks_cluster.eks
    ± module.eks_cluster.null_resource.wait_for_api

Module: managed_node_groups
  Changes: +2 ~1 -2
  Resources:
    + aws_launch_template.template["system-ng-alice"]
    - aws_launch_template.template["system-ng-bob"]
    + module.managed_node_groups.aws_eks_node_group.eks_worker["system-ng-alice"]
    - module.managed_node_groups.aws_eks_node_group.eks_worker["system-ng-bob"]
    ~ module.ebs_csi_driver.aws_iam_role.ebs_csi_driver[0]

────────────────────────────────────────────────────────────
Total: 2 modules with changes +3 ~2 -3
```

**Summary mode**: High-level statistics only

```bash
terragrunt run-all plan -json | tg-summarize --summary
```

Example output:
```
Terragrunt Plan Summary
════════════════════════════════════════════════════════════
Total modules analyzed: 22
Modules with changes:   4
Modules without changes: 18

Total changes:
  Resources to add:    4
  Resources to change: 3
  Resources to remove: 3

Overall: +4 ~3 -3
```

**Verbose mode**: Detailed information including resource types and reasons

```bash
terragrunt run-all plan -json | tg-summarize --verbose
```

Example output:
```
Terragrunt Plan Details
════════════════════════════════════════════════════════════

Module: eks_cluster
  Change summary: +1 ~1 -1
  Total resources affected: 2

  Resources to update:
    • module.eks_cluster.aws_eks_cluster.eks
      Type: aws_eks_cluster

  Resources to replace:
    • module.eks_cluster.null_resource.wait_for_api
      Type: null_resource
      Reason: cannot_update
...
```

### Options

- `--summary`: Show only high-level summary statistics
- `--verbose`: Show detailed information including resource types and reasons
- `--no-color`: Disable colored output
- `--version`: Show version information

## Color Scheme

- **Green (+)**: Resources to be added
- **Yellow (~)**: Resources to be changed/updated
- **Red (-)**: Resources to be deleted
- **Blue**: Module names
- **Gray**: Informational text

## Features

- ✅ **Dual format support**: Automatically detects and parses both plan and show JSON formats
- ✅ **Plan format**: Parses streaming NDJSON from `terragrunt run-all plan -json`
- ✅ **Show format**: Parses Terraform show JSON with before/after values for richer summaries
- ✅ Groups changes by Terragrunt module
- ✅ Filters out modules with no changes
- ✅ Colorized terminal output for easy scanning
- ✅ Multiple output modes (default, summary, verbose)
- ✅ Reads from stdin for easy piping
- ✅ Filters out data source "read" operations (not actual infrastructure changes)

## Requirements

- Go 1.25+ (for building from source)
- Terragrunt with OpenTofu or Terraform

## Development

### Setup

Install development tools (formatters, linters):

```bash
make tools
```

### Common Tasks

```bash
# Format code
make fmt

# Run linter
make lint

# Run tests
make test

# Build binary
make build

# Install to ~/.local/bin
make install
```

### Individual Development Tools

```bash
# Install specific tools
make tool-gofumpt           # Code formatter
make tool-goimports-reviser # Import formatter
make tool-golangci-lint     # Linter
```

## License

MIT
