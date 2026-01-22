package matcher

import (
	"math"
	"sort"
	"strings"

	"github.com/sahilm/fuzzy"
	"github.com/vicente/cotizador/internal/catalog"
)

// Match represents a potential product match
type Match struct {
	Product   *catalog.Product
	Score     float64 // 0-100 score
	MatchType string  // "exact", "fuzzy", "token"
}

// Matcher handles fuzzy matching of queries to products
type Matcher struct {
	catalog         *catalog.Catalog
	productNames    []string // For fuzzy library
	tokenFreqs      map[string]int
	totalDocs       int
	History         *History // Learning system
	autoThreshold   float64  // Score >= this is auto-matched
	reviewThreshold float64  // Score >= this but < auto needs review
}

// Config holds matcher configuration
type Config struct {
	AutoThreshold   float64 // Default: 80
	ReviewThreshold float64 // Default: 50
	HistoryPath     string  // Default: history.json
}

// DefaultConfig returns default matcher configuration
func DefaultConfig() Config {
	return Config{
		AutoThreshold:   80,
		ReviewThreshold: 50,
		HistoryPath:     "history.json",
	}
}

// New creates a new matcher with the given catalog
func New(cat *catalog.Catalog, cfg Config) *Matcher {
	// Build list of normalized product names for fuzzy search
	names := make([]string, len(cat.Products))
	tokenFreqs := make(map[string]int)

	for i, p := range cat.Products {
		names[i] = p.NormalizedName

		// Calculate token frequencies for IDF
		tokens := catalog.Tokenize(p.NormalizedName)
		seen := make(map[string]bool)
		for _, t := range tokens {
			if !seen[t] {
				tokenFreqs[t]++
				seen[t] = true
			}
		}
	}

	// Initialize history
	historyPath := cfg.HistoryPath
	if historyPath == "" {
		historyPath = "history.json"
	}
	history := NewHistory(historyPath)

	return &Matcher{
		catalog:         cat,
		productNames:    names,
		tokenFreqs:      tokenFreqs,
		totalDocs:       len(cat.Products),
		History:         history,
		autoThreshold:   cfg.AutoThreshold,
		reviewThreshold: cfg.ReviewThreshold,
	}
}

// getIDF calculates Inverse Document Frequency for a token
func (m *Matcher) getIDF(token string) float64 {
	freq := m.tokenFreqs[token]
	if freq == 0 {
		// Token not in catalog? Treat it as VERY rare (freq=1).
		// This ensures that typos or specific user terms (like plurals)
		// are weighted heavily, forcing the matcher to look for partial matches
		// rather than ignoring them.
		return math.Log(float64(m.totalDocs))
	}
	return math.Log(float64(m.totalDocs) / float64(freq))
}

// FindBest finds the best matching products for a query
func (m *Matcher) FindBest(query string, limit int) []Match {
	if limit <= 0 {
		limit = 5
	}

	normalized := catalog.Normalize(query)

	// 0. Check History
	if code, found := m.History.Get(normalized); found {
		// Find product by code
		for _, p := range m.catalog.Products {
			if p.Code == code {
				// Return instant high-confidence match
				return []Match{{
					Product:   p,
					Score:     100, // Trusted history
					MatchType: "history",
				}}
			}
		}
	}

	tokens := catalog.Tokenize(query)

	// Score all products
	scored := make([]Match, 0, len(m.catalog.Products))

	// Use fuzzy library for base matching
	fuzzyMatches := fuzzy.Find(normalized, m.productNames)

	// Create a map of fuzzy scores
	fuzzyScores := make(map[int]int)
	for _, fm := range fuzzyMatches {
		fuzzyScores[fm.Index] = fm.Score
	}

	// Score each product
	for i, product := range m.catalog.Products {
		score := m.scoreProduct(product, normalized, tokens, fuzzyScores[i])
		if score > 0 {
			matchType := "fuzzy"
			if score >= 95 {
				matchType = "exact"
			} else if score < 60 {
				matchType = "token"
			}

			scored = append(scored, Match{
				Product:   product,
				Score:     score,
				MatchType: matchType,
			})
		}
	}

	// Sort by score descending
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	// Return top matches
	if len(scored) > limit {
		scored = scored[:limit]
	}

	return scored
}

// FindBestVariant finds best matches while excluding products in history
func (m *Matcher) FindBestVariant(query string, limit int) []Match {
	if limit <= 0 {
		limit = 5
	}

	normalized := catalog.Normalize(query)

	// Get products to exclude
	excludeProducts := m.History.GetUsedProducts()

	tokens := catalog.Tokenize(query)

	// Score all products (excluding those in history)
	scored := make([]Match, 0, len(m.catalog.Products))

	// Use fuzzy library for base matching
	fuzzyMatches := fuzzy.Find(normalized, m.productNames)

	// Create a map of fuzzy scores
	fuzzyScores := make(map[int]int)
	for _, fm := range fuzzyMatches {
		fuzzyScores[fm.Index] = fm.Score
	}

	// Score each product (skip if in exclusion list)
	for i, product := range m.catalog.Products {
		// Skip products already used
		if excludeProducts[product.Code] {
			continue
		}

		score := m.scoreProduct(product, normalized, tokens, fuzzyScores[i])
		if score > 0 {
			matchType := "fuzzy"
			if score >= 95 {
				matchType = "exact"
			} else if score < 60 {
				matchType = "token"
			}

			scored = append(scored, Match{
				Product:   product,
				Score:     score,
				MatchType: matchType,
			})
		}
	}

	// Sort by score descending
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	// Return top matches
	if len(scored) > limit {
		scored = scored[:limit]
	}

	return scored
}

