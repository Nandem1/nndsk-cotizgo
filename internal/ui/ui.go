package ui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/manifoldco/promptui"
	"github.com/olekukonko/tablewriter"
	"github.com/vicente/cotizador/internal/catalog"
	"github.com/vicente/cotizador/internal/matcher"
	"github.com/vicente/cotizador/internal/quotation"
)

// formatPrice formats a price with thousand separators (Chilean style)
func formatPrice(amount float64) string {
	// Format with dots as thousand separator
	intPart := int64(amount)
	str := fmt.Sprintf("%d", intPart)

	// Add thousand separators
	var result strings.Builder
	n := len(str)
	for i, c := range str {
		if i > 0 && (n-i)%3 == 0 {
			result.WriteRune('.')
		}
		result.WriteRune(c)
	}
	return "$" + result.String()
}

// Color palette - Premium aesthetic
var (
	// Primary colors
	Primary   = color.New(color.FgHiCyan, color.Bold).SprintFunc()
	Secondary = color.New(color.FgHiMagenta).SprintFunc()
	Accent    = color.New(color.FgHiYellow).SprintFunc()

	// Status colors
	Success = color.New(color.FgHiGreen, color.Bold).SprintFunc()
	Warning = color.New(color.FgHiYellow, color.Bold).SprintFunc()
	Error   = color.New(color.FgHiRed, color.Bold).SprintFunc()
	Info    = color.New(color.FgHiBlue).SprintFunc()

	// Text styles
	Bold      = color.New(color.Bold).SprintFunc()
	Dim       = color.New(color.Faint).SprintFunc()
	Underline = color.New(color.Underline).SprintFunc()

	// Gradient-like colors for visual hierarchy
	Gradient1 = color.New(color.FgHiCyan).SprintFunc()
	Gradient2 = color.New(color.FgCyan).SprintFunc()
	Gradient3 = color.New(color.FgHiBlue).SprintFunc()
	Gradient4 = color.New(color.FgBlue).SprintFunc()

	// Highlight colors
	Highlight    = color.New(color.FgBlack, color.BgHiCyan).SprintFunc()
	HighlightAlt = color.New(color.FgBlack, color.BgHiMagenta).SprintFunc()
)

// UI handles terminal output
type UI struct {
	spinner *spinner.Spinner
}

// New creates a new UI instance
func New() *UI {
	s := spinner.New(spinner.CharSets[14], 80*time.Millisecond)
	s.Color("cyan", "bold")
	return &UI{spinner: s}
}

// StartSpinner starts the loading spinner with a message
func (u *UI) StartSpinner(message string) {
	u.spinner.Suffix = " " + Gradient2(message)
	u.spinner.Start()
}

// StopSpinner stops the spinner
func (u *UI) StopSpinner() {
	u.spinner.Stop()
}

// Success prints a success message
func (u *UI) Success(format string, args ...interface{}) {
	fmt.Printf("  %s %s\n", Success("[OK]"), fmt.Sprintf(format, args...))
}

// Warning prints a warning message
func (u *UI) Warning(format string, args ...interface{}) {
	fmt.Printf("  %s %s\n", Warning("[!]"), Accent(fmt.Sprintf(format, args...)))
}

// Error prints an error message
func (u *UI) Error(format string, args ...interface{}) {
	fmt.Printf("  %s %s\n", Error("[ERROR]"), fmt.Sprintf(format, args...))
}

// Info prints an info message
func (u *UI) Info(format string, args ...interface{}) {
	fmt.Printf("  %s %s\n", Info("[i]"), fmt.Sprintf(format, args...))
}

// Title prints a section title
func (u *UI) Title(title string) {
	fmt.Println()
	fmt.Printf("  %s %s\n", Gradient3(">>>"), Primary(title))
	fmt.Println()
}

