package parser

import (
	"bufio"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/vicente/cotizador/internal/catalog"
)

// ListItem represents a parsed line from the client's list
type ListItem struct {
	Original    string // Original text as provided
	Quantity    int    // Extracted quantity
	Description string // Normalized description for matching
	LineNumber  int    // Line number in source file
}

// Parser handles parsing of client lists
type Parser struct {
	// Regex to extract quantity at the start of a line
	qtyRegex *regexp.Regexp
	// Word-to-number mapping for future extensibility
	wordNumbers map[string]int
}

// New creates a new parser
func New() *Parser {
	return &Parser{
		qtyRegex: regexp.MustCompile(`^\s*(\d+)\s*`),
		wordNumbers: map[string]int{
			"un": 1, "una": 1, "uno": 1,
			"dos": 2, "tres": 3, "cuatro": 4, "cinco": 5,
			"seis": 6, "siete": 7, "ocho": 8, "nueve": 9, "diez": 10,
		},
	}
}

// ParseFile reads and parses a list file
func (p *Parser) ParseFile(path string) ([]ListItem, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var items []ListItem
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines
		if line == "" {
			continue
		}

		item := p.ParseLine(line)
		item.LineNumber = lineNum
		items = append(items, item)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

// ParseLine parses a single line from the list
func (p *Parser) ParseLine(line string) ListItem {
	item := ListItem{
		Original: line,
		Quantity: 1, // Default quantity
	}

	// Try to extract numeric quantity
	matches := p.qtyRegex.FindStringSubmatch(line)
	if len(matches) > 1 {
		if qty, err := strconv.Atoi(matches[1]); err == nil && qty > 0 {
			item.Quantity = qty
			// Remove the quantity from the description
			line = p.qtyRegex.ReplaceAllString(line, "")
		}
	}

	// Clean up common prefixes
	line = p.cleanDescription(line)

	// Normalize for matching
	item.Description = catalog.Normalize(line)

	return item
}

// cleanDescription removes common filler words and prefixes
func (p *Parser) cleanDescription(s string) string {
	// Remove common prefixes like "unidades de", "unidad de"
	prefixes := []string{
		"unidades de ", "unidad de ",
		"paquete de ", "paquetes de ",
		"caja de ", "cajas de ",
		"set de ", "sets de ",
		"bolsa de ", "bolsas de ",
	}

	lower := strings.ToLower(s)
	for _, prefix := range prefixes {
		if strings.HasPrefix(lower, prefix) {
			s = s[len(prefix):]
			break
		}
	}

	return strings.TrimSpace(s)
}

// ParseText parses text content directly (for interactive mode)
func (p *Parser) ParseText(text string) []ListItem {
	var items []ListItem
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		item := p.ParseLine(line)
		item.LineNumber = i + 1
		items = append(items, item)
	}

	return items
}
