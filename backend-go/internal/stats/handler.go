package stats

import (
	"encoding/json"
	"net/http"
	"os"
)

type Item struct {
	Price float64 `json:"price"`
}

type Stats struct {
	Total        int     `json:"total"`
	AveragePrice float64 `json:"averagePrice"`
}

// Handler serves the GET /api/stats route.
//
// BUG: Stats are recomputed from disk on every single request — no caching.
// For a large dataset this is unnecessarily expensive.
//
// Fix: Cache the computed Stats in memory. Invalidate the cache only when
// items.json is modified (hint: compare os.Stat().ModTime() across calls).
type Handler struct {
	dataPath string

	// TODO: add cache fields here
}

func NewHandler(dataPath string) *Handler {
	return &Handler{dataPath: dataPath}
}

// GET /api/stats
func (h *Handler) Get() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// BUG: reads and parses the entire file on every request.
		raw, err := os.ReadFile(h.dataPath)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to read data"})
			return
		}

		var items []Item
		if err := json.Unmarshal(raw, &items); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to parse data"})
			return
		}

		writeJSON(w, http.StatusOK, compute(items))
	})
}

func compute(items []Item) *Stats {
	if len(items) == 0 {
		return &Stats{}
	}
	var sum float64
	for _, item := range items {
		sum += item.Price
	}
	return &Stats{
		Total:        len(items),
		AveragePrice: sum / float64(len(items)),
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
