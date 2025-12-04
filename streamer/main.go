package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"time"
)

func main() {
	var (
		filePath      = flag.String("file", "", "Path to test JSON output file (required)")
		backendURL    = flag.String("backend-url", "http://localhost:8081", "Backend API URL")
		project       = flag.String("project", "", "Project name (default: 'default')")
		tool          = flag.String("tool", "go", "Test tool: go, jest, k6, k6-browser")
		testType      = flag.String("test-type", "unit", "Test type: unit, integration, load, browser")
		githubIssueID = flag.String("github-issue-id", "", "GitHub issue ID (optional, can also use GITHUB_ISSUE_ID env var)")
		pipelineRunID = flag.String("pipeline-run-id", "", "Pipeline run ID (optional)")
	)
	flag.Parse()

	if *filePath == "" {
		fmt.Fprintf(os.Stderr, "Error: --file is required\n")
		flag.Usage()
		os.Exit(1)
	}

	// Support GitHub issue ID from environment variable if not provided via flag
	if *githubIssueID == "" {
		if envIssueID := os.Getenv("GITHUB_ISSUE_ID"); envIssueID != "" {
			*githubIssueID = envIssueID
		}
	}

	// Validate backend URL
	if _, err := url.Parse(*backendURL); err != nil {
		log.Fatalf("Invalid backend URL: %v", err)
	}

	// Check if backend is reachable
	if err := checkBackendReachable(*backendURL); err != nil {
		log.Printf("Warning: Backend may not be reachable: %v", err)
	}

	var normalized *NormalizedTestRun
	var err error

	// Route to appropriate normalizer based on tool type
	switch *tool {
	case "go":
		// Read Go test JSON events
		events, readErr := ReadGoTestJSON(*filePath)
		if readErr != nil {
			log.Fatalf("Failed to read Go test results: %v", readErr)
		}
		fmt.Printf("Read %d test events from %s\n", len(events), *filePath)
		normalized, err = NormalizeGoTestResults(events, *project, *testType, *githubIssueID, *pipelineRunID)
	case "jest":
		// Read Jest JSON output
		jestResult, readErr := ReadJestJSON(*filePath)
		if readErr != nil {
			log.Fatalf("Failed to read Jest test results: %v", readErr)
		}
		fmt.Printf("Read Jest test results: %d tests, %d suites\n", jestResult.NumTotalTests, jestResult.NumTotalTestSuites)
		normalized, err = NormalizeJestResults(jestResult, *project, *testType, *githubIssueID, *pipelineRunID)
	case "k6", "k6-browser":
		// Read k6 summary JSON output
		k6Summary, readErr := ReadK6JSON(*filePath)
		if readErr != nil {
			log.Fatalf("Failed to read k6 test results: %v", readErr)
		}
		fmt.Printf("Read k6 test results: %d metrics\n", len(k6Summary.Results.Metrics))
		normalized, err = NormalizeK6Results(k6Summary, *project, *testType, *tool, *githubIssueID, *pipelineRunID)
	default:
		log.Fatalf("Unsupported tool: %s. Supported tools: go, jest, k6, k6-browser", *tool)
	}

	if err != nil {
		log.Fatalf("Failed to normalize test results: %v", err)
	}

	fmt.Printf("Normalized test run: %s\n", normalized.ID)
	fmt.Printf("  Tool: %s\n", normalized.Tool)
	fmt.Printf("  Test Suite: %s\n", normalized.TestSuite)
	fmt.Printf("  Status: %s\n", normalized.Status)
	fmt.Printf("  Tests: %d\n", len(normalized.Tests))

	// Send normalized results to backend
	if err := SendToBackend(normalized, *backendURL); err != nil {
		log.Fatalf("Failed to send to backend: %v", err)
	}

	fmt.Printf("Successfully sent test results to %s/test-results\n", *backendURL)
}

// checkBackendReachable checks if backend is reachable (basic connectivity check)
func checkBackendReachable(backendURL string) error {
	parsedURL, err := url.Parse(backendURL)
	if err != nil {
		return err
	}

	host := parsedURL.Host
	if host == "" {
		host = parsedURL.Path
	}

	conn, err := net.DialTimeout("tcp", host, 2*time.Second)
	if err != nil {
		return err
	}
	conn.Close()
	return nil
}
