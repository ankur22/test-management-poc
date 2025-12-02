package main

import (
	"database/sql"
	"fmt"
	"log"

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

	log.Println("Database schema initialized")
	return nil
}

func (db *DB) SaveTestRun(run *NormalizedTestRun) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Insert test run
	_, err = tx.Exec(`
		INSERT INTO test_runs (id, project, test_suite, test_type, tool, status, start_time, end_time, duration_ms, github_issue_id, pipeline_run_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, run.ID, run.Project, run.TestSuite, run.TestType, run.Tool, run.Status,
		run.StartTime, run.EndTime, run.Duration, run.GitHubIssueID, run.PipelineRunID)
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
