package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// NormalizeJestResults normalizes Jest JSON output into NormalizedTestRun
func NormalizeJestResults(jestResult *JestTestResult, project string, testType string, githubIssueID string, pipelineRunID string) (*NormalizedTestRun, error) {
	if jestResult == nil {
		return nil, fmt.Errorf("jest result is nil")
	}

	if len(jestResult.TestResults) == 0 {
		return nil, fmt.Errorf("no test results found in Jest output")
	}

	// Extract test suite from first test result file name
	testSuite := extractTestSuiteFromJest(jestResult.TestResults[0].Name)

	// Convert timestamps
	startTime := time.Unix(0, jestResult.StartTime*int64(time.Millisecond))

	// Find end time from last test result
	var endTime time.Time
	if len(jestResult.TestResults) > 0 {
		lastResult := jestResult.TestResults[len(jestResult.TestResults)-1]
		endTime = time.Unix(0, lastResult.EndTime*int64(time.Millisecond))
	} else {
		endTime = startTime
	}

	// Process individual tests from all test suites
	var tests []Test
	for _, suite := range jestResult.TestResults {
		// Extract file path from suite name (Jest test file path)
		suiteFilePath := extractFilePathFromJestSuite(suite.Name)

		for _, assertion := range suite.AssertionResults {
			test := Test{
				Name:     assertion.FullName,
				Status:   mapJestStatus(assertion.Status),
				Duration: int64(assertion.Duration),
			}

			// Extract file path from Location field if available, otherwise use suite path
			if assertion.Location != nil && *assertion.Location != "" {
				test.FilePath = extractFilePathFromJestLocation(*assertion.Location)
			} else {
				test.FilePath = suiteFilePath
			}

			// Collect error messages if test failed
			if assertion.Status == "failed" && len(assertion.FailureMessages) > 0 {
				test.Error = strings.Join(assertion.FailureMessages, "\n")
			}

			tests = append(tests, test)
		}
	}

	// Determine overall status
	status := "passed"
	if !jestResult.Success {
		status = "failed"
	} else if jestResult.NumTotalTests == 0 {
		status = "skipped"
	}

	// Calculate duration
	duration := endTime.Sub(startTime).Milliseconds()

	// Set defaults
	if project == "" {
		project = "default"
	}
	if testType == "" {
		testType = "unit"
	}

	normalized := &NormalizedTestRun{
		ID:            uuid.New().String(),
		Project:       project,
		TestSuite:     testSuite,
		TestType:      testType,
		Tool:          "jest",
		Status:        status,
		StartTime:     startTime,
		EndTime:       endTime,
		Duration:      duration,
		Tests:         tests,
		GitHubIssueID: githubIssueID,
		PipelineRunID: pipelineRunID,
		Environment:   CaptureEnvironmentInfo(testType, "jest"),
	}

	return normalized, nil
}

// mapJestStatus maps Jest test status to normalized status
func mapJestStatus(jestStatus string) string {
	switch jestStatus {
	case "passed":
		return "passed"
	case "failed":
		return "failed"
	case "pending":
		return "skipped"
	default:
		return "unknown"
	}
}

// extractFilePathFromJestSuite extracts file path from Jest suite name
// Jest suite name is typically the full file path
func extractFilePathFromJestSuite(suiteName string) string {
	if suiteName == "" {
		return ""
	}
	// Jest suite name is typically an absolute path, convert to relative
	// Remove common prefixes and normalize
	return normalizeFilePath(suiteName)
}

// extractFilePathFromJestLocation extracts file path from Jest Location field
// Location format: "file:///path/to/file.js:10:5" or "/path/to/file.js:10:5"
func extractFilePathFromJestLocation(location string) string {
	if location == "" {
		return ""
	}
	// Remove line/column info (everything after :)
	parts := strings.Split(location, ":")
	if len(parts) > 0 {
		filePath := parts[0]
		// Remove file:// prefix if present
		filePath = strings.TrimPrefix(filePath, "file://")
		return normalizeFilePath(filePath)
	}
	return normalizeFilePath(location)
}

// normalizeFilePath normalizes a file path to be relative to repo root
// Removes absolute path prefixes and common workspace patterns
func normalizeFilePath(filePath string) string {
	if filePath == "" {
		return ""
	}
	// Remove leading slashes and file:// prefixes
	filePath = strings.TrimPrefix(filePath, "file://")
	filePath = strings.TrimPrefix(filePath, "/")

	// Try to extract relative path from common patterns
	// Look for patterns like "mock-project/", "src/", "tests/", etc.
	parts := strings.Split(filePath, "/")
	for i, part := range parts {
		if part == "mock-project" || part == "src" || part == "tests" {
			// Return path starting from this point
			return strings.Join(parts[i:], "/")
		}
	}

	// Fallback: return as-is
	return filePath
}
