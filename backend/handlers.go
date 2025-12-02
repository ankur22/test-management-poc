package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type Server struct {
	db *DB
}

func NewServer(db *DB) *Server {
	return &Server{db: db}
}

// handleTestResults handles normalized test results
// Normalization happens in the client for extensibility (allows different normalization strategies)
func (s *Server) handleTestResults(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var run NormalizedTestRun
	if err := json.NewDecoder(r.Body).Decode(&run); err != nil {
		http.Error(w, fmt.Sprintf("Invalid JSON: %v", err), http.StatusBadRequest)
		return
	}

	// Validate required fields
	if run.TestSuite == "" {
		http.Error(w, "test_suite is required", http.StatusBadRequest)
		return
	}
	if run.Tool == "" {
		http.Error(w, "tool is required", http.StatusBadRequest)
		return
	}
	if run.Status == "" {
		http.Error(w, "status is required", http.StatusBadRequest)
		return
	}

	// Generate ID if not provided
	if run.ID == "" {
		run.ID = uuid.New().String()
	}

	// Set defaults
	if run.Project == "" {
		run.Project = "default"
	}
	if run.TestType == "" {
		run.TestType = "unit"
	}
	if run.StartTime.IsZero() {
		run.StartTime = time.Now()
	}
	if run.EndTime.IsZero() {
		run.EndTime = time.Now()
	}
	if run.Duration == 0 && !run.StartTime.IsZero() && !run.EndTime.IsZero() {
		run.Duration = run.EndTime.Sub(run.StartTime).Milliseconds()
	}

	// Save to database
	if err := s.db.SaveTestRun(&run); err != nil {
		log.Printf("Error saving test run: %v", err)
		http.Error(w, fmt.Sprintf("Failed to save test run: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(run)
}
