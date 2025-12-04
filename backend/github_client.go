package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// GitHubIssue represents a GitHub issue from the API
type GitHubIssue struct {
	ID     int     `json:"id"`
	Number int     `json:"number"`
	Title  string  `json:"title"`
	State  string  `json:"state"` // "open" or "closed"
	Labels []Label `json:"labels"`
	URL    string  `json:"html_url"`
}

// Label represents a GitHub issue label
type Label struct {
	Name string `json:"name"`
}

// GitHubClient handles GitHub API interactions
type GitHubClient struct {
	token   string
	client  *http.Client
	baseURL string
}

// NewGitHubClient creates a new GitHub API client
func NewGitHubClient() *GitHubClient {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		// Token is optional - API calls will fail gracefully if needed
	}

	return &GitHubClient{
		token:   token,
		client:  &http.Client{Timeout: 10 * time.Second},
		baseURL: "https://api.github.com",
	}
}

// GetIssue fetches issue metadata from GitHub API
// owner: repository owner (e.g., "ankur22")
// repo: repository name (e.g., "test-management-poc")
// issueNumber: issue number (e.g., "123")
func (c *GitHubClient) GetIssue(ctx context.Context, owner, repo string, issueNumber string) (*GitHubIssue, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/issues/%s", c.baseURL, owner, repo, issueNumber)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	if c.token != "" {
		req.Header.Set("Authorization", "token "+c.token)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Handle rate limiting
	if resp.StatusCode == http.StatusForbidden {
		// Check if it's a rate limit error
		if resp.Header.Get("X-RateLimit-Remaining") == "0" {
			resetTime := resp.Header.Get("X-RateLimit-Reset")
			return nil, fmt.Errorf("GitHub API rate limit exceeded. Reset at: %s", resetTime)
		}
		return nil, fmt.Errorf("GitHub API forbidden (status: %d). Check token permissions", resp.StatusCode)
	}

	// Handle not found
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("issue #%s not found in %s/%s", issueNumber, owner, repo)
	}

	// Handle other errors
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API error (status: %d): %s", resp.StatusCode, string(body))
	}

	var issue GitHubIssue
	if err := json.NewDecoder(resp.Body).Decode(&issue); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &issue, nil
}

// ParseRepository parses "owner/repo" format and returns owner and repo
func ParseRepository(repoString string) (owner, repo string, err error) {
	parts := strings.Split(repoString, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repository format: expected 'owner/repo', got '%s'", repoString)
	}
	if parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid repository format: owner and repo cannot be empty")
	}
	return parts[0], parts[1], nil
}
