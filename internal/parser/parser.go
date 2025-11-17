package parser

import (
	"bufio"
	"io"
)

// Parser reads and parses NDJSON from Terragrunt run-all show output
type Parser struct {
	reader *bufio.Reader
}

// NewParser creates a new parser for the given reader
func NewParser(r io.Reader) *Parser {
	return &Parser{
		reader: bufio.NewReader(r),
	}
}

// Parse reads all show JSON lines and returns a list of modules
func (p *Parser) Parse() ([]*Module, error) {
	return parseShow(p.reader)
}
