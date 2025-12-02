package main

import "time"

// NormalizedTestRun represents the normalized test result schema
// Aligned with test-streaming-agent.md schema
type NormalizedTestRun struct {
	ID            string    `json:"id"`
	Project       string    `json:"project"`
	TestSuite     string    `json:"test_suite"`
	TestType      string    `json:"test_type"` // "unit", "integration", "load", "browser"
	Tool          string    `json:"tool"`      // "go", "java", "jest", "k6", "k6-browser"
	Status        string    `json:"status"`    // "passed", "failed", "skipped"
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
	Duration      int64     `json:"duration_ms"`
	Tests         []Test    `json:"tests"`
	GitHubIssueID string    `json:"github_issue_id,omitempty"`
	PipelineRunID string    `json:"pipeline_run_id,omitempty"`
}

// Test represents an individual test case result
type Test struct {
	Name     string `json:"name"`
	Status   string `json:"status"`
	Duration int64  `json:"duration_ms"`
	Error    string `json:"error,omitempty"`
}
