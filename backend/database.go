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
		file_path TEXT,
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

	CREATE TABLE IF NOT EXISTS test_authors (
		id TEXT PRIMARY KEY,
		test_name TEXT NOT NULL,
		test_suite TEXT NOT NULL,
		file_path TEXT,
		author_name TEXT NOT NULL,
		author_email TEXT NOT NULL,
		github_handle TEXT,
		github_url TEXT,
		first_seen_at TIMESTAMP,
		last_modified_at TIMESTAMP,
		commit_count INTEGER DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(test_name, test_suite, author_email)
	);

	CREATE TABLE IF NOT EXISTS test_file_history (
		file_path TEXT PRIMARY KEY,
		first_seen_at TIMESTAMP,
		last_modified_at TIMESTAMP,
		commit_count INTEGER DEFAULT 0,
		last_commit_sha TEXT,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_test_runs_project ON test_runs(project);
	CREATE INDEX IF NOT EXISTS idx_test_runs_github_issue ON test_runs(github_issue_id);
	CREATE INDEX IF NOT EXISTS idx_test_runs_created_at ON test_runs(created_at);
	CREATE INDEX IF NOT EXISTS idx_test_results_test_run_id ON test_results(test_run_id);
	CREATE INDEX IF NOT EXISTS idx_test_results_file_path ON test_results(file_path);
	CREATE INDEX IF NOT EXISTS idx_github_issues_repository ON github_issues(repository);
	CREATE INDEX IF NOT EXISTS idx_test_authors_test_name ON test_authors(test_name, test_suite);
	CREATE INDEX IF NOT EXISTS idx_test_authors_github_handle ON test_authors(github_handle);
	CREATE INDEX IF NOT EXISTS idx_test_file_history_file_path ON test_file_history(file_path);
	`

	if _, err := db.conn.Exec(schema); err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	// Migrate existing databases to add environment columns
	if err := db.migrateEnvironmentColumns(); err != nil {
		return fmt.Errorf("failed to migrate environment columns: %w", err)
	}

	// Migrate existing databases to add file_path column
	if err := db.migrateFilePathColumn(); err != nil {
		return fmt.Errorf("failed to migrate file_path column: %w", err)
	}

	// Migrate existing databases to add author and history tables
	if err := db.migrateAuthorHistoryTables(); err != nil {
		return fmt.Errorf("failed to migrate author/history tables: %w", err)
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

// migrateFilePathColumn adds file_path column to test_results table if it doesn't exist
func (db *DB) migrateFilePathColumn() error {
	// Check if column exists
	var exists int
	checkQuery := "SELECT COUNT(*) FROM pragma_table_info('test_results') WHERE name = 'file_path'"
	if err := db.conn.QueryRow(checkQuery).Scan(&exists); err == nil && exists == 0 {
		// Column doesn't exist, add it
		alterQuery := "ALTER TABLE test_results ADD COLUMN file_path TEXT"
		if _, err := db.conn.Exec(alterQuery); err != nil {
			// Ignore "duplicate column" errors (column might have been added concurrently)
			if !strings.Contains(err.Error(), "duplicate column") {
				log.Printf("Warning: Failed to add file_path column: %v", err)
			}
		} else {
			// Create index after adding column
			if _, err := db.conn.Exec("CREATE INDEX IF NOT EXISTS idx_test_results_file_path ON test_results(file_path)"); err != nil {
				log.Printf("Warning: Failed to create file_path index: %v", err)
			}
		}
	}

	return nil
}

// migrateAuthorHistoryTables creates author and history tables if they don't exist
func (db *DB) migrateAuthorHistoryTables() error {
	// Check if test_authors table exists
	var authorsExists int
	checkAuthorsQuery := "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='test_authors'"
	if err := db.conn.QueryRow(checkAuthorsQuery).Scan(&authorsExists); err == nil && authorsExists == 0 {
		// Create test_authors table
		createAuthorsTable := `
		CREATE TABLE IF NOT EXISTS test_authors (
			id TEXT PRIMARY KEY,
			test_name TEXT NOT NULL,
			test_suite TEXT NOT NULL,
			file_path TEXT,
			author_name TEXT NOT NULL,
			author_email TEXT NOT NULL,
			github_handle TEXT,
			github_url TEXT,
			first_seen_at TIMESTAMP,
			last_modified_at TIMESTAMP,
			commit_count INTEGER DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(test_name, test_suite, author_email)
		);
		CREATE INDEX IF NOT EXISTS idx_test_authors_test_name ON test_authors(test_name, test_suite);
		CREATE INDEX IF NOT EXISTS idx_test_authors_github_handle ON test_authors(github_handle);
		`
		if _, err := db.conn.Exec(createAuthorsTable); err != nil {
			log.Printf("Warning: Failed to create test_authors table: %v", err)
		}
	}

	// Check if test_file_history table exists
	var historyExists int
	checkHistoryQuery := "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='test_file_history'"
	if err := db.conn.QueryRow(checkHistoryQuery).Scan(&historyExists); err == nil && historyExists == 0 {
		// Create test_file_history table
		createHistoryTable := `
		CREATE TABLE IF NOT EXISTS test_file_history (
			file_path TEXT PRIMARY KEY,
			first_seen_at TIMESTAMP,
			last_modified_at TIMESTAMP,
			commit_count INTEGER DEFAULT 0,
			last_commit_sha TEXT,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_test_file_history_file_path ON test_file_history(file_path);
		`
		if _, err := db.conn.Exec(createHistoryTable); err != nil {
			log.Printf("Warning: Failed to create test_file_history table: %v", err)
		}
	}

	return nil
}

// SaveTestAuthors saves or updates test author information
func (db *DB) SaveTestAuthors(testName, testSuite, filePath string, authors []Author, history *FileHistory) error {
	if len(authors) == 0 {
		return nil // Nothing to save
	}

	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Use history timestamps if available, otherwise use current time
	var firstSeenAt, lastModifiedAt time.Time
	var commitCount int
	if history != nil {
		firstSeenAt = history.FirstSeen
		lastModifiedAt = history.LastModified
		commitCount = history.CommitCount
	}

	// Save each author
	for i, author := range authors {
		authorID := fmt.Sprintf("%s-%s-%s-%d", testName, testSuite, author.Email, i)

		// Generate GitHub URL if not already set
		githubURL := author.GitHubURL
		if githubURL == "" {
			// If we have a GitHub handle, generate URL from handle
			if author.GitHubHandle != "" {
				githubURL = fmt.Sprintf("https://github.com/%s", author.GitHubHandle)
			} else if author.Name != "" {
				// Fallback: try to generate URL from author name (assuming it's a GitHub username)
				// This is a best-effort approach - may not always be correct
				githubURL = fmt.Sprintf("https://github.com/%s", author.Name)
			}
		}

		_, err = tx.Exec(`
			INSERT OR REPLACE INTO test_authors (
				id, test_name, test_suite, file_path, author_name, author_email,
				github_handle, github_url, first_seen_at, last_modified_at, commit_count
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, authorID, testName, testSuite, filePath, author.Name, author.Email,
			author.GitHubHandle, githubURL, firstSeenAt, lastModifiedAt, commitCount)
		if err != nil {
			return fmt.Errorf("failed to save test author: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetTestAuthors retrieves authors for a specific test
func (db *DB) GetTestAuthors(testName, testSuite string) ([]Author, error) {
	rows, err := db.conn.Query(`
		SELECT author_name, author_email, github_handle, github_url
		FROM test_authors
		WHERE test_name = ? AND test_suite = ?
		ORDER BY created_at ASC
	`, testName, testSuite)
	if err != nil {
		return nil, fmt.Errorf("failed to query test authors: %w", err)
	}
	defer rows.Close()

	var authors []Author
	for rows.Next() {
		var author Author
		var githubHandle, githubURL sql.NullString
		if err := rows.Scan(&author.Name, &author.Email, &githubHandle, &githubURL); err != nil {
			return nil, fmt.Errorf("failed to scan author: %w", err)
		}
		if githubHandle.Valid {
			author.GitHubHandle = githubHandle.String
		}
		if githubURL.Valid {
			author.GitHubURL = githubURL.String
		}
		authors = append(authors, author)
	}

	return authors, nil
}

// SaveTestFileHistory saves or updates file history information
func (db *DB) SaveTestFileHistory(history *FileHistory) error {
	if history == nil {
		return nil
	}

	_, err := db.conn.Exec(`
		INSERT OR REPLACE INTO test_file_history (
			file_path, first_seen_at, last_modified_at, commit_count, last_commit_sha, updated_at
		)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, history.FilePath, history.FirstSeen, history.LastModified, history.CommitCount, history.LastCommitSHA)
	if err != nil {
		return fmt.Errorf("failed to save file history: %w", err)
	}

	return nil
}

// GetTestFileHistory retrieves file history for a specific file path
func (db *DB) GetTestFileHistory(filePath string) (*FileHistory, error) {
	var history FileHistory
	var firstSeenAt, lastModifiedAt sql.NullTime
	var lastCommitSHA sql.NullString

	err := db.conn.QueryRow(`
		SELECT file_path, first_seen_at, last_modified_at, commit_count, last_commit_sha
		FROM test_file_history
		WHERE file_path = ?
	`, filePath).Scan(
		&history.FilePath,
		&firstSeenAt,
		&lastModifiedAt,
		&history.CommitCount,
		&lastCommitSHA,
	)
	if err == sql.ErrNoRows {
		return nil, nil // File history not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query file history: %w", err)
	}

	if firstSeenAt.Valid {
		history.FirstSeen = firstSeenAt.Time
	}
	if lastModifiedAt.Valid {
		history.LastModified = lastModifiedAt.Time
	}
	if lastCommitSHA.Valid {
		history.LastCommitSHA = lastCommitSHA.String
	}

	return &history, nil
}

// GetTestFilePath retrieves the file path for a specific test
func (db *DB) GetTestFilePath(testName, testSuite string) (string, error) {
	var filePath sql.NullString

	err := db.conn.QueryRow(`
		SELECT DISTINCT t.file_path
		FROM test_results t
		JOIN test_runs tr ON t.test_run_id = tr.id
		WHERE t.name = ? AND tr.test_suite = ?
		LIMIT 1
	`, testName, testSuite).Scan(&filePath)
	if err == sql.ErrNoRows {
		return "", nil // Test not found
	}
	if err != nil {
		return "", fmt.Errorf("failed to query test file path: %w", err)
	}

	if filePath.Valid {
		return filePath.String, nil
	}
	return "", nil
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
			INSERT INTO test_results (id, test_run_id, name, status, duration_ms, error, file_path)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, testID, run.ID, test.Name, test.Status, test.Duration, test.Error, test.FilePath)
		if err != nil {
			return fmt.Errorf("failed to insert test result: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
