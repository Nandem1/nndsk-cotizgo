package matcher

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
)

// History manages learned matches
type History struct {
	matches map[string]string // NormalizedQuery -> ProductCode
	mu      sync.RWMutex
	path    string
}

// NewHistory creates a new history manager
func NewHistory(path string) *History {
	h := &History{
		matches: make(map[string]string),
		path:    path,
	}
	h.load()
	return h
}

// load reads history from file
func (h *History) load() {
	h.mu.Lock()
	defer h.mu.Unlock()

	data, err := os.ReadFile(h.path)
	if err != nil {
		return // Ignore error, start empty
	}

	json.Unmarshal(data, &h.matches)
}

// Save writes history to file
func (h *History) Save() error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.MarshalIndent(h.matches, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(h.path, data, 0644)
}

// Add learns a new match
func (h *History) Add(query string, productCode string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	key := strings.TrimSpace(strings.ToLower(query))
	h.matches[key] = productCode
}

// Get returns a learned product code if exists
func (h *History) Get(query string) (string, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	key := strings.TrimSpace(strings.ToLower(query))
	code, ok := h.matches[key]
	return code, ok
}

// GetUsedProducts returns all product codes that have been used in history
func (h *History) GetUsedProducts() map[string]bool {
	h.mu.RLock()
	defer h.mu.RUnlock()

	used := make(map[string]bool)
	for _, code := range h.matches {
		used[code] = true
	}
	return used
}
