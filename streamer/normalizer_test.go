package main

import (
	"testing"
	"time"
)

func TestNormalizeGoTestResults(t *testing.T) {
	events := []GoTestEvent{
		{Time: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC), Action: "start", Package: "github.com/example/package"},
		{Time: time.Date(2024, 1, 1, 10, 0, 1, 0, time.UTC), Action: "run", Package: "github.com/example/package", Test: "TestExample"},
		{Time: time.Date(2024, 1, 1, 10, 0, 2, 0, time.UTC), Action: "pass", Package: "github.com/example/package", Test: "TestExample", Elapsed: 1.0},
	}

	normalized, err := NormalizeGoTestResults(events, "test-project", "unit", "", "")
	if err != nil {
		t.Fatalf("Failed to normalize: %v", err)
	}

	if normalized.TestSuite != "package" {
		t.Errorf("Expected test_suite 'package', got '%s'", normalized.TestSuite)
	}

	if normalized.Project != "test-project" {
		t.Errorf("Expected project 'test-project', got '%s'", normalized.Project)
	}

	if normalized.Tool != "go" {
		t.Errorf("Expected tool 'go', got '%s'", normalized.Tool)
	}

	if normalized.Status != "passed" {
		t.Errorf("Expected status 'passed', got '%s'", normalized.Status)
	}

	if len(normalized.Tests) != 1 {
		t.Errorf("Expected 1 test, got %d", len(normalized.Tests))
	}

	if normalized.Tests[0].Name != "TestExample" {
		t.Errorf("Expected test name 'TestExample', got '%s'", normalized.Tests[0].Name)
	}
}

func TestNormalizeGoTestResultsWithFailures(t *testing.T) {
	events := []GoTestEvent{
		{Time: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC), Action: "start", Package: "github.com/example/package"},
		{Time: time.Date(2024, 1, 1, 10, 0, 1, 0, time.UTC), Action: "run", Package: "github.com/example/package", Test: "TestPass"},
		{Time: time.Date(2024, 1, 1, 10, 0, 1, 500000000, time.UTC), Action: "pass", Package: "github.com/example/package", Test: "TestPass", Elapsed: 0.5},
		{Time: time.Date(2024, 1, 1, 10, 0, 2, 0, time.UTC), Action: "run", Package: "github.com/example/package", Test: "TestFail"},
		{Time: time.Date(2024, 1, 1, 10, 0, 2, 500000000, time.UTC), Action: "output", Package: "github.com/example/package", Test: "TestFail", Output: "--- FAIL: TestFail\n"},
		{Time: time.Date(2024, 1, 1, 10, 0, 3, 0, time.UTC), Action: "fail", Package: "github.com/example/package", Test: "TestFail", Elapsed: 1.0},
	}

	normalized, err := NormalizeGoTestResults(events, "", "", "", "")
	if err != nil {
		t.Fatalf("Failed to normalize: %v", err)
	}

	if normalized.Status != "failed" {
		t.Errorf("Expected status 'failed', got '%s'", normalized.Status)
	}

	if len(normalized.Tests) != 2 {
		t.Errorf("Expected 2 tests, got %d", len(normalized.Tests))
	}

	// Find failed test
	var failedTest *Test
	for i := range normalized.Tests {
		if normalized.Tests[i].Name == "TestFail" {
			failedTest = &normalized.Tests[i]
			break
		}
	}

	if failedTest == nil {
		t.Fatal("Failed test not found")
	}

	if failedTest.Status != "failed" {
		t.Errorf("Expected test status 'failed', got '%s'", failedTest.Status)
	}
}

func TestExtractTestSuite(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"github.com/example/package", "package"},
		{"package", "package"},
		{"github.com/example/sub/package", "package"},
		{"", ""},
	}

	for _, tt := range tests {
		result := extractTestSuite(tt.input)
		if result != tt.expected {
			t.Errorf("extractTestSuite(%q) = %q, expected %q", tt.input, result, tt.expected)
		}
	}
}

func TestDetermineOverallStatus(t *testing.T) {
	tests := []struct {
		name     string
		tests    []Test
		expected string
	}{
		{
			name:     "all passed",
			tests:    []Test{{Status: "passed"}, {Status: "passed"}},
			expected: "passed",
		},
		{
			name:     "has failure",
			tests:    []Test{{Status: "passed"}, {Status: "failed"}},
			expected: "failed",
		},
		{
			name:     "all skipped",
			tests:    []Test{{Status: "skipped"}, {Status: "skipped"}},
			expected: "skipped",
		},
		{
			name:     "empty",
			tests:    []Test{},
			expected: "failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := determineOverallStatus(tt.tests)
			if result != tt.expected {
				t.Errorf("determineOverallStatus() = %q, expected %q", result, tt.expected)
			}
		})
	}
}
