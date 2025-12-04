package main

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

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

	CREATE INDEX IF NOT EXISTS idx_test_runs_project ON test_runs(project);
	CREATE INDEX IF NOT EXISTS idx_test_runs_github_issue ON test_runs(github_issue_id);
	CREATE INDEX IF NOT EXISTS idx_test_runs_created_at ON test_runs(created_at);
	CREATE INDEX IF NOT EXISTS idx_test_results_test_run_id ON test_results(test_run_id);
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

// migrateEnvironmentColumns adds environment metadata columns to existing databases
func (db *DB) migrateEnvironmentColumns() error {
	// Check if columns already exist by trying to query them
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM pragma_table_info('test_runs') WHERE name IN ('os', 'os_version', 'arch', 'chrome_version', 'github_actions_version')").Scan(&count)
	if err != nil {
		// If query fails, assume columns don't exist and try to add them
		count = 0
	}

	// If all 5 columns exist, no migration needed
	if count >= 5 {
		return nil
	}

	// SQLite doesn't support adding multiple columns in one ALTER TABLE
	// We need to add them one by one, but only if they don't exist
	columns := []string{"os", "os_version", "arch", "chrome_version", "github_actions_version"}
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
	var os, osVersion, arch, chromeVersion, githubActionsVersion string
	if run.Environment != nil {
		os = run.Environment.OS
		osVersion = run.Environment.OSVersion
		arch = run.Environment.Arch
		chromeVersion = run.Environment.ChromeVersion
		githubActionsVersion = run.Environment.GitHubActionsVersion
	}

	// Insert test run
	_, err = tx.Exec(`
		INSERT INTO test_runs (id, project, test_suite, test_type, tool, status, start_time, end_time, duration_ms, github_issue_id, pipeline_run_id, os, os_version, arch, chrome_version, github_actions_version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, run.ID, run.Project, run.TestSuite, run.TestType, run.Tool, run.Status,
		run.StartTime, run.EndTime, run.Duration, run.GitHubIssueID, run.PipelineRunID,
		os, osVersion, arch, chromeVersion, githubActionsVersion)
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
