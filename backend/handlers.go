package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Server struct {
	db                *DB
	githubClient      *GitHubClient
	gitHistoryService *GitHistoryService
}

func NewServer(db *DB) *Server {
	githubClient := NewGitHubClient()
	gitHistoryService, err := NewGitHistoryService(githubClient)
	if err != nil {
		log.Printf("Warning: Failed to initialize git history service: %v. Author tracking will be disabled.", err)
		gitHistoryService = nil
	}

	return &Server{
		db:                db,
		githubClient:      githubClient,
		gitHistoryService: gitHistoryService,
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

	// Extract and store author/history information asynchronously
	if s.gitHistoryService != nil {
		go s.extractAndStoreAuthorHistory(&run)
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

// extractAndStoreAuthorHistory extracts git history for test files and stores author/history information
// This runs asynchronously to avoid blocking the test result save
func (s *Server) extractAndStoreAuthorHistory(run *NormalizedTestRun) {
	if s.gitHistoryService == nil {
		return
	}

	// Collect unique file paths from tests
	filePathMap := make(map[string]bool)
	for _, test := range run.Tests {
		if test.FilePath != "" {
			filePathMap[test.FilePath] = true
		}
	}

	// Process each unique file path
	for filePath := range filePathMap {
		// Get file history
		history, err := s.gitHistoryService.GetFileHistory(filePath)
		if err != nil {
			log.Printf("Warning: Failed to get git history for file %s: %v", filePath, err)
			continue
		}

		// Use authors from history if available (GetFileHistory already extracted them)
		// Otherwise, get authors separately
		var authors []Author
		if history != nil && len(history.Authors) > 0 {
			authors = history.Authors
		} else {
			// Get authors separately if not in history
			authorsPath := filePath
			if history != nil && history.FilePath != "" {
				authorsPath = history.FilePath
			}
			var err error
			authors, err = s.gitHistoryService.GetFileAuthors(authorsPath)
			if err != nil {
				log.Printf("Warning: Failed to get authors for file %s (using path %s): %v", filePath, authorsPath, err)
				continue
			}
		}

		// Save file history
		if history != nil {
			if err := s.db.SaveTestFileHistory(history); err != nil {
				log.Printf("Warning: Failed to save file history for %s: %v", filePath, err)
			}
		}

		// Use normalized path from history (or normalize the original path)
		normalizedPath := filePath
		if history != nil && history.FilePath != "" {
			normalizedPath = history.FilePath
		}

		// Save authors for each test in this file
		for _, test := range run.Tests {
			if test.FilePath == filePath {
				if err := s.db.SaveTestAuthors(test.Name, run.TestSuite, normalizedPath, authors, history); err != nil {
					log.Printf("Warning: Failed to save authors for test %s: %v", test.Name, err)
				}
			}
		}
	}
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

// handleGetTestAuthors handles GET /api/tests/:test_name/authors?test_suite=<suite>
func (s *Server) handleGetTestAuthors(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract test name from path
	path := strings.TrimPrefix(r.URL.Path, "/api/tests/")
	if path == "" || path == r.URL.Path {
		http.Error(w, "Test name is required", http.StatusBadRequest)
		return
	}

	// Remove /authors suffix if present
	testName := strings.TrimSuffix(path, "/authors")
	if testName == path {
		http.Error(w, "Invalid path format. Expected: /api/tests/:test_name/authors", http.StatusBadRequest)
		return
	}

	// URL decode the test name (in case it contains special characters)
	decodedTestName, err := url.QueryUnescape(testName)
	if err != nil {
		log.Printf("Warning: Failed to decode test name %s: %v", testName, err)
	} else {
		testName = decodedTestName
	}

	// Get test_suite from query parameter
	testSuite := r.URL.Query().Get("test_suite")
	if testSuite == "" {
		http.Error(w, "test_suite query parameter is required", http.StatusBadRequest)
		return
	}

	// Get authors from database
	authors, err := s.db.GetTestAuthors(testName, testSuite)
	if err != nil {
		log.Printf("Error querying test authors: %v", err)
		http.Error(w, fmt.Sprintf("Failed to query test authors: %v", err), http.StatusInternalServerError)
		return
	}

	// Get file path for the test
	filePath, err := s.db.GetTestFilePath(testName, testSuite)
	if err != nil {
		log.Printf("Warning: Failed to get file path for test %s: %v", testName, err)
	}

	// Build response
	response := map[string]interface{}{
		"test_name":  testName,
		"test_suite": testSuite,
		"file_path":  filePath,
		"authors":    authors,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleGetTestHistory handles GET /api/tests/:test_name/history?test_suite=<suite>
func (s *Server) handleGetTestHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract test name from path
	path := strings.TrimPrefix(r.URL.Path, "/api/tests/")
	if path == "" || path == r.URL.Path {
		http.Error(w, "Test name is required", http.StatusBadRequest)
		return
	}

	// Remove /history suffix if present
	testName := strings.TrimSuffix(path, "/history")
	if testName == path {
		http.Error(w, "Invalid path format. Expected: /api/tests/:test_name/history", http.StatusBadRequest)
		return
	}

	// URL decode the test name (in case it contains special characters)
	decodedTestName, err := url.QueryUnescape(testName)
	if err != nil {
		log.Printf("Warning: Failed to decode test name %s: %v", testName, err)
	} else {
		testName = decodedTestName
	}

	// Get test_suite from query parameter
	testSuite := r.URL.Query().Get("test_suite")
	if testSuite == "" {
		http.Error(w, "test_suite query parameter is required", http.StatusBadRequest)
		return
	}

	// Get file path for the test
	filePath, err := s.db.GetTestFilePath(testName, testSuite)
	if err != nil {
		log.Printf("Error querying test file path: %v", err)
		http.Error(w, fmt.Sprintf("Failed to query test file path: %v", err), http.StatusInternalServerError)
		return
	}

	if filePath == "" {
		http.Error(w, fmt.Sprintf("Test %s not found in suite %s", testName, testSuite), http.StatusNotFound)
		return
	}

	// Get file history
	history, err := s.db.GetTestFileHistory(filePath)
	if err != nil {
		log.Printf("Error querying file history: %v", err)
		http.Error(w, fmt.Sprintf("Failed to query file history: %v", err), http.StatusInternalServerError)
		return
	}

	if history == nil {
		// Return empty history if not found
		history = &FileHistory{
			FilePath:     filePath,
			CommitCount:  0,
			FirstSeen:    time.Time{},
			LastModified: time.Time{},
		}
	}

	// Build response
	response := map[string]interface{}{
		"test_name":       testName,
		"test_suite":      testSuite,
		"file_path":       history.FilePath,
		"first_seen":      history.FirstSeen,
		"last_modified":   history.LastModified,
		"commit_count":    history.CommitCount,
		"last_commit_sha": history.LastCommitSHA,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleGetFileHistory handles GET /api/files/:file_path/history
func (s *Server) handleGetFileHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract file path from URL
	path := strings.TrimPrefix(r.URL.Path, "/api/files/")
	if path == "" || path == r.URL.Path {
		http.Error(w, "File path is required", http.StatusBadRequest)
		return
	}

	// Remove /history suffix if present
	filePath := strings.TrimSuffix(path, "/history")
	if filePath == path {
		http.Error(w, "Invalid path format. Expected: /api/files/:file_path/history", http.StatusBadRequest)
		return
	}

	// URL decode the file path (in case it contains special characters like spaces, slashes, etc.)
	decodedPath, err := url.QueryUnescape(filePath)
	if err != nil {
		// If decoding fails, use the original path
		log.Printf("Warning: Failed to decode file path %s: %v", filePath, err)
	} else {
		filePath = decodedPath
	}

	// Get file history
	history, err := s.db.GetTestFileHistory(filePath)
	if err != nil {
		log.Printf("Error querying file history: %v", err)
		http.Error(w, fmt.Sprintf("Failed to query file history: %v", err), http.StatusInternalServerError)
		return
	}

	if history == nil {
		http.Error(w, fmt.Sprintf("File history not found for path: %s", filePath), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}
