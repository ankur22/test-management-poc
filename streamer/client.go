package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// SendToBackend sends normalized test results to the backend API
func SendToBackend(normalized *NormalizedTestRun, backendURL string) error {
	jsonData, err := json.Marshal(normalized)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	// Parse and normalize the backend URL to handle trailing slashes
	parsedURL, err := url.Parse(strings.TrimRight(backendURL, "/"))
	if err != nil {
		return fmt.Errorf("invalid backend URL: %w", err)
	}

	// Join the path properly to avoid double slashes
	parsedURL.Path = strings.TrimSuffix(parsedURL.Path, "/") + "/test-results"
	fullURL := parsedURL.String()

	req, err := http.NewRequest("POST", fullURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("backend returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}
