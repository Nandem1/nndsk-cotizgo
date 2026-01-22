package catalog

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Catalog holds all products loaded from Excel
type Catalog struct {
	Products []*Product
	byCode   map[string]*Product
}

// New creates an empty catalog
func New() *Catalog {
	return &Catalog{
		Products: make([]*Product, 0),
		byCode:   make(map[string]*Product),
	}
}

// LoadFromExcel loads products from an Excel file
// Expects: Column A = Name, Column B = Code, Column C = Price
func LoadFromExcel(path string) (*Catalog, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open Excel file: %w", err)
	}
	defer f.Close()

	catalog := New()

	// Get the first sheet
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("no sheets found in Excel file")
	}
	sheetName := sheets[0]

	// Get all rows
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to read rows: %w", err)
	}

	// Skip header row (if exists) and process data
	startRow := 0
	if len(rows) > 0 {
		// Check if first row looks like a header
		firstRow := rows[0]
		if len(firstRow) > 0 {
			firstCell := strings.ToLower(firstRow[0])
			if strings.Contains(firstCell, "nombre") || strings.Contains(firstCell, "producto") {
				startRow = 1
			}
		}
	}

	for i := startRow; i < len(rows); i++ {
		row := rows[i]
		if len(row) < 3 {
			continue // Skip incomplete rows
		}

		name := strings.TrimSpace(row[0])
		code := strings.TrimSpace(row[1])
		priceStr := strings.TrimSpace(row[2])

		if name == "" {
			continue // Skip empty names
		}

		// Parse price (handle Chilean format with dots as thousand separators)
		priceStr = strings.ReplaceAll(priceStr, ".", "")
		priceStr = strings.ReplaceAll(priceStr, ",", ".")
		priceStr = strings.ReplaceAll(priceStr, "$", "")
		priceStr = strings.TrimSpace(priceStr)

		price, err := strconv.ParseFloat(priceStr, 64)
		if err != nil {
			price = 0 // Default to 0 if price can't be parsed
		}

		product := NewProduct(name, code, price)
		catalog.Products = append(catalog.Products, product)
		catalog.byCode[code] = product
	}

	return catalog, nil
}

// GetByCode returns a product by its code
func (c *Catalog) GetByCode(code string) *Product {
	return c.byCode[code]
}

// Count returns the number of products in the catalog
func (c *Catalog) Count() int {
	return len(c.Products)
}
