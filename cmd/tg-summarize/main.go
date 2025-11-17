package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/krmcbride/tg-summarize/internal/output"
	"github.com/krmcbride/tg-summarize/internal/parser"
)

var (
	version = "dev"
	commit  = "none"
)

func main() {
	// Define flags
	summaryMode := flag.Bool("summary", false, "Show only high-level summary statistics")
	verboseMode := flag.Bool("verbose", false, "Show detailed information including resource types and reasons")
	noColor := flag.Bool("no-color", false, "Disable colored output")
	showVersion := flag.Bool("version", false, "Show version information")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: tg-summarize [options]\n\n")
		fmt.Fprintf(os.Stderr, "Parse and summarize Terragrunt run-all plan output.\n\n")
		fmt.Fprintf(os.Stderr, "Example:\n")
		fmt.Fprintf(os.Stderr, "  terragrunt run-all plan -json | tg-summarize\n")
		fmt.Fprintf(os.Stderr, "  terragrunt run-all plan -json | tg-summarize --summary\n")
		fmt.Fprintf(os.Stderr, "  terragrunt run-all plan -json | tg-summarize --verbose\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	// Handle version flag
	if *showVersion {
		fmt.Printf("tg-summarize %s (commit: %s)\n", version, commit)
		os.Exit(0)
	}

	// Validate flags
	if *summaryMode && *verboseMode {
		fmt.Fprintln(os.Stderr, "Error: cannot use both --summary and --verbose flags")
		os.Exit(1)
	}

	// Create parser
	p := parser.NewParser(os.Stdin)

	// Parse input
	modules, err := p.Parse()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing input: %v\n", err)
		os.Exit(1)
	}

	// Create formatter based on options
	opts := output.Options{
		NoColor: *noColor,
		Verbose: *verboseMode,
		Summary: *summaryMode,
	}
	formatter := output.NewFormatter(opts)

	// Format and output
	if err := formatter.Format(modules, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting output: %v\n", err)
		os.Exit(1)
	}
}
