package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func NewDB(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}
	if err := db.initSchema(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return db, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS test_runs (
		id TEXT PRIMARY KEY,
		project TEXT NOT NULL,
		test_suite TEXT NOT NULL,
		test_type TEXT NOT NULL,
		tool TEXT NOT NULL,
		status TEXT NOT NULL,
		start_time TIMESTAMP NOT NULL,
		end_time TIMESTAMP NOT NULL,
		duration_ms INTEGER NOT NULL,
		github_issue_id TEXT,
		pipeline_run_id TEXT,
		os TEXT,
		os_version TEXT,
		arch TEXT,
		chrome_version TEXT,
		github_actions_version TEXT,
		github_repository TEXT,
		git_branch TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS test_results (
		id TEXT PRIMARY KEY,
		test_run_id TEXT NOT NULL REFERENCES test_runs(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		status TEXT NOT NULL,
		duration_ms INTEGER,
		error TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS github_issues (
		id TEXT PRIMARY KEY,  -- Issue number (e.g., "123")
		repository TEXT NOT NULL,  -- "owner/repo"
		title TEXT,
		state TEXT,  -- "open", "closed"
		labels TEXT,  -- JSON array of label names
		url TEXT,  -- GitHub issue URL
		updated_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_test_runs_project ON test_runs(project);
	CREATE INDEX IF NOT EXISTS idx_test_runs_github_issue ON test_runs(github_issue_id);
	CREATE INDEX IF NOT EXISTS idx_test_runs_created_at ON test_runs(created_at);
	CREATE INDEX IF NOT EXISTS idx_test_results_test_run_id ON test_results(test_run_id);
	CREATE INDEX IF NOT EXISTS idx_github_issues_repository ON github_issues(repository);
	`

	if _, err := db.conn.Exec(schema); err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	// Migrate existing databases to add environment columns
	if err := db.migrateEnvironmentColumns(); err != nil {
		return fmt.Errorf("failed to migrate environment columns: %w", err)
	}

	log.Println("Database schema initialized")
	return nil
}

// SaveOrUpdateIssueMetadata saves or updates GitHub issue metadata
func (db *DB) SaveOrUpdateIssueMetadata(issueID, repository, title, state string, labels []string, url string) error {
	// Convert labels to JSON
	labelsJSON, err := json.Marshal(labels)
	if err != nil {
		return fmt.Errorf("failed to marshal labels: %w", err)
	}

	// Use INSERT OR REPLACE to handle both new and existing issues
	_, err = db.conn.Exec(`
		INSERT OR REPLACE INTO github_issues (id, repository, title, state, labels, url, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, issueID, repository, title, state, string(labelsJSON), url)
	if err != nil {
		return fmt.Errorf("failed to save issue metadata: %w", err)
	}

	return nil
}

// GetIssueMetadata retrieves GitHub issue metadata by issue ID
func (db *DB) GetIssueMetadata(issueID string) (*IssueMetadata, error) {
	var metadata IssueMetadata
	var labelsJSON string

	err := db.conn.QueryRow(`
		SELECT id, repository, title, state, labels, url, updated_at, created_at
		FROM github_issues
		WHERE id = ?
	`, issueID).Scan(
		&metadata.ID,
		&metadata.Repository,
		&metadata.Title,
		&metadata.State,
		&labelsJSON,
		&metadata.URL,
		&metadata.UpdatedAt,
		&metadata.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil // Issue not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query issue metadata: %w", err)
	}

	// Parse labels JSON
	if err := json.Unmarshal([]byte(labelsJSON), &metadata.Labels); err != nil {
		// If labels can't be parsed, set empty slice
		metadata.Labels = []string{}
	}

	return &metadata, nil
}

// IsIssueMetadataStale checks if issue metadata is stale (> 10 minutes old)
func (db *DB) IsIssueMetadataStale(issueID string) (bool, error) {
	var updatedAt sql.NullTime
	err := db.conn.QueryRow(`
		SELECT updated_at FROM github_issues WHERE id = ?
	`, issueID).Scan(&updatedAt)
	if err == sql.ErrNoRows {
		return true, nil // Issue not found, consider it stale
	}
	if err != nil {
		return false, fmt.Errorf("failed to query issue metadata: %w", err)
	}

	if !updatedAt.Valid {
		return true, nil // No update time, consider stale
	}

	// Check if updated more than 10 minutes ago
	staleThreshold := 10 * time.Minute
	return time.Since(updatedAt.Time) > staleThreshold, nil
}

// migrateEnvironmentColumns adds environment metadata columns to existing databases
func (db *DB) migrateEnvironmentColumns() error {
	// SQLite doesn't support adding multiple columns in one ALTER TABLE
	// We need to add them one by one, but only if they don't exist
	columns := []string{"os", "os_version", "arch", "chrome_version", "github_actions_version", "github_repository", "git_branch"}
	for _, col := range columns {
		// Check if column exists
		var exists int
		checkQuery := fmt.Sprintf("SELECT COUNT(*) FROM pragma_table_info('test_runs') WHERE name = '%s'", col)
		if err := db.conn.QueryRow(checkQuery).Scan(&exists); err == nil && exists == 0 {
			// Column doesn't exist, add it
			alterQuery := fmt.Sprintf("ALTER TABLE test_runs ADD COLUMN %s TEXT", col)
			if _, err := db.conn.Exec(alterQuery); err != nil {
				// Ignore "duplicate column" errors (column might have been added concurrently)
				if !strings.Contains(err.Error(), "duplicate column") {
					log.Printf("Warning: Failed to add column %s: %v", col, err)
				}
			}
		}
	}

	return nil
}

func (db *DB) SaveTestRun(run *NormalizedTestRun) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Extract environment info
	var os, osVersion, arch, chromeVersion, githubActionsVersion, githubRepository, gitBranch string
	if run.Environment != nil {
		os = run.Environment.OS
		osVersion = run.Environment.OSVersion
		arch = run.Environment.Arch
		chromeVersion = run.Environment.ChromeVersion
		githubActionsVersion = run.Environment.GitHubActionsVersion
		githubRepository = run.Environment.GitHubRepository
		gitBranch = run.Environment.GitBranch
	}

	// Insert test run
	_, err = tx.Exec(`
		INSERT INTO test_runs (id, project, test_suite, test_type, tool, status, start_time, end_time, duration_ms, github_issue_id, pipeline_run_id, os, os_version, arch, chrome_version, github_actions_version, github_repository, git_branch)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, run.ID, run.Project, run.TestSuite, run.TestType, run.Tool, run.Status,
		run.StartTime, run.EndTime, run.Duration, run.GitHubIssueID, run.PipelineRunID,
		os, osVersion, arch, chromeVersion, githubActionsVersion, githubRepository, gitBranch)
	if err != nil {
		return fmt.Errorf("failed to insert test run: %w", err)
	}

	// Insert individual test results
	for i, test := range run.Tests {
		testID := fmt.Sprintf("%s-test-%d", run.ID, i)
		_, err = tx.Exec(`
			INSERT INTO test_results (id, test_run_id, name, status, duration_ms, error)
			VALUES (?, ?, ?, ?, ?, ?)
		`, testID, run.ID, test.Name, test.Status, test.Duration, test.Error)
		if err != nil {
			return fmt.Errorf("failed to insert test result: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
