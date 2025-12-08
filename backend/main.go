package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "test_results.db"
	}

	db, err := NewDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	server := NewServer(db)

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Endpoint for normalized test results (normalization happens in client for extensibility)
	http.HandleFunc("/test-results", server.handleTestResults)

	// Endpoint for GitHub issue metadata
	http.HandleFunc("/api/issues/", server.handleGetIssue)

	// Endpoints for test authors and history
	http.HandleFunc("/api/tests/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasSuffix(path, "/authors") {
			server.handleGetTestAuthors(w, r)
		} else if strings.HasSuffix(path, "/history") {
			server.handleGetTestHistory(w, r)
		} else {
			http.Error(w, "Invalid endpoint. Use /api/tests/:test_name/authors or /api/tests/:test_name/history", http.StatusNotFound)
		}
	})

	// Endpoint for file history
	http.HandleFunc("/api/files/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasSuffix(path, "/history") {
			server.handleGetFileHistory(w, r)
		} else {
			http.Error(w, "Invalid endpoint. Use /api/files/:file_path/history", http.StatusNotFound)
		}
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server starting on :%s\n", port)
	fmt.Printf("Database: %s\n", dbPath)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
