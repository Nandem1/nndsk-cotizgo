package quotation

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/xuri/excelize/v2"
)

// Exporter handles exporting quotations to different formats
type Exporter struct{}

// NewExporter creates a new exporter
func NewExporter() *Exporter {
	return &Exporter{}
}

// ExportToExcel exports the quotation to an Excel file
func (e *Exporter) ExportToExcel(q *Quotation, outputPath string) error {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Cotización"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}
	f.SetActiveSheet(index)
	f.DeleteSheet("Sheet1")

	// Define styles
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"4472C4"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})

	currencyStyle, _ := f.NewStyle(&excelize.Style{
		NumFmt:    164, // Chilean format
		Alignment: &excelize.Alignment{Horizontal: "right"},
	})

	centerStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})

	totalStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 12},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"E2EFDA"}, Pattern: 1},
		NumFmt:    164,
		Alignment: &excelize.Alignment{Horizontal: "right"},
	})

	// Set column widths
	f.SetColWidth(sheetName, "A", "A", 8)  // #
	f.SetColWidth(sheetName, "B", "B", 45) // Item Original
	f.SetColWidth(sheetName, "C", "C", 40) // Producto Asignado
	f.SetColWidth(sheetName, "D", "D", 12) // Código
	f.SetColWidth(sheetName, "E", "E", 10) // Cantidad
	f.SetColWidth(sheetName, "F", "F", 14) // Precio Unit.
	f.SetColWidth(sheetName, "G", "G", 14) // Total
	f.SetColWidth(sheetName, "H", "H", 10) // Match %

	// Headers
	headers := []string{"#", "Item Original", "Producto Asignado", "Código", "Cant.", "Precio Unit.", "Total", "Match %"}
	for i, h := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheetName, cell, h)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}

	// Data rows
	for i, line := range q.Lines {
		row := i + 2

		// #
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), i+1)
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), centerStyle)

		// Item Original
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), line.OriginalText)

		if line.Skipped {
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), "(Omitido)")
		} else if line.Product != nil {
			// Producto Asignado
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), line.Product.Name)
			// Código
			f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), line.Product.Code)
			f.SetCellStyle(sheetName, fmt.Sprintf("D%d", row), fmt.Sprintf("D%d", row), centerStyle)
			// Cantidad
			f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), line.Quantity)
			f.SetCellStyle(sheetName, fmt.Sprintf("E%d", row), fmt.Sprintf("E%d", row), centerStyle)
			// Precio Unit.
			f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), line.UnitPrice)
			f.SetCellStyle(sheetName, fmt.Sprintf("F%d", row), fmt.Sprintf("F%d", row), currencyStyle)
			// Total
			f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), line.Total)
			f.SetCellStyle(sheetName, fmt.Sprintf("G%d", row), fmt.Sprintf("G%d", row), currencyStyle)
			// Match %
			f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), fmt.Sprintf("%.0f%%", line.Confidence))
			f.SetCellStyle(sheetName, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), centerStyle)
		} else {
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), "(Sin match)")
		}
	}

	// Total row
	totalRow := len(q.Lines) + 3
	f.SetCellValue(sheetName, fmt.Sprintf("F%d", totalRow), "SUBTOTAL:")
	f.SetCellStyle(sheetName, fmt.Sprintf("F%d", totalRow), fmt.Sprintf("F%d", totalRow), totalStyle)
	f.SetCellValue(sheetName, fmt.Sprintf("G%d", totalRow), q.Subtotal)
	f.SetCellStyle(sheetName, fmt.Sprintf("G%d", totalRow), fmt.Sprintf("G%d", totalRow), totalStyle)

	// Save file
	if err := f.SaveAs(outputPath); err != nil {
		return fmt.Errorf("failed to save Excel file: %w", err)
	}

	return nil
}

// GenerateOutputPath generates a default output filename based on current date
func GenerateOutputPath(dir string) string {
	timestamp := time.Now().Format("2006_01_02_150405")
	filename := fmt.Sprintf("cotizacion_%s.xlsx", timestamp)
	return filepath.Join(dir, filename)
}
