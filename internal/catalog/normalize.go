package catalog

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// removeAccents removes diacritical marks from text
var removeAccentsTransformer = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

// Global synonym dictionary (loaded on init)
var synonyms *SynonymDict

func init() {
	synonyms = NewSynonymDict()
	// Try to load from synonyms.json in current dir
	synonyms.LoadFromFile("synonyms.json")
}

// Normalize converts text to lowercase and removes accents for matching
func Normalize(s string) string {
	// Remove accents
	result, _, _ := transform.String(removeAccentsTransformer, s)
	// Lowercase
	result = strings.ToLower(result)
	// Remove extra whitespace
	result = strings.Join(strings.Fields(result), " ")
	// Apply synonyms
	result = synonyms.Apply(result)
	return result
}

// Tokenize splits normalized text into searchable tokens
func Tokenize(s string) []string {
	normalized := Normalize(s)
	words := strings.Fields(normalized)

	// Filter out common stop words that don't help matching
	stopWords := map[string]bool{
		"de": true, "la": true, "el": true, "los": true, "las": true,
		"un": true, "una": true, "unos": true, "unas": true,
		"y": true, "o": true, "con": true, "para": true,
		"unidades": true, "unidad": true,
	}

	tokens := make([]string, 0, len(words))
	for _, w := range words {
		if !stopWords[w] && len(w) > 1 {
			tokens = append(tokens, w)
		}
	}
	return tokens
}
