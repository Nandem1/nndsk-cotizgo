package catalog

import (
	"encoding/json"
	"os"
	"strings"
)

// SynonymDict holds synonym mappings
type SynonymDict struct {
	mappings map[string]string
}

// NewSynonymDict creates a new synonym dictionary
func NewSynonymDict() *SynonymDict {
	return &SynonymDict{
		mappings: make(map[string]string),
	}
}

// LoadFromFile loads synonyms from a JSON file
func (d *SynonymDict) LoadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		// If file doesn't exist, just use empty dict
		return nil
	}

	return json.Unmarshal(data, &d.mappings)
}

// Apply replaces synonyms in the text
func (d *SynonymDict) Apply(text string) string {
	if len(d.mappings) == 0 {
		return text
	}

	words := strings.Fields(text)
	for i, word := range words {
		if replacement, found := d.mappings[word]; found {
			words[i] = replacement
		}
	}

	return strings.Join(words, " ")
}
