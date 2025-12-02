package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func setupTestDB(t *testing.T) *DB {
	dbPath := "test_" + t.Name() + ".db"
	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
		os.Remove(dbPath)
	})
	return db
}

func TestHandleTestResults(t *testing.T) {
	db := setupTestDB(t)
	server := NewServer(db)

	run := NormalizedTestRun{
		Project:   "test-project",
		TestSuite: "example",
		TestType:  "unit",
		Tool:      "go",
		Status:    "passed",
		StartTime: time.Now().Add(-time.Second),
		EndTime:   time.Now(),
		Duration:  1000,
		Tests: []Test{
			{Name: "TestExample", Status: "passed", Duration: 1000},
		},
	}

	jsonData, _ := json.Marshal(run)
	req := httptest.NewRequest(http.MethodPost, "/test-results", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.handleTestResults(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", w.Code)
	}

	var resp NormalizedTestRun
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if resp.ID == "" {
		t.Error("Expected ID to be generated")
	}
	if resp.TestSuite != "example" {
		t.Errorf("Expected test_suite 'example', got '%s'", resp.TestSuite)
	}
}

func TestHandleTestResultsMethodNotAllowed(t *testing.T) {
	db := setupTestDB(t)
	server := NewServer(db)

	req := httptest.NewRequest(http.MethodGet, "/test-results", nil)
	w := httptest.NewRecorder()

	server.handleTestResults(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

func TestHandleTestResultsInvalidJSON(t *testing.T) {
	db := setupTestDB(t)
	server := NewServer(db)

	req := httptest.NewRequest(http.MethodPost, "/test-results", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.handleTestResults(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandleTestResultsMissingRequiredFields(t *testing.T) {
	db := setupTestDB(t)
	server := NewServer(db)

	run := NormalizedTestRun{
		Project: "test-project",
		// Missing test_suite, tool, status
	}

	jsonData, _ := json.Marshal(run)
	req := httptest.NewRequest(http.MethodPost, "/test-results", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.handleTestResults(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandleTestResultsWithDefaults(t *testing.T) {
	db := setupTestDB(t)
	server := NewServer(db)

	run := NormalizedTestRun{
		TestSuite: "example",
		Tool:      "go",
		Status:    "passed",
		// Missing project, test_type - should get defaults
	}

	jsonData, _ := json.Marshal(run)
	req := httptest.NewRequest(http.MethodPost, "/test-results", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.handleTestResults(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", w.Code)
	}

	var resp NormalizedTestRun
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if resp.Project != "default" {
		t.Errorf("Expected project 'default', got '%s'", resp.Project)
	}
	if resp.TestType != "unit" {
		t.Errorf("Expected test_type 'unit', got '%s'", resp.TestType)
	}
}

func TestHandleTestResultsWithMultipleTests(t *testing.T) {
	db := setupTestDB(t)
	server := NewServer(db)

	run := NormalizedTestRun{
		Project:   "test-project",
		TestSuite: "example",
		TestType:  "unit",
		Tool:      "go",
		Status:    "failed",
		StartTime: time.Now().Add(-2 * time.Second),
		EndTime:   time.Now(),
		Duration:  2000,
		Tests: []Test{
			{Name: "TestPass", Status: "passed", Duration: 500},
			{Name: "TestFail", Status: "failed", Duration: 1500, Error: "assertion failed"},
		},
	}

	jsonData, _ := json.Marshal(run)
	req := httptest.NewRequest(http.MethodPost, "/test-results", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.handleTestResults(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", w.Code)
	}

	var resp NormalizedTestRun
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if len(resp.Tests) != 2 {
		t.Errorf("Expected 2 tests, got %d", len(resp.Tests))
	}
}
