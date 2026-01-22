package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/vicente/cotizador/internal/catalog"
	"github.com/vicente/cotizador/internal/matcher"
	"github.com/vicente/cotizador/internal/parser"
	"github.com/vicente/cotizador/internal/quotation"
	"github.com/vicente/cotizador/internal/ui"
)

func runQuoteVariant(cmd *cobra.Command, args []string) error {
	term := ui.New()
	term.Header()

	// Load catalog
	term.StartSpinner("Cargando catálogo...")
	cat, err := catalog.LoadFromExcel(catalogPath)
	if err != nil {
		term.StopSpinner()
		term.Error("Error cargando catálogo: %v", err)
		return err
	}
	term.StopSpinner()
	term.Success("Catálogo cargado: %d productos", cat.Count())

	// Parse input file
	term.StartSpinner("Procesando lista...")
	p := parser.New()
	items, err := p.ParseFile(inputFile)
	if err != nil {
		term.StopSpinner()
		term.Error("Error procesando lista: %v", err)
		return err
	}
	term.StopSpinner()
	term.Success("%d items encontrados", len(items))

	// Create matcher
	matcherCfg := matcher.DefaultConfig()
	matcherCfg.AutoThreshold = threshold
	matcherCfg.HistoryPath = "history.json"
	m := matcher.New(cat, matcherCfg)

	// First pass: find variant matches
	type processedItem struct {
		item    parser.ListItem
		matches []matcher.Match
		isAuto  bool
	}

	term.StartSpinner("Analizando matches (modo variante)...")
	processed := make([]processedItem, len(items))
	needsReviewCount := 0

	for i, item := range items {
		// Use FindBestVariant instead of FindBest
		matches := m.FindBestVariant(item.Description, 5)
		isAuto := len(matches) > 0 && m.IsAutoMatch(matches[0].Score)

		processed[i] = processedItem{
			item:    item,
			matches: matches,
			isAuto:  isAuto,
		}

		if !isAuto && len(matches) > 0 && interactive {
			needsReviewCount++
		}
	}
	term.StopSpinner()
	term.Info("🔄 Modo Variante: Excluyendo productos ya usados")
	term.Success("Análisis completo: %d auto-match, %d requieren revisión",
		len(items)-needsReviewCount, needsReviewCount)

	// Create quotation
	quote := quotation.New()

	// Second pass: process items
	term.Title("Procesando items...")
	fmt.Println()

	reviewIndex := 0

	for i, proc := range processed {
		line := quotation.Line{
			LineNumber:   proc.item.LineNumber,
			OriginalText: proc.item.Original,
			Quantity:     proc.item.Quantity,
		}

		if proc.isAuto {
			line.Product = proc.matches[0].Product
			line.Confidence = proc.matches[0].Score
			line.NeedsReview = false

			term.Success("[%d/%d] %s -> %s (%.0f%%) 🔄",
				i+1, len(items), truncate(proc.item.Original, 28),
				truncate(proc.matches[0].Product.Name, 28), proc.matches[0].Score)
		} else if len(proc.matches) > 0 && interactive {
			reviewIndex++
			idx, err := term.PromptForMatch(
				i+1,
				proc.item.Original,
				proc.matches,
				reviewIndex,
				needsReviewCount,
			)

			if err != nil {
				line.Skipped = true
			} else if idx == -1 {
				line.Skipped = true
			} else {
				line.Product = proc.matches[idx].Product
				line.Confidence = proc.matches[idx].Score
			}
		} else if len(proc.matches) > 0 {
			line.Product = proc.matches[0].Product
			line.Confidence = proc.matches[0].Score
			line.NeedsReview = true
		} else {
			term.Warning("[%d/%d] Sin match: %s", i+1, len(items), truncate(proc.item.Original, 40))
		}

		quote.AddLine(line)
	}

	// Clear screen after interactive review
	if needsReviewCount > 0 && interactive {
		term.ClearScreen()
		term.Header()
	}

	// Generate output
	if outputFile == "" {
		outputFile = quotation.GenerateOutputPath(".")
	}

	outputDir := filepath.Dir(outputFile)
	if outputDir != "." {
		os.MkdirAll(outputDir, 0755)
	}

	term.StartSpinner("Generando cotización Excel...")
	exporter := quotation.NewExporter()
	if err := exporter.ExportToExcel(quote, outputFile); err != nil {
		term.StopSpinner()
		term.Error("Error generando Excel: %v", err)
		return err
	}
	term.StopSpinner()

	// Print summary
	stats := quote.Stats()
	term.PrintStats(stats)
	term.PrintMatchTable(quote.Lines)

	fmt.Println()
	term.Success("Cotización guardada: %s", outputFile)

	return nil
}