// Header prints a premium header banner
func (u *UI) Header() {
	fmt.Println()

	// Top border
	border := strings.Repeat("─", 66)
	fmt.Printf("  %s\n", Gradient2("┌"+border+"┐"))

	// ASCII art with gradient
	lines := []string{
		"   ██████╗ ██████╗ ████████╗██╗███████╗ █████╗ ██████╗  ██████╗ ██████╗  ",
		"  ██╔════╝██╔═══██╗╚══██╔══╝██║╚══███╔╝██╔══██╗██╔══██╗██╔═══██╗██╔══██╗ ",
		"  ██║     ██║   ██║   ██║   ██║  ███╔╝ ███████║██║  ██║██║   ██║██████╔╝ ",
		"  ██║     ██║   ██║   ██║   ██║ ███╔╝  ██╔══██║██║  ██║██║   ██║██╔══██╗ ",
		"  ╚██████╗╚██████╔╝   ██║   ██║███████╗██║  ██║██████╔╝╚██████╔╝██║  ██║ ",
		"   ╚═════╝ ╚═════╝    ╚═╝   ╚═╝╚══════╝╚═╝  ╚═╝╚═════╝  ╚═════╝ ╚═╝  ╚═╝ ",
	}

	gradients := []*color.Color{
		color.New(color.FgHiCyan, color.Bold),
		color.New(color.FgHiCyan),
		color.New(color.FgCyan),
		color.New(color.FgCyan),
		color.New(color.FgHiBlue),
		color.New(color.FgBlue),
	}

	for i, line := range lines {
		fmt.Printf("  %s%s%s\n", Gradient2("│"), gradients[i].Sprint(line), Gradient2("│"))
	}

	// Tagline
	tagline := "         Cotizaciones automaticas con fuzzy matching          "
	fmt.Printf("  %s%s%s\n", Gradient2("│"), Dim(tagline), Gradient2("│"))

	// Bottom border
	fmt.Printf("  %s\n", Gradient2("└"+border+"┘"))
	fmt.Println()
}

// PrintStats prints quotation statistics in a premium box
func (u *UI) PrintStats(stats quotation.Stats) {
	fmt.Println()

	// Box drawing with gradient
	width := 58
	topBorder := "╔" + strings.Repeat("═", width) + "╗"
	midBorder := "╠" + strings.Repeat("═", width) + "╣"
	botBorder := "╚" + strings.Repeat("═", width) + "╝"

	fmt.Printf("  %s\n", Primary(topBorder))

	// Title
	title := "RESUMEN COTIZACION"
	padding := (width - len(title)) / 2
	titleLine := strings.Repeat(" ", padding) + title + strings.Repeat(" ", width-padding-len(title))
	fmt.Printf("  %s%s%s\n", Primary("║"), Highlight(" "+titleLine+" "), Primary("║"))

	fmt.Printf("  %s\n", Primary(midBorder))

	// Stats
	printStatLine := func(label string, value string, valueColor func(a ...interface{}) string) {
		line := fmt.Sprintf("  %-20s %s", label, valueColor(value))
		padded := line + strings.Repeat(" ", width-len(label)-len(value)-4)
		fmt.Printf("  %s%s%s\n", Primary("║"), padded, Primary("║"))
	}

	printStatLine("Items totales:", fmt.Sprintf("%d", stats.TotalItems), Bold)
	printStatLine("Matcheados:", fmt.Sprintf("%d", stats.MatchedItems), Success)
	printStatLine("Omitidos:", fmt.Sprintf("%d", stats.SkippedItems), Dim)
	printStatLine("Tasa de match:", fmt.Sprintf("%.1f%%", stats.MatchRate), Accent)

	fmt.Printf("  %s\n", Primary(midBorder))

	// Subtotal highlighted
	subtotalLabel := "  SUBTOTAL"
	subtotalValue := formatPrice(stats.Subtotal)
	subtotalLine := fmt.Sprintf("%-20s %s", subtotalLabel, subtotalValue)
	padded := subtotalLine + strings.Repeat(" ", width-len(subtotalLine)+2)
	fmt.Printf("  %s%s%s\n", Primary("║"), HighlightAlt(" "+padded), Primary("║"))

	fmt.Printf("  %s\n", Primary(botBorder))
	fmt.Println()
}

