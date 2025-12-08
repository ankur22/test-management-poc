package main

import "time"

// NormalizedTestRun represents the normalized test result schema
// Aligned with test-streaming-agent.md schema
type NormalizedTestRun struct {
	ID            string           `json:"id"`
	Project       string           `json:"project"`
	TestSuite     string           `json:"test_suite"`
	TestType      string           `json:"test_type"` // "unit", "integration", "load", "browser"
	Tool          string           `json:"tool"`      // "go", "java", "jest", "k6", "k6-browser"
	Status        string           `json:"status"`    // "passed", "failed", "skipped"
	StartTime     time.Time        `json:"start_time"`
	EndTime       time.Time        `json:"end_time"`
	Duration      int64            `json:"duration_ms"`
	Tests         []Test           `json:"tests"`
	GitHubIssueID string           `json:"github_issue_id,omitempty"`
	PipelineRunID string           `json:"pipeline_run_id,omitempty"`
	Environment   *EnvironmentInfo `json:"environment,omitempty"`
}

// EnvironmentInfo contains metadata about the test execution environment
type EnvironmentInfo struct {
	OS                   string `json:"os,omitempty"`                     // e.g., "linux", "darwin", "windows"
	OSVersion            string `json:"os_version,omitempty"`             // e.g., "Ubuntu 22.04", "macOS 14.0"
	Arch                 string `json:"arch,omitempty"`                   // e.g., "amd64", "arm64", "arm"
	ChromeVersion        string `json:"chrome_version,omitempty"`         // Chrome version for browser tests
	GitHubActionsVersion string `json:"github_actions_version,omitempty"` // GitHub Actions runner info
	GitHubRepository     string `json:"github_repository,omitempty"`      // GitHub repository (e.g., "owner/repo")
	GitBranch            string `json:"git_branch,omitempty"`             // Git branch name (e.g., "main", "feature/xyz")
}

// Test represents an individual test case result
type Test struct {
	Name     string `json:"name"`
	Status   string `json:"status"`
	Duration int64  `json:"duration_ms"`
	Error    string `json:"error,omitempty"`
	FilePath string `json:"file_path,omitempty"` // Path to test file (relative to repo root)
}

// IssueMetadata represents GitHub issue metadata stored in database
type IssueMetadata struct {
	ID         string    `json:"id"`
	Repository string    `json:"repository"`
	Title      string    `json:"title"`
	State      string    `json:"state"`
	Labels     []string  `json:"labels"`
	URL        string    `json:"url"`
	UpdatedAt  time.Time `json:"updated_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// Author represents a git author with GitHub information
type Author struct {
	Name         string `json:"name"`          // Git author name
	Email        string `json:"email"`         // Git author email
	GitHubHandle string `json:"github_handle"` // GitHub username (if found)
	GitHubURL    string `json:"github_url"`    // Link to GitHub profile
}

// FileHistory represents git history for a file
type FileHistory struct {
	FilePath      string    `json:"file_path"`
	FirstSeen     time.Time `json:"first_seen"`      // First commit date
	LastModified  time.Time `json:"last_modified"`   // Last commit date
	CommitCount   int       `json:"commit_count"`    // Number of commits
	Authors       []Author  `json:"authors"`         // List of authors
	LastCommitSHA string    `json:"last_commit_sha"` // SHA of last commit
}
