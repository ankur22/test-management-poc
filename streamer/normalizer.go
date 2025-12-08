package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// NormalizeGoTestResults normalizes Go test events into NormalizedTestRun
func NormalizeGoTestResults(events []GoTestEvent, project string, testType string, githubIssueID string, pipelineRunID string) (*NormalizedTestRun, error) {
	if len(events) == 0 {
		return nil, fmt.Errorf("no test events found")
	}

	// Find package name from events
	var packageName string
	for _, event := range events {
		if event.Package != "" {
			packageName = event.Package
			break
		}
	}

	if packageName == "" {
		return nil, fmt.Errorf("no package name found in test output")
	}

	// Extract test suite from package path (last component)
	testSuite := extractTestSuite(packageName)

	// Find start and end times
	var startTime, endTime time.Time
	for _, event := range events {
		if event.Action == "start" && startTime.IsZero() {
			startTime = event.Time
		}
		if !event.Time.IsZero() {
			if endTime.IsZero() || event.Time.After(endTime) {
				endTime = event.Time
			}
		}
	}

	if startTime.IsZero() {
		startTime = events[0].Time
	}
	if endTime.IsZero() {
		endTime = events[len(events)-1].Time
	}

	// Process individual tests with package name for file path extraction
	tests := processTests(events, packageName)

	// Determine overall status
	status := determineOverallStatus(tests)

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
		Tool:          "go",
		Status:        status,
		StartTime:     startTime,
		EndTime:       endTime,
		Duration:      duration,
		Tests:         tests,
		GitHubIssueID: githubIssueID,
		PipelineRunID: pipelineRunID,
		Environment:   CaptureEnvironmentInfo(testType, "go"),
	}

	return normalized, nil
}

// extractTestSuite extracts the test suite name from package path
// e.g., "github.com/example/package" -> "package"
func extractTestSuite(packagePath string) string {
	parts := strings.Split(packagePath, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return packagePath
}

// processTests processes test events and returns normalized test results
func processTests(events []GoTestEvent, packageName string) []Test {
	testMap := make(map[string]*Test)
	var testOrder []string

	// Extract file path from package name
	// For Go tests, package path like "github.com/example/package" maps to directory
	// Test files are typically *_test.go in that directory
	// We'll use the package path as the file path (relative to repo root)
	filePath := extractFilePathFromPackage(packageName)

	for _, event := range events {
		if event.Test == "" {
			continue
		}

		testName := event.Test
		if _, exists := testMap[testName]; !exists {
			testMap[testName] = &Test{
				Name:     testName,
				Status:   "unknown",
				Duration: 0,
				FilePath: filePath, // Set file path for all tests in this package
			}
			testOrder = append(testOrder, testName)
		}

		test := testMap[testName]

		switch event.Action {
		case "run":
			// Test started, duration will be set when test completes
			if test.Duration == 0 {
				test.Duration = 0
			}
		case "pass":
			test.Status = "passed"
			if event.Elapsed > 0 {
				test.Duration = int64(event.Elapsed * 1000) // Convert to milliseconds
			}
		case "fail":
			test.Status = "failed"
			if event.Elapsed > 0 {
				test.Duration = int64(event.Elapsed * 1000)
			}
			// Collect error output
			test.Error = collectTestError(events, testName)
		case "skip":
			test.Status = "skipped"
			if event.Elapsed > 0 {
				test.Duration = int64(event.Elapsed * 1000)
			}
		}
	}

	// Convert map to slice maintaining order
	result := make([]Test, 0, len(testOrder))
	for _, name := range testOrder {
		test := testMap[name]
		// If status is still unknown, mark as failed (test didn't complete)
		if test.Status == "unknown" {
			test.Status = "failed"
			test.Error = "test did not complete"
		}
		result = append(result, *test)
	}

	return result
}

// extractFilePathFromPackage extracts file path from Go package path
// e.g., "github.com/example/package" -> "package" (relative path)
// For Go tests, we use the package directory as the file path
// since individual test files (*_test.go) aren't distinguishable in go test -json output
func extractFilePathFromPackage(packagePath string) string {
	if packagePath == "" {
		return ""
	}
	// Convert package path to relative file path
	// Remove common prefixes like "github.com/", "golang.org/", etc.
	parts := strings.Split(packagePath, "/")
	if len(parts) >= 3 {
		// Skip domain parts (e.g., "github.com", "owner")
		// Return path starting from project root
		return strings.Join(parts[2:], "/")
	}
	// Fallback: return as-is if path is short
	return packagePath
}

// collectTestError collects error output for a failed test
func collectTestError(events []GoTestEvent, testName string) string {
	var errorLines []string
	inTest := false

	for _, event := range events {
		if event.Test == testName {
			if event.Action == "run" {
				inTest = true
			}
			if event.Action == "fail" || event.Action == "pass" || event.Action == "skip" {
				inTest = false
			}
		}

		if inTest && event.Action == "output" {
			output := strings.TrimSpace(event.Output)
			// Collect error-like output (contains "FAIL", "Error", etc.)
			if strings.Contains(output, "FAIL") ||
				strings.Contains(output, "Error") ||
				strings.Contains(output, "error:") ||
				strings.HasPrefix(output, "--- FAIL:") {
				errorLines = append(errorLines, output)
			}
		}
	}

	if len(errorLines) > 0 {
		return strings.Join(errorLines, "\n")
	}
	return "test failed"
}

// determineOverallStatus determines the overall test run status
func determineOverallStatus(tests []Test) string {
	if len(tests) == 0 {
		return "failed"
	}

	hasFailed := false
	hasPassed := false

	for _, test := range tests {
		switch test.Status {
		case "failed":
			hasFailed = true
		case "passed":
			hasPassed = true
		}
	}

	if hasFailed {
		return "failed"
	}
	if hasPassed {
		return "passed"
	}
	return "skipped"
}