// PrintMatchTable prints matches in a premium table format
func (u *UI) PrintMatchTable(lines []quotation.Line) {
	fmt.Println()
	fmt.Printf("  %s %s\n", Gradient3(">>>"), Primary("Detalle de items"))
	fmt.Println()

	table := tablewriter.NewTable(os.Stdout)
	table.Header(
		Gradient1("#"),
		Gradient1("ITEM ORIGINAL"),
		Gradient1("PRODUCTO ASIGNADO"),
		Gradient1("CANT."),
		Gradient1("PRECIO"),
		Gradient1("TOTAL"),
		Gradient1("MATCH"),
	)

	for i, line := range lines {
		num := fmt.Sprintf("%d", i+1)

		if line.Skipped {
			table.Append(
				Dim(num),
				Dim(truncate(line.OriginalText, 32)),
				Dim("-- omitido --"),
				Dim("-"),
				Dim("-"),
				Dim("-"),
				Dim("-"),
			)
		} else if line.Product != nil {
			var matchStr string
			var matchCol func(a ...interface{}) string

			if line.Confidence >= 80 {
				matchCol = Success
				matchStr = fmt.Sprintf("%.0f%%", line.Confidence)
			} else if line.Confidence >= 50 {
				matchCol = Warning
				matchStr = fmt.Sprintf("%.0f%%", line.Confidence)
			} else {
				matchCol = Error
				matchStr = fmt.Sprintf("%.0f%%", line.Confidence)
			}

			table.Append(
				Gradient3(num),
				truncate(line.OriginalText, 32),
				Secondary(truncate(line.Product.Name, 32)),
				Accent(fmt.Sprintf("%d", line.Quantity)),
				formatPrice(line.UnitPrice),
				Bold(formatPrice(line.Total)),
				matchCol(matchStr),
			)
		} else {
			table.Append(
				Gradient3(num),
				truncate(line.OriginalText, 32),
				Error("-- sin match --"),
				fmt.Sprintf("%d", line.Quantity),
				"-",
				"-",
				Error("0%"),
			)
		}
	}

	table.Render()
	fmt.Println()
}

// ClearScreen clears the terminal screen
func (u *UI) ClearScreen() {
	cmd := exec.Command("cmd", "/c", "cls")
	cmd.Stdout = os.Stdout
	cmd.Run()
}

// ClearLines clears n lines above cursor and moves cursor up
func (u *UI) ClearLines(n int) {
	for i := 0; i < n; i++ {
		fmt.Print("\033[1A\033[2K")
	}
}

// ShowReviewScreen shows a compact screen for interactive review
func (u *UI) ShowReviewScreen(current, total int, original string) {
	u.ClearScreen()
	u.Header()

	// Progress line
	progress := float64(current) / float64(total) * 100
	barWidth := 40
	filled := int(float64(current) / float64(total) * float64(barWidth))
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)

	fmt.Printf("  %s %s %s\n",
		Accent(fmt.Sprintf("REVISIÓN [%d/%d]", current, total)),
		Gradient2(bar),
		Dim(fmt.Sprintf("%.0f%%", progress)))

	// Divider
	fmt.Printf("  %s\n", Dim(strings.Repeat("─", 60)))

	// Current item
	fmt.Printf("  %s\n", Dim("Item a revisar:"))
	fmt.Printf("  %s\n", Primary(original))
}

// PromptForMatch prompts user to select from match options with fixed UI
func (u *UI) PromptForMatch(itemNum int, original string, matches []matcher.Match, current, total int) (int, error) {
	// Show compact review screen
	if current > 0 && total > 0 {
		u.ShowReviewScreen(current, total, original)
	} else {
		fmt.Printf("  %s %s\n", Gradient3(">>>"), Dim("Item original:"))
		fmt.Printf("      %s\n\n", Primary(original))
	}

	// Build options
	items := make([]string, len(matches)+1)
	for i, m := range matches {
		scoreColor := Dim
		if m.Score >= 70 {
			scoreColor = Success
		} else if m.Score >= 50 {
			scoreColor = Warning
		}
		items[i] = fmt.Sprintf("%s %s - %s %s",
			scoreColor(fmt.Sprintf("[%.0f%%]", m.Score)),
			Accent(m.Product.Code),
			truncate(m.Product.Name, 40),
			Dim(fmt.Sprintf("(%s)", formatPrice(m.Product.Price))))
	}
	items[len(matches)] = Dim("[OMITIR] Saltar este item")

	prompt := promptui.Select{
		Label: Gradient2("Selecciona producto"),
		Items: items,
		Size:  len(items),
		Templates: &promptui.SelectTemplates{
			Active:   "  {{ . | cyan | bold }}",
			Inactive: "  {{ . }}",
			Selected: "  " + Success("[OK]") + " {{ . }}",
		},
	}

	idx, _, err := prompt.Run()
	if err != nil {
		return -1, err
	}

	if idx == len(matches) {
		return -1, nil // Skip
	}

	return idx, nil
}

