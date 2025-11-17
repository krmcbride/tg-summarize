package parser

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
)

// Parser reads and parses NDJSON from Terragrunt run-all output
// Automatically detects and handles both plan and show formats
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
// Automatically detects the format (plan vs show) and routes to the appropriate parser
func (p *Parser) Parse() ([]*Module, error) {
	// Peek at beginning of first line to determine format
	// We only need a small sample to detect the format
	sample, err := p.reader.Peek(512) // Peek at first 512 bytes
	if err != nil && err != io.EOF && err != bufio.ErrBufferFull {
		return nil, fmt.Errorf("error peeking at input: %w", err)
	}

	// Detect format based on discriminating patterns
	// We don't need to parse the full JSON, just look for key indicators
	sampleStr := string(sample)

	if bytes.Contains(sample, []byte(`"@level"`)) {
		// Plan format has @level, @module, @timestamp fields
		return parsePlan(p.reader)
	} else if bytes.Contains(sample, []byte(`"format_version"`)) {
		// Show format has format_version, terraform_version, resource_changes fields
		return parseShow(p.reader)
	}

	return nil, fmt.Errorf("unknown format: could not detect plan or show format (sample: %.100s...)", sampleStr)
}
