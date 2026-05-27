package items

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Item mirrors the JSON structure in data/items.json.
type Item struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
}

// Handler holds shared state for the items routes.
type Handler struct {
	dataPath string

	mu          sync.RWMutex
	cached      []Item
	cachedMtime time.Time
}

func NewHandler(dataPath string) *Handler {
	return &Handler{dataPath: dataPath}
}

// readData reads items.json, using an in-memory cache keyed on file mtime.
//
// BUG: There is a race condition in this function.
// Identify it and fix it.
func (h *Handler) readData() ([]Item, error) {
	info, err := os.Stat(h.dataPath)
	if err != nil {
		return nil, err
	}

	h.mu.RLock()
	if h.cached != nil && !info.ModTime().After(h.cachedMtime) {
		items := h.cached
		h.mu.RUnlock()
		return items, nil
	}
	h.mu.RUnlock()
	// ↑ Lock is released here. Another goroutine can now enter and also
	//   proceed past this point before either writes the cache.

	raw, err := os.ReadFile(h.dataPath)
	if err != nil {
		return nil, err
	}
	var items []Item
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}

	// BUG: We write to h.cached and h.cachedMtime without holding any lock.
	h.cached = items
	h.cachedMtime = info.ModTime()

	return items, nil
}

// writeData persists items to disk and invalidates the cache.
func (h *Handler) writeData(items []Item) error {
	raw, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(h.dataPath, raw, 0644); err != nil {
		return err
	}
	h.mu.Lock()
	h.cached = nil
	h.mu.Unlock()
	return nil
}

// GET /api/items?q=&page=1&pageSize=50
func (h *Handler) List() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := h.readData()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to read data"})
			return
		}

		q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
		page := parseIntDefault(r.URL.Query().Get("page"), 1)
		pageSize := parseIntDefault(r.URL.Query().Get("pageSize"), 50)
		if page < 1 {
			page = 1
		}
		const maxPageSize = 200
		if pageSize < 1 || pageSize > maxPageSize {
			pageSize = 50
		}

		results := data
		if q != "" {
			filtered := make([]Item, 0)
			for _, item := range data {
				if strings.Contains(strings.ToLower(item.Name), q) {
					filtered = append(filtered, item)
				}
			}
			results = filtered
		}

		total := len(results)
		offset := (page - 1) * pageSize
		if offset > total {
			offset = total
		}
		end := offset + pageSize
		if end > total {
			end = total
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"items":    results[offset:end],
			"total":    total,
			"page":     page,
			"pageSize": pageSize,
			"q":        q,
		})
	})
}

// GET /api/items/{id}
func (h *Handler) Get() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
			return
		}

		data, err := h.readData()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to read data"})
			return
		}

		for _, item := range data {
			if item.ID == id {
				writeJSON(w, http.StatusOK, item)
				return
			}
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "item not found"})
	})
}

// POST /api/items
//
// BUG: This handler is missing input validation entirely.
// A request with an empty name or a negative price is accepted without error.
// Add validation and return 400 Bad Request with a descriptive message when:
//   - name is missing or blank
//   - price is negative
func (h *Handler) Create() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var newItem Item
		if err := json.NewDecoder(r.Body).Decode(&newItem); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}

		// TODO: validate newItem fields before saving

		data, err := h.readData()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to read data"})
			return
		}

		newItem.ID = int(time.Now().UnixMilli())
		data = append(data, newItem)

		if err := h.writeData(data); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to save data"})
			return
		}
		writeJSON(w, http.StatusCreated, newItem)
	})
}

// PUT /api/items/{id}
//
// TODO: Implement this handler.
//
// Requirements:
//   - Decode the JSON request body into an Item.
//   - Validate the fields (same rules as POST).
//   - Find the item with the matching ID in the data file.
//   - If not found, return 404.
//   - Update name, category, and price fields (do NOT allow changing the ID).
//   - Persist the updated list and return the updated item with 200 OK.
func (h *Handler) Update() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "not implemented"})
	})
}

// DELETE /api/items/{id}
//
// TODO: Implement this handler.
//
// Requirements:
//   - Parse the {id} path parameter.
//   - Find the item with the matching ID.
//   - If not found, return 404.
//   - Remove it from the list and persist the file.
//   - Return 204 No Content (no body).
func (h *Handler) Delete() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "not implemented"})
	})
}

// --- helpers -----------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func parseIntDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
