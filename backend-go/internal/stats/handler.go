package stats

import (
	"encoding/json"
	"net/http"
	"os"
	"sync"
	"time"
)

type Item struct {
	Price float64 `json:"price"`
}

type Stats struct {
	Total        int     `json:"total"`
	AveragePrice float64 `json:"averagePrice"`
}

// Handler serves the GET /api/stats route.
type Handler struct {
	dataPath string

	mu          sync.RWMutex
	cachedStats *Stats
	cachedMtime time.Time
}

func NewHandler(dataPath string) *Handler {
	return &Handler{dataPath: dataPath}
}

// GET /api/stats
func (h *Handler) Get() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info, err := os.Stat(h.dataPath)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to read data info"})
			return
		}

		h.mu.RLock()
		if h.cachedStats != nil && !info.ModTime().After(h.cachedMtime) {
			stats := h.cachedStats
			h.mu.RUnlock()
			writeJSON(w, http.StatusOK, stats)
			return
		}
		h.mu.RUnlock()

		h.mu.Lock()
		defer h.mu.Unlock()

		// Double-check cache validity under the exclusive write lock
		if h.cachedStats != nil && !info.ModTime().After(h.cachedMtime) {
			writeJSON(w, http.StatusOK, h.cachedStats)
			return
		}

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

		h.cachedStats = compute(items)
		h.cachedMtime = info.ModTime()

		writeJSON(w, http.StatusOK, h.cachedStats)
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
