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

var (
	// Global flags
	catalogPath string
	threshold   float64

	// Root command
	rootCmd = &cobra.Command{
		Use:   "cotizador",
		Short: "Cotizador de listas escolares",
		Long: `Cotizador es una herramienta CLI para generar cotizaciones
automáticas a partir de listas de útiles escolares usando
fuzzy matching contra un catálogo de productos.`,
		RunE: runInteractiveMode,
	}

	// Quote command
	quoteCmd = &cobra.Command{
		Use:   "quote",
		Short: "Genera una cotización a partir de una lista",
		Long:  `Lee una lista de texto y genera una cotización en Excel.`,
		RunE:  runQuote,
	}

	// Catalog commands
	catalogCmd = &cobra.Command{
		Use:   "catalog",
		Short: "Gestiona el catálogo de productos",
	}

	catalogSearchCmd = &cobra.Command{
		Use:   "search [query]",
		Short: "Busca productos en el catálogo",
		Args:  cobra.MinimumNArgs(1),
		RunE:  runCatalogSearch,
	}

	catalogInfoCmd = &cobra.Command{
		Use:   "info",
		Short: "Muestra información del catálogo",
		RunE:  runCatalogInfo,
	}
)

// Quote command flags
var (
	inputFile   string
	outputFile  string
	interactive bool
)

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVarP(&catalogPath, "catalog", "c",
		"./bd-products/school-bd.xlsx", "Ruta al catálogo Excel")
	rootCmd.PersistentFlags().Float64VarP(&threshold, "threshold", "t",
		80, "Umbral de match automático (0-100)")

	// Quote flags
	quoteCmd.Flags().StringVarP(&inputFile, "input", "i", "", "Archivo de lista de entrada")
	quoteCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Archivo Excel de salida")
	quoteCmd.Flags().BoolVar(&interactive, "interactive", true, "Modo interactivo para resolver ambiguos")
	quoteCmd.MarkFlagRequired("input")

	// Build command tree
	catalogCmd.AddCommand(catalogSearchCmd, catalogInfoCmd)
	rootCmd.AddCommand(quoteCmd, catalogCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runQuote(cmd *cobra.Command, args []string) error {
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
	// Use history from current dir for now
	matcherCfg.HistoryPath = "history.json"
	m := matcher.New(cat, matcherCfg)

	// First pass: find all matches and count how many need review
	type processedItem struct {
		item    parser.ListItem
		matches []matcher.Match
		isAuto  bool
		isHist  bool // Track if it came from history
	}

	term.StartSpinner("Analizando matches...")
	processed := make([]processedItem, len(items))
	needsReviewCount := 0

	for i, item := range items {
		matches := m.FindBest(item.Description, 5)
		isHist := len(matches) > 0 && matches[0].MatchType == "history"
		isAuto := isHist || (len(matches) > 0 && m.IsAutoMatch(matches[0].Score))

		processed[i] = processedItem{
			item:    item,
			matches: matches,
			isAuto:  isAuto,
			isHist:  isHist,
		}

		if !isAuto && len(matches) > 0 && interactive {
			needsReviewCount++
		}
	}
	term.StopSpinner()
	term.Success("Análisis completo: %d auto-match, %d requieren revisión",
		len(items)-needsReviewCount, needsReviewCount)

	// Create quotation
	quote := quotation.New()

	// Second pass: process items, showing interactive prompts for those that need review
	term.Title("Procesando items...")
	fmt.Println()

	reviewIndex := 0 // Track current review item for counter

	for i, proc := range processed {
		line := quotation.Line{
			LineNumber:   proc.item.LineNumber,
			OriginalText: proc.item.Original,
			Quantity:     proc.item.Quantity,
		}

		if proc.isAuto {
			// Auto-match
			line.Product = proc.matches[0].Product
			line.Confidence = proc.matches[0].Score
			line.NeedsReview = false

			matchMarker := ""
			if proc.isHist {
				matchMarker = "🧠 " // Brain icon for history
			}

			term.Success("[%d/%d] %s%s -> %s (%.0f%%)",
				i+1, len(items), matchMarker, truncate(proc.item.Original, 28),
				truncate(proc.matches[0].Product.Name, 28), proc.matches[0].Score)
		} else if len(proc.matches) > 0 && interactive {
			// Needs review - use fixed counter UI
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

				// Learn this selection!
				m.History.Add(proc.item.Description, line.Product.Code)
				m.History.Save() // Save immediately
			}
		} else if len(proc.matches) > 0 {
			// Best effort match without interaction
			line.Product = proc.matches[0].Product
			line.Confidence = proc.matches[0].Score
			line.NeedsReview = true
		} else {
			// No match found
			term.Warning("[%d/%d] Sin match: %s", i+1, len(items), truncate(proc.item.Original, 40))
		}

		quote.AddLine(line)
	}

	// Clear screen after interactive review and show results
	if needsReviewCount > 0 && interactive {
		term.ClearScreen()
		term.Header()
	}

	// Generate output
	if outputFile == "" {
		outputFile = quotation.GenerateOutputPath(".")
	}

	// Ensure output directory exists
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

func runCatalogSearch(cmd *cobra.Command, args []string) error {
	term := ui.New()

	// Load catalog
	term.StartSpinner("Cargando catálogo...")
	cat, err := catalog.LoadFromExcel(catalogPath)
	if err != nil {
		term.StopSpinner()
		term.Error("Error cargando catálogo: %v", err)
		return err
	}
	term.StopSpinner()

	// Create matcher and search
	m := matcher.New(cat, matcher.DefaultConfig())
	query := args[0]
	matches := m.FindBest(query, 10)

	// Extract products from matches
	products := make([]*catalog.Product, len(matches))
	for i, match := range matches {
		products[i] = match.Product
	}

	term.PrintCatalogSearch(query, products)
	return nil
}

func runCatalogInfo(cmd *cobra.Command, args []string) error {
	term := ui.New()

	term.StartSpinner("Cargando catálogo...")
	cat, err := catalog.LoadFromExcel(catalogPath)
	if err != nil {
		term.StopSpinner()
		term.Error("Error cargando catálogo: %v", err)
		return err
	}
	term.StopSpinner()

	term.Info("Catálogo: %s", catalogPath)
	term.Info("Total productos: %d", cat.Count())

	return nil
}

func runInteractiveMode(cmd *cobra.Command, args []string) error {
	term := ui.New()

	// Initial animation
	term.AnimateHeader()

	firstRun := true
	for {
		if !firstRun {
			term.ClearScreen()
			term.Header()
		}
		firstRun = false

		idx, err := term.ShowMainMenu()
		if err != nil {
			return err
		}

		switch idx {
		case 0: // Quote (Normal)
			input, err := term.PromptForInput("Ingresa ruta de lista (ej: lista.txt):")
			if err != nil {
				continue
			}
			if input == "" {
				continue
			}

			// Set global flags
			inputFile = input
			outputFile = ""
			interactive = true

			term.ClearScreen()
			if err := runQuote(nil, nil); err != nil {
				term.PromptForInput("Presiona Enter para continuar...")
			} else {
				term.PromptForInput("Presiona Enter para continuar...")
			}

		case 1: // Quote (Variant)
			input, err := term.PromptForInput("Ingresa ruta de lista (ej: lista.txt):")
			if err != nil {
				continue
			}
			if input == "" {
				continue
			}

			// Set global flags
			inputFile = input
			outputFile = ""
			interactive = true

			term.ClearScreen()
			if err := runQuoteVariant(nil, nil); err != nil {
				term.PromptForInput("Presiona Enter para continuar...")
			} else {
				term.PromptForInput("Presiona Enter para continuar...")
			}

		case 2: // Search
			query, err := term.PromptForInput("Producto a buscar:")
			if err != nil || query == "" {
				continue
			}

			term.ClearScreen()
			term.Header()
			runCatalogSearch(nil, []string{query})
			term.PromptForInput("Presiona Enter para continuar...")

		case 3: // Info
			term.ClearScreen()
			term.Header()
			runCatalogInfo(nil, nil)
			term.PromptForInput("Presiona Enter para continuar...")

		case 4: // Exit
			term.Info("¡Hasta luego!")
			os.Exit(0)
		}
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
