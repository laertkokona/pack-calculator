package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"pack-calculator/internal/calculator"
	"pack-calculator/internal/handlers"
)

func main() {
	// Initialize calculator
	calc := calculator.New()

	// Initialize handlers
	handler := handlers.New(calc)

	// Setup routes
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/calculate", handler.CalculatePacks)
	mux.HandleFunc("/api/calculate/query", handler.CalculatePacksQuery)
	mux.HandleFunc("/api/pack-sizes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetPackSizes(w, r)
		case http.MethodPut:
			handler.UpdatePackSizes(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"healthy"}`)
	})

	// Serve static files
	staticDir := "./static"
	if _, err := os.Stat(staticDir); os.IsNotExist(err) {
		// Try relative to executable
		ex, err := os.Executable()
		if err == nil {
			staticDir = filepath.Join(filepath.Dir(ex), "static")
		}
	}

	// Static file server with proper MIME types
	fileServer := http.FileServer(http.Dir(staticDir))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set proper content type for CSS and JS files
		if filepath.Ext(r.URL.Path) == ".css" {
			w.Header().Set("Content-Type", "text/css")
		} else if filepath.Ext(r.URL.Path) == ".js" {
			w.Header().Set("Content-Type", "application/javascript")
		}
		fileServer.ServeHTTP(w, r)
	}))

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)
	log.Printf("Static files served from: %s", staticDir)
	log.Printf("API endpoints:")
	log.Printf("  POST /api/calculate - Calculate packs for order")
	log.Printf("  GET  /api/calculate/query?quantity=X - Calculate via query param")
	log.Printf("  GET  /api/pack-sizes - Get current pack sizes")
	log.Printf("  PUT  /api/pack-sizes - Update pack sizes")
	log.Printf("  GET  /health - Health check")
	log.Printf("  GET  / - Web UI")

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}