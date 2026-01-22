package quotation

import (
	"time"

	"github.com/vicente/cotizador/internal/catalog"
)

// Line represents a single line in the quotation
type Line struct {
	LineNumber   int              // Original line number in source
	OriginalText string           // Original text from client
	Quantity     int              // Quantity requested
	Product      *catalog.Product // Matched product (nil if unmatched)
	UnitPrice    float64          // Price per unit
	Total        float64          // Quantity * UnitPrice
	Confidence   float64          // Match confidence (0-100)
	NeedsReview  bool             // True if match requires human review
	Skipped      bool             // True if user skipped this item
}

// Quotation represents a complete quotation
type Quotation struct {
	Lines        []Line
	Subtotal     float64
	MatchedCount int
	ReviewCount  int
	SkippedCount int
	CreatedAt    time.Time
}

// New creates a new empty quotation
func New() *Quotation {
	return &Quotation{
		Lines:     make([]Line, 0),
		CreatedAt: time.Now(),
	}
}

// AddLine adds a line to the quotation
func (q *Quotation) AddLine(line Line) {
	// Calculate total if product is assigned
	if line.Product != nil && !line.Skipped {
		line.UnitPrice = line.Product.Price
		line.Total = float64(line.Quantity) * line.UnitPrice
		q.Subtotal += line.Total
		q.MatchedCount++
	}

	if line.NeedsReview && !line.Skipped {
		q.ReviewCount++
	}

	if line.Skipped {
		q.SkippedCount++
	}

	q.Lines = append(q.Lines, line)
}

// UpdateLine updates a line and recalculates totals
func (q *Quotation) UpdateLine(index int, product *catalog.Product, confidence float64) {
	if index < 0 || index >= len(q.Lines) {
		return
	}

	line := &q.Lines[index]

	// Remove old total from subtotal
	if line.Product != nil {
		q.Subtotal -= line.Total
	}

	// Update product
	line.Product = product
	line.Confidence = confidence
	line.NeedsReview = false

	if product != nil {
		line.UnitPrice = product.Price
		line.Total = float64(line.Quantity) * line.UnitPrice
		q.Subtotal += line.Total
	}
}

// MarkSkipped marks a line as skipped
func (q *Quotation) MarkSkipped(index int) {
	if index < 0 || index >= len(q.Lines) {
		return
	}

	line := &q.Lines[index]

	// Remove from subtotal if was matched
	if line.Product != nil {
		q.Subtotal -= line.Total
		q.MatchedCount--
	}

	if line.NeedsReview {
		q.ReviewCount--
	}

	line.Skipped = true
	line.Product = nil
	line.Total = 0
	q.SkippedCount++
}

// Stats returns quotation statistics
func (q *Quotation) Stats() Stats {
	return Stats{
		TotalItems:   len(q.Lines),
		MatchedItems: q.MatchedCount,
		ReviewItems:  q.ReviewCount,
		SkippedItems: q.SkippedCount,
		Subtotal:     q.Subtotal,
		MatchRate:    float64(q.MatchedCount) / float64(len(q.Lines)) * 100,
	}
}

// Stats holds quotation statistics
type Stats struct {
	TotalItems   int
	MatchedItems int
	ReviewItems  int
	SkippedItems int
	Subtotal     float64
	MatchRate    float64
}
