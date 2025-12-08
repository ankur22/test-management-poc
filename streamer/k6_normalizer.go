package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// NormalizeK6Results normalizes k6 JSON output into NormalizedTestRun
func NormalizeK6Results(k6Summary *K6Summary, project string, testType string, tool string, githubIssueID string, pipelineRunID string) (*NormalizedTestRun, error) {
	if k6Summary == nil {
		return nil, fmt.Errorf("k6 summary is nil")
	}

	// Extract custom metrics from results.metrics array
	testSuite := extractK6TestSuite(k6Summary.Results.Metrics)
	testName := extractK6TestName(k6Summary.Results.Metrics)
	detectedTestType := extractK6TestType(k6Summary.Results.Metrics)
	startTime := extractK6StartTime(k6Summary.Results.Metrics)
	endTime := extractK6EndTime(k6Summary.Results.Metrics)
	passMetric := findK6Metric(k6Summary.Results.Metrics, "pass")
	failMetric := findK6Metric(k6Summary.Results.Metrics, "fail")

	// Use detected test type if not provided
	if testType == "" {
		testType = detectedTestType
	}
	if testType == "" {
		testType = "load" // Default fallback
	}

	// Determine overall status
	status := determineK6Status(passMetric, failMetric, k6Summary.Results.Checks)

	// Calculate duration
	var duration int64
	if !startTime.IsZero() && !endTime.IsZero() {
		duration = endTime.Sub(startTime).Milliseconds()
	} else if k6Summary.Config.Duration > 0 {
		// Fallback to config duration (in seconds, convert to milliseconds)
		duration = int64(k6Summary.Config.Duration * 1000)
	}

	// Fallback start/end times if not found in metrics
	if startTime.IsZero() {
		if k6Summary.Metadata.GeneratedAt != "" {
			if parsed, err := time.Parse(time.RFC3339, k6Summary.Metadata.GeneratedAt); err == nil {
				startTime = parsed.Add(-time.Duration(duration) * time.Millisecond)
			}
		}
		if startTime.IsZero() {
			startTime = time.Now().Add(-time.Duration(duration) * time.Millisecond)
		}
	}
	if endTime.IsZero() {
		endTime = startTime.Add(time.Duration(duration) * time.Millisecond)
	}

	// Extract file path from k6 script path
	filePath := extractFilePathFromK6Script(k6Summary.Config.Script)

	// Create individual test from overall status
	tests := []Test{
		{
			Name:     testName,
			Status:   status,
			Duration: duration,
			FilePath: filePath,
		},
	}

	// Add error message if failed
	if status == "failed" {
		tests[0].Error = "k6 test failed"
	}

	// Set defaults
	if project == "" {
		project = "default"
	}

	// Determine tool name (k6 vs k6-browser)
	toolName := tool
	if toolName == "" {
		toolName = "k6"
		if testType == "browser" {
			toolName = "k6-browser"
		}
	}

	normalized := &NormalizedTestRun{
		ID:            uuid.New().String(),
		Project:       project,
		TestSuite:     testSuite,
		TestType:      testType,
		Tool:          toolName,
		Status:        status,
		StartTime:     startTime,
		EndTime:       endTime,
		Duration:      duration,
		Tests:         tests,
		GitHubIssueID: githubIssueID,
		PipelineRunID: pipelineRunID,
		Environment:   CaptureEnvironmentInfo(testType, toolName),
	}

	return normalized, nil
}

// extractK6TestSuite extracts test suite name from metrics array
func extractK6TestSuite(metrics []K6Metric) string {
	for _, metric := range metrics {
		if strings.HasPrefix(metric.Name, "testsuite_name_") {
			return strings.TrimPrefix(metric.Name, "testsuite_name_")
		}
	}
	return "k6_test"
}

// extractK6TestName extracts test name from metrics array
func extractK6TestName(metrics []K6Metric) string {
	for _, metric := range metrics {
		if strings.HasPrefix(metric.Name, "testname_") {
			return strings.TrimPrefix(metric.Name, "testname_")
		}
	}
	return "k6_test"
}

// extractK6TestType extracts test type from metrics array
func extractK6TestType(metrics []K6Metric) string {
	for _, metric := range metrics {
		if strings.HasPrefix(metric.Name, "testtype_") {
			testType := strings.TrimPrefix(metric.Name, "testtype_")
			// Map common values
			if testType == "frontend" {
				return "browser"
			}
			return testType
		}
	}
	return ""
}

// extractK6StartTime extracts start time from metrics array
func extractK6StartTime(metrics []K6Metric) time.Time {
	for _, metric := range metrics {
		if metric.Name == "start_time" {
			if values, ok := metric.Values.(map[string]interface{}); ok {
				if value, ok := values["value"].(float64); ok {
					return time.Unix(0, int64(value)*int64(time.Millisecond))
				}
			}
		}
	}
	return time.Time{}
}

// extractK6EndTime extracts end time from metrics array
func extractK6EndTime(metrics []K6Metric) time.Time {
	for _, metric := range metrics {
		if metric.Name == "end_time" {
			if values, ok := metric.Values.(map[string]interface{}); ok {
				if value, ok := values["value"].(float64); ok {
					return time.Unix(0, int64(value)*int64(time.Millisecond))
				}
			}
		}
	}
	return time.Time{}
}

// findK6Metric finds a metric by name in the metrics array
func findK6Metric(metrics []K6Metric, name string) *K6Metric {
	for i := range metrics {
		if metrics[i].Name == name {
			return &metrics[i]
		}
	}
	return nil
}

// determineK6Status determines overall test status from metrics
// For k6 browser and load tests, we rely on the pass gauge metric:
// - Only mark as "passed" if pass.value == 1 (100% sure it passed)
// - Otherwise mark as "failed" (no fallback to passed)
func determineK6Status(passMetric *K6Metric, failMetric *K6Metric, checks K6Checks) string {
	// Check pass metric - only mark as passed if value == 1
	if passMetric != nil {
		if values, ok := passMetric.Values.(map[string]interface{}); ok {
			if value, ok := values["value"].(float64); ok && value == 1 {
				return "passed"
			}
		}
	}

	// If pass metric doesn't exist or value != 1, mark as failed
	// This ensures we only mark tests as passed when we're 100% sure
	return "failed"
}

// extractTestSuiteFromK6Script extracts test suite name from script path (fallback)
func extractTestSuiteFromK6Script(scriptPath string) string {
	base := filepath.Base(scriptPath)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// extractFilePathFromK6Script extracts file path from k6 script content
// k6 stores the entire script content in config.script, with the file path in the first comment line
// Format: "// <path>\n// ... rest of script"
func extractFilePathFromK6Script(scriptContent string) string {
	if scriptContent == "" {
		return ""
	}

	// Trim any whitespace/newlines
	scriptContent = strings.TrimSpace(scriptContent)

	// Extract path from first comment line: "// mock-project/tests/k6/load/backend-load.js"
	lines := strings.SplitN(scriptContent, "\n", 2)
	if len(lines) > 0 {
		firstLine := strings.TrimSpace(lines[0])
		// Check if it's a comment line starting with "//"
		if strings.HasPrefix(firstLine, "//") {
			// Extract the path part (remove "// " prefix)
			path := strings.TrimPrefix(firstLine, "//")
			path = strings.TrimSpace(path)
			if path != "" {
				// Normalize the script path
				return normalizeFilePath(path)
			}
		}
	}

	// Fallback: if no comment found, return empty (shouldn't happen for k6 tests)
	return ""
}
