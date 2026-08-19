package stats

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"
)

func TestHandler_Get(t *testing.T) {
	// Create a temp file
	tmpFile, err := os.CreateTemp("", "items-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// Write initial data
	initialData := []byte(`[{"price": 100}, {"price": 200}]`)
	if _, err := tmpFile.Write(initialData); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	handler := NewHandler(tmpFile.Name())

	// 1. First request (populates cache)
	req := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
	rr := httptest.NewRecorder()
	handler.Get().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status OK, got %d", rr.Code)
	}

	var stats Stats
	if err := json.Unmarshal(rr.Body.Bytes(), &stats); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if stats.Total != 2 {
		t.Errorf("expected total 2, got %d", stats.Total)
	}
	if stats.AveragePrice != 150 {
		t.Errorf("expected average price 150, got %f", stats.AveragePrice)
	}

	// 2. Modifying file and ensuring cache invalidation
	// Let's modify the file but wait a tiny bit to make sure ModTime changes
	time.Sleep(10 * time.Millisecond)
	newData := []byte(`[{"price": 100}, {"price": 200}, {"price": 300}]`)
	if err := os.WriteFile(tmpFile.Name(), newData, 0644); err != nil {
		t.Fatalf("failed to overwrite temp file: %v", err)
	}

	rr2 := httptest.NewRecorder()
	handler.Get().ServeHTTP(rr2, req)

	if rr2.Code != http.StatusOK {
		t.Errorf("expected status OK, got %d", rr2.Code)
	}

	var stats2 Stats
	if err := json.Unmarshal(rr2.Body.Bytes(), &stats2); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if stats2.Total != 3 {
		t.Errorf("expected total 3, got %d", stats2.Total)
	}
	if stats2.AveragePrice != 200 {
		t.Errorf("expected average price 200, got %f", stats2.AveragePrice)
	}

	// 3. Concurrency test (running with go test -race)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rrChan := httptest.NewRecorder()
			handler.Get().ServeHTTP(rrChan, req)
			if rrChan.Code != http.StatusOK {
				t.Errorf("concurrent request: expected status OK, got %d", rrChan.Code)
			}
		}()
	}
	wg.Wait()
}