// scoreProduct calculates a combined score for a product
func (m *Matcher) scoreProduct(product *catalog.Product, query string, queryTokens []string, fuzzyScore int) float64 {
	var score float64

	// 1. Fuzzy string score (normalized to 0-100)
	// The sahilm/fuzzy library returns variable scores, normalize them
	if fuzzyScore > 0 {
		score = float64(fuzzyScore)
		// Clamp and scale
		if score > 100 {
			score = 100
		}
	}

	// 2. Weighted Token Overlap (TF-IDF)
	// This replaces simple count. Rare words count MORE.
	productTokens := catalog.Tokenize(product.NormalizedName)
	tokenScore := m.weightedTokenScore(queryTokens, productTokens)

	// Heavily favor token matching over fuzzy string similarity
	// Token matching with TF-IDF understands semantic importance (grafito > lapices)
	// Fuzzy matching just looks at string similarity
	score = (score * 0.1) + (tokenScore * 0.9)

	// REMOVED: Key token bonus interferes with TF-IDF
	// TF-IDF already handles importance weighting automatically
	// Manual bonuses were giving equal weight to generic terms like "lapiz"
	// keyTokenBonus := m.keyTokenBonus(queryTokens, productTokens)
	// score += keyTokenBonus

	// 4. Substring match bonus
	if strings.Contains(product.NormalizedName, normalizedQuery(query)) { // Helper needed? No, query is normalized
		score += 15
	} else if strings.Contains(query, product.NormalizedName) {
		score += 12
	}

	// 5. Exact match bonus
	if product.NormalizedName == query {
		score = 100
	}

	// Clamp to 100
	if score > 100 {
		score = 100
	}

	return score
}

// weightedTokenScore calculates overlap weighted by IDF
func (m *Matcher) weightedTokenScore(queryTokens, productTokens []string) float64 {
	if len(queryTokens) == 0 {
		return 0
	}

	productTokenSet := make(map[string]bool)
	for _, t := range productTokens {
		productTokenSet[t] = true
	}

	var totalWeight float64
	var matchedWeight float64

	for _, qt := range queryTokens {
		idf := m.getIDF(qt)
		// Boost IDF slightly to ensure even common words contribute something?
		// log(N/N) = 0. We want common words to have non-zero weight.
		// Use log(N / (df + 1)) + 1?
		// Standard smoothing: log(1 + N/df). Always > 0.
		// Let's use simple smoothing: idf + 0.5
		weight := idf + 0.5
		totalWeight += weight

		// Check exact match
		if productTokenSet[qt] {
			matchedWeight += weight
			continue
		}

		// Check partial match
		for pt := range productTokenSet {
			if strings.HasPrefix(pt, qt) || strings.HasPrefix(qt, pt) {
				matchedWeight += weight * 0.8 // Partial match penalty
				break
			}
		}
	}

	if totalWeight == 0 {
		return 0
	}

	return (matchedWeight / totalWeight) * 100
}

// keyTokenBonus gives extra points for matching important tokens
func (m *Matcher) keyTokenBonus(queryTokens, productTokens []string) float64 {
	// Key tokens that are very specific and should boost score significantly
	keyTokens := map[string]float64{
		"lapiz": 15, "lapices": 15, "grafito": 20, "grafitos": 20,
		"goma": 15, "borrar": 15, "borrador": 15,
		"tijera": 20, "tijeras": 20, "punta": 10, "roma": 15,
		"adhesivo": 15, "barra": 10,
		"bicolor": 20, "colores": 15, "color": 10,
		"papel": 10, "lustre": 20,
		"pizarra": 20, "cinta": 15, "doble": 10, "faz": 15,
		"masking": 20, "maskingtape": 25,
		"block": 20, "medium": 15,
		"carpeta": 20, "archivador": 20, "azul": 10, "roja": 10, "rojo": 10,
		"destacador": 20, "destacadores": 20,
		"regla": 20, "plastica": 10,
		"sacapuntas": 25, "sacapunta": 25, "deposito": 15,
		"cuento": 20, "lectura": 15,
		"palitos": 20, "helado": 15, "helados": 15,
		"hojas": 10, "adhesivas": 15, "brillante": 15,
	}

	productTokenSet := make(map[string]bool)
	for _, t := range productTokens {
		productTokenSet[t] = true
	}

	var bonus float64
	for _, qt := range queryTokens {
		if productTokenSet[qt] {
			if keyBonus, ok := keyTokens[qt]; ok {
				bonus += keyBonus
			}
		}
		// Also check partial matches for key tokens
		for pt := range productTokenSet {
			if strings.HasPrefix(pt, qt) || strings.HasPrefix(qt, pt) {
				if keyBonus, ok := keyTokens[qt]; ok {
					bonus += keyBonus * 0.5 // Half bonus for partial
				}
			}
		}
	}

	// Cap the key token bonus
	if bonus > 40 {
		bonus = 40
	}

	return bonus
}

// IsAutoMatch returns true if the score qualifies for automatic matching
func (m *Matcher) IsAutoMatch(score float64) bool {
	return score >= m.autoThreshold
}

// NeedsReview returns true if the score requires human review
func (m *Matcher) NeedsReview(score float64) bool {
	return score >= m.reviewThreshold && score < m.autoThreshold
}

// IsNoMatch returns true if the score is too low
func (m *Matcher) IsNoMatch(score float64) bool {
	return score < m.reviewThreshold
}

// normalizedQuery ensures consistent normalization calls
func normalizedQuery(q string) string {
	return catalog.Normalize(q)
}
