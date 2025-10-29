package ouija

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// OUIEntry represents an entry in the OUI database
type OUIEntry struct {
	OUI    string // OUI in hexadecimal format (6 digits)
	Vendor string // Vendor name
}

// Parser is responsible for parsing the manuf file
type Parser struct {
	reader io.Reader
	quiet  bool
}

// NewParser creates a new parser
func NewParser(reader io.Reader) *Parser {
	return &Parser{reader: reader, quiet: false}
}

// NewQuietParser creates a new parser with quiet mode
func NewQuietParser(reader io.Reader) *Parser {
	return &Parser{reader: reader, quiet: true}
}

// NewParserFromFile creates a parser from a file
func NewParserFromFile(filePath string) (*Parser, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", filePath, err)
	}

	return &Parser{reader: file, quiet: false}, nil
}

// NewQuietParserFromFile creates a parser from a file with quiet mode
func NewQuietParserFromFile(filePath string) (*Parser, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", filePath, err)
	}

	return &Parser{reader: file, quiet: true}, nil
}

// Parse processes the manuf file and returns an OUI -> Vendor mapping
func (p *Parser) Parse() (map[string]string, error) {
	ouiMap := make(map[string]string)
	scanner := bufio.NewScanner(p.reader)

	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		entry, err := p.parseLine(line)
		if err != nil {
			// Log error but continue processing (only if not in quiet mode)
			if !p.quiet {
				fmt.Printf("Warning: error parsing line %d: %v\n", lineNumber, err)
			}
			continue
		}

		if entry != nil {
			ouiMap[entry.OUI] = entry.Vendor
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return ouiMap, nil
}

// parseLine processes a line from the manuf file
// Expected format: OUI<TAB>Vendor<TAB>Comment (optional)
// Example: 00:00:00	00:00:00	Officially Xerox, but 0:0:0:0:0:0 is more common
func (p *Parser) parseLine(line string) (*OUIEntry, error) {
	// Split by tabs
	parts := strings.Split(line, "\t")
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid line format: expected at least 2 tab-separated fields")
	}

	ouiStr := strings.TrimSpace(parts[0])
	vendor := strings.TrimSpace(parts[1])

	if ouiStr == "" || vendor == "" {
		return nil, fmt.Errorf("empty OUI or vendor")
	}

	// Normalize the OUI (remove separators and convert to uppercase)
	normalizedOUI, err := p.normalizeOUI(ouiStr)
	if err != nil {
		return nil, fmt.Errorf("invalid OUI format: %w", err)
	}

	return &OUIEntry{
		OUI:    normalizedOUI,
		Vendor: vendor,
	}, nil
}

// normalizeOUI normalizes the OUI from the manuf file
func (p *Parser) normalizeOUI(oui string) (string, error) {
	// Remove separators
	normalized := strings.ReplaceAll(oui, ":", "")
	normalized = strings.ReplaceAll(normalized, "-", "")
	normalized = strings.ReplaceAll(normalized, ".", "")
	normalized = strings.ReplaceAll(normalized, " ", "")

	// Convert to uppercase
	normalized = strings.ToUpper(normalized)

	// Validate length - can be 6 (complete OUI) or less (prefix)
	if len(normalized) < 2 || len(normalized) > 12 {
		return "", fmt.Errorf("invalid OUI length: %d", len(normalized))
	}

	// Validate hexadecimal characters
	for _, r := range normalized {
		if !((r >= '0' && r <= '9') || (r >= 'A' && r <= 'F')) {
			return "", fmt.Errorf("invalid hexadecimal character: %c", r)
		}
	}

	return normalized, nil
}

// ParseFile is a convenience function to process a file directly
func ParseFile(filePath string) (map[string]string, error) {
	parser, err := NewQuietParserFromFile(filePath)
	if err != nil {
		return nil, err
	}

	return parser.Parse()
}

// ParseFileVerbose is a convenience function to process a file with verbose output
func ParseFileVerbose(filePath string) (map[string]string, error) {
	parser, err := NewParserFromFile(filePath)
	if err != nil {
		return nil, err
	}

	return parser.Parse()
}
