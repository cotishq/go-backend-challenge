package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/assessment/backend-go/internal/items"
	"github.com/assessment/backend-go/internal/stats"
	"github.com/rs/cors"
)

func main() {
	port := "4001"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	dataPath := os.Getenv("DATA_PATH")
	if dataPath == "" {
		dataPath = "../data/items.json"
	}

	mux := http.NewServeMux()

	itemsHandler := items.NewHandler(dataPath)
	statsHandler := stats.NewHandler(dataPath)

	logged := func(pattern string, h http.Handler) {
		mux.Handle(pattern, loggingMiddleware(h))
	}

	// Items routes
	logged("GET /api/items",           itemsHandler.List())
	logged("GET /api/items/{id}",      itemsHandler.Get())
	logged("POST /api/items",          itemsHandler.Create())
	logged("PUT /api/items/{id}",      itemsHandler.Update())
	logged("DELETE /api/items/{id}",   itemsHandler.Delete())

	// Stats route
	logged("GET /api/stats", statsHandler.Get())

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"http://localhost:3000", "http://localhost:4001"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type"},
	})

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      c.Handler(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Backend running on http://localhost:%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}
	log.Println("Server stopped.")
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
