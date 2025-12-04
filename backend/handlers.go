package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Server struct {
	db           *DB
	githubClient *GitHubClient
}

func NewServer(db *DB) *Server {
	return &Server{
		db:           db,
		githubClient: NewGitHubClient(),
	}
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

	// Fetch issue metadata if issue ID is present
	if run.GitHubIssueID != "" {
		go s.fetchAndStoreIssueMetadata(run.GitHubIssueID, run.Environment)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(run)
}

// fetchAndStoreIssueMetadata fetches issue metadata from GitHub API and stores it
// This runs asynchronously to avoid blocking the test result save
func (s *Server) fetchAndStoreIssueMetadata(issueID string, env *EnvironmentInfo) {
	// Get repository from environment or default
	repository := os.Getenv("GITHUB_REPOSITORY")
	if repository == "" && env != nil && env.GitHubRepository != "" {
		repository = env.GitHubRepository
	}
	if repository == "" {
		log.Printf("Warning: Cannot fetch issue metadata for #%s: GITHUB_REPOSITORY not set", issueID)
		return
	}

	// Parse repository
	owner, repo, err := ParseRepository(repository)
	if err != nil {
		log.Printf("Warning: Failed to parse repository '%s': %v", repository, err)
		return
	}

	// Check if metadata exists and is fresh
	isStale, err := s.db.IsIssueMetadataStale(issueID)
	if err != nil {
		log.Printf("Warning: Failed to check issue metadata staleness: %v", err)
		// Continue to fetch anyway
		isStale = true
	}

	// If metadata exists and is fresh, skip fetching
	if !isStale {
		log.Printf("Issue #%s metadata is fresh, skipping fetch", issueID)
		return
	}

	// Fetch from GitHub API
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	issue, err := s.githubClient.GetIssue(ctx, owner, repo, issueID)
	if err != nil {
		log.Printf("Warning: Failed to fetch issue #%s metadata: %v", issueID, err)
		return
	}

	// Extract label names
	labelNames := make([]string, len(issue.Labels))
	for i, label := range issue.Labels {
		labelNames[i] = label.Name
	}

	// Store in database
	if err := s.db.SaveOrUpdateIssueMetadata(
		issueID,
		repository,
		issue.Title,
		issue.State,
		labelNames,
		issue.URL,
	); err != nil {
		log.Printf("Warning: Failed to save issue #%s metadata: %v", issueID, err)
		return
	}

	log.Printf("Successfully fetched and stored metadata for issue #%s", issueID)
}

// handleGetIssue handles GET /api/issues/:issue_id
func (s *Server) handleGetIssue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract issue ID from path
	path := strings.TrimPrefix(r.URL.Path, "/api/issues/")
	if path == "" || path == r.URL.Path {
		http.Error(w, "Issue ID is required", http.StatusBadRequest)
		return
	}

	issueID := path

	// Get metadata from database
	metadata, err := s.db.GetIssueMetadata(issueID)
	if err != nil {
		log.Printf("Error querying issue metadata: %v", err)
		http.Error(w, fmt.Sprintf("Failed to query issue metadata: %v", err), http.StatusInternalServerError)
		return
	}

	if metadata == nil {
		http.Error(w, fmt.Sprintf("Issue #%s not found", issueID), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metadata)
}
