package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// JestTestResult represents Jest JSON output structure
type JestTestResult struct {
	NumFailedTests            int             `json:"numFailedTests"`
	NumFailedTestSuites       int             `json:"numFailedTestSuites"`
	NumPassedTests            int             `json:"numPassedTests"`
	NumPassedTestSuites       int             `json:"numPassedTestSuites"`
	NumPendingTests           int             `json:"numPendingTests"`
	NumPendingTestSuites      int             `json:"numPendingTestSuites"`
	NumRuntimeErrorTestSuites int             `json:"numRuntimeErrorTestSuites"`
	NumTodoTests              int             `json:"numTodoTests"`
	NumTotalTests             int             `json:"numTotalTests"`
	NumTotalTestSuites        int             `json:"numTotalTestSuites"`
	StartTime                 int64           `json:"startTime"`
	Success                   bool            `json:"success"`
	TestResults               []JestTestSuite `json:"testResults"`
	WasInterrupted            bool            `json:"wasInterrupted"`
}

// JestTestSuite represents a test suite in Jest output
type JestTestSuite struct {
	AssertionResults []JestAssertionResult `json:"assertionResults"`
	EndTime          int64                 `json:"endTime"`
	Message          string                `json:"message"`
	Name             string                `json:"name"`
	StartTime        int64                 `json:"startTime"`
	Status           string                `json:"status"`
	Summary          string                `json:"summary"`
}

// JestAssertionResult represents an individual test assertion
type JestAssertionResult struct {
	AncestorTitles  []string `json:"ancestorTitles"`
	Duration        int      `json:"duration"`
	FailureMessages []string `json:"failureMessages"`
	FullName        string   `json:"fullName"`
	Location        *string  `json:"location"`
	Status          string   `json:"status"`
	Title           string   `json:"title"`
}

// ReadJestJSON reads Jest JSON output from a file
func ReadJestJSON(filePath string) (*JestTestResult, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read Jest JSON file: %w", err)
	}

	var result JestTestResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse Jest JSON: %w", err)
	}

	return &result, nil
}

// extractTestSuiteFromJest extracts test suite name from Jest test file path
// e.g., "/path/to/html-page.test.js" -> "html-page"
func extractTestSuiteFromJest(filePath string) string {
	baseName := filepath.Base(filePath)
	// Remove extension
	ext := filepath.Ext(baseName)
	if ext != "" {
		baseName = strings.TrimSuffix(baseName, ext)
	}
	// Remove .test suffix if present
	baseName = strings.TrimSuffix(baseName, ".test")
	return baseName
}