// PrintCatalogSearch prints catalog search results
func (u *UI) PrintCatalogSearch(query string, products []*catalog.Product) {
	fmt.Println()
	fmt.Printf("  %s Resultados para: %s\n\n", Gradient3(">>>"), Primary(query))

	if len(products) == 0 {
		u.Warning("No se encontraron productos")
		return
	}

	table := tablewriter.NewTable(os.Stdout)
	table.Header(
		Gradient1("CODIGO"),
		Gradient1("PRODUCTO"),
		Gradient1("PRECIO"),
	)

	for _, p := range products {
		table.Append(
			Accent(p.Code),
			p.Name,
			Bold(formatPrice(p.Price)),
		)
	}

	table.Render()
	fmt.Println()
}

// PrintDivider prints a visual divider
func (u *UI) PrintDivider() {
	fmt.Printf("  %s\n", Dim(strings.Repeat("─", 60)))
}

// truncate truncates a string to max length
func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-3]) + "..."
}

// ShowMainMenu shows the main interactive menu
func (u *UI) ShowMainMenu() (int, error) {
	prompt := promptui.Select{
		Label: Gradient2("Selecciona una opción"),
		Items: []string{
			"📝 Generar nueva cotización",
			"🔄 Generar cotización (variante)",
			"🔍 Buscar productos en catálogo",
			"📊 Ver información del catálogo",
			"🚪 Salir",
		},
		Templates: &promptui.SelectTemplates{
			Active:   "  {{ . | cyan | bold }}",
			Inactive: "  {{ . }}",
			Selected: "  " + Success(">>>") + " {{ . }}",
		},
	}

	idx, _, err := prompt.Run()
	return idx, err
}

// PromptForInput prompts the user for text input
func (u *UI) PromptForInput(label string) (string, error) {
	prompt := promptui.Prompt{
		Label: Primary(label),
		Templates: &promptui.PromptTemplates{
			Prompt:  "{{ . }} ",
			Valid:   "{{ . | green }} ",
			Invalid: "{{ . | red }} ",
			Success: "{{ . | bold }} ",
		},
	}
	return prompt.Run()
}

// AnimateHeader prints the header with a reveal animation
func (u *UI) AnimateHeader() {
	u.ClearScreen()
	fmt.Println()

	// Top border
	border := strings.Repeat("─", 66)
	fmt.Printf("  %s\n", Gradient2("┌"+border+"┐"))
	time.Sleep(30 * time.Millisecond)

	// ASCII art with gradient
	lines := []string{
		"   ██████╗ ██████╗ ████████╗██╗███████╗ █████╗ ██████╗  ██████╗ ██████╗  ",
		"  ██╔════╝██╔═══██╗╚══██╔══╝██║╚══███╔╝██╔══██╗██╔══██╗██╔═══██╗██╔══██╗ ",
		"  ██║     ██║   ██║   ██║   ██║  ███╔╝ ███████║██║  ██║██║   ██║██████╔╝ ",
		"  ██║     ██║   ██║   ██║   ██║ ███╔╝  ██╔══██║██║  ██║██║   ██║██╔══██╗ ",
		"  ╚██████╗╚██████╔╝   ██║   ██║███████╗██║  ██║██████╔╝╚██████╔╝██║  ██║ ",
		"   ╚═════╝ ╚═════╝    ╚═╝   ╚═╝╚══════╝╚═╝  ╚═╝╚═════╝  ╚═════╝ ╚═╝  ╚═╝ ",
	}

	gradients := []*color.Color{
		color.New(color.FgHiCyan, color.Bold),
		color.New(color.FgHiCyan),
		color.New(color.FgCyan),
		color.New(color.FgCyan),
		color.New(color.FgHiBlue),
		color.New(color.FgBlue),
	}

	for i, line := range lines {
		fmt.Printf("  %s%s%s\n", Gradient2("│"), gradients[i].Sprint(line), Gradient2("│"))
		time.Sleep(50 * time.Millisecond)
	}

	// Tagline
	tagline := "         Cotizaciones automaticas con fuzzy matching          "
	fmt.Printf("  %s%s%s\n", Gradient2("│"), Dim(tagline), Gradient2("│"))
	time.Sleep(30 * time.Millisecond)

	// Bottom border
	fmt.Printf("  %s\n", Gradient2("└"+border+"┘"))
	fmt.Println()
	time.Sleep(30 * time.Millisecond)
}
