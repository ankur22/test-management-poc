package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// GitHistoryService handles git history extraction and GitHub username resolution
type GitHistoryService struct {
	githubClient *GitHubClient
	repoRoot     string
	// Cache for email -> GitHub username mappings
	emailCache map[string]cachedUsername
	cacheMu    sync.RWMutex
}

type cachedUsername struct {
	username string
	cachedAt time.Time
}

// NewGitHistoryService creates a new git history service
func NewGitHistoryService(githubClient *GitHubClient) (*GitHistoryService, error) {
	// Find repository root by looking for .git directory
	repoRoot, err := findRepoRoot()
	if err != nil {
		return nil, fmt.Errorf("failed to find repository root: %w", err)
	}

	return &GitHistoryService{
		githubClient: githubClient,
		repoRoot:     repoRoot,
		emailCache:   make(map[string]cachedUsername),
	}, nil
}

// findRepoRoot finds the git repository root by walking up from current directory
// Also checks /repo if mounted in Docker container
func findRepoRoot() (string, error) {
	// First, check if /repo is mounted (Docker container scenario)
	if repoRoot := os.Getenv("GIT_REPO_ROOT"); repoRoot != "" {
		if _, err := os.Stat(filepath.Join(repoRoot, ".git")); err == nil {
			return repoRoot, nil
		}
	}

	// Check /repo directory (common Docker mount point)
	if _, err := os.Stat("/repo/.git"); err == nil {
		return "/repo", nil
	}

	// Otherwise, walk up from current directory
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		gitDir := filepath.Join(dir, ".git")
		if _, err := os.Stat(gitDir); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached filesystem root
			return "", fmt.Errorf("not in a git repository")
		}
		dir = parent
	}
}

// GetFileAuthors extracts author information from git history for a file
func (s *GitHistoryService) GetFileAuthors(filePath string) ([]Author, error) {
	if filePath == "" {
		return nil, fmt.Errorf("file path is empty")
	}

	// Normalize file path (ensure it's relative to repo root)
	normalizedPath := s.normalizeFilePath(filePath)

	// Use git log to get unique authors
	// Format: "name|email" per line
	cmd := exec.Command("git", "log", "--format=%an|%ae", "--", normalizedPath)
	cmd.Dir = s.repoRoot
	output, err := cmd.Output()
	if err != nil {
		// File might not exist in git history (new file, moved, etc.)
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 128 {
			// Git error (file not found, etc.)
			return []Author{}, nil // Return empty list, not an error
		}
		return nil, fmt.Errorf("failed to get git log: %w", err)
	}

	// Parse output and deduplicate by email
	authorMap := make(map[string]Author)
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 2)
		if len(parts) != 2 {
			continue
		}

		name := strings.TrimSpace(parts[0])
		email := strings.TrimSpace(parts[1])

		// Use email as key to deduplicate
		if _, exists := authorMap[email]; !exists {
			author := Author{
				Name:  name,
				Email: email,
			}

			// Try to resolve GitHub username
			username, err := s.resolveGitHubUsername(email)
			if err == nil && username != "" {
				author.GitHubHandle = username
				author.GitHubURL = fmt.Sprintf("https://github.com/%s", username)
			}

			authorMap[email] = author
		}
	}

	// Convert map to slice
	authors := make([]Author, 0, len(authorMap))
	for _, author := range authorMap {
		authors = append(authors, author)
	}

	return authors, nil
}

// GetFileHistory extracts complete git history for a file
func (s *GitHistoryService) GetFileHistory(filePath string) (*FileHistory, error) {
	if filePath == "" {
		return nil, fmt.Errorf("file path is empty")
	}

	// Normalize file path
	normalizedPath := s.normalizeFilePath(filePath)

	// Get authors
	authors, err := s.GetFileAuthors(normalizedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get authors: %w", err)
	}

	// Get detailed history: commit SHA, author name, email, date
	// Format: "SHA|author_name|author_email|date" per line, ordered by date (oldest first)
	cmd := exec.Command("git", "log", "--format=%H|%an|%ae|%ai", "--date=iso", "--", normalizedPath)
	cmd.Dir = s.repoRoot
	output, err := cmd.Output()
	if err != nil {
		// File might not exist in git history
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 128 {
			// Return empty history
			return &FileHistory{
				FilePath:     normalizedPath,
				Authors:      authors,
				CommitCount:  0,
				FirstSeen:    time.Time{},
				LastModified: time.Time{},
			}, nil
		}
		return nil, fmt.Errorf("failed to get git log: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) == 0 || (len(lines) == 1 && lines[0] == "") {
		// No commits found
		return &FileHistory{
			FilePath:     normalizedPath,
			Authors:      authors,
			CommitCount:  0,
			FirstSeen:    time.Time{},
			LastModified: time.Time{},
		}, nil
	}

	// Parse commits
	var firstSeen, lastModified time.Time
	var lastCommitSHA string
	commitCount := 0

	for _, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 4)
		if len(parts) != 4 {
			continue
		}

		sha := strings.TrimSpace(parts[0])
		dateStr := strings.TrimSpace(parts[3])

		// Parse date - git log --date=iso outputs: "2006-01-02 15:04:05 -0700"
		// Try multiple formats for robustness
		var commitDate time.Time
		var err error

		// Try ISO format first (most common)
		commitDate, err = time.Parse("2006-01-02 15:04:05 -0700", dateStr)
		if err != nil {
			// Try RFC3339 format
			commitDate, err = time.Parse(time.RFC3339, dateStr)
			if err != nil {
				// Try RFC3339Nano
				commitDate, err = time.Parse(time.RFC3339Nano, dateStr)
				if err != nil {
					// Try Unix timestamp format
					commitDate, err = time.Parse("2006-01-02 15:04:05", dateStr)
					if err != nil {
						// Skip this commit if we can't parse the date
						continue
					}
				}
			}
		}

		if commitCount == 0 {
			// First commit (oldest)
			firstSeen = commitDate
			lastCommitSHA = sha
		}
		// Last commit (newest) - git log outputs oldest first, so last line is newest
		lastModified = commitDate
		lastCommitSHA = sha
		commitCount++
	}

	return &FileHistory{
		FilePath:      normalizedPath,
		FirstSeen:     firstSeen,
		LastModified:  lastModified,
		CommitCount:   commitCount,
		Authors:       authors,
		LastCommitSHA: lastCommitSHA,
	}, nil
}

// normalizeFilePath normalizes a file path to be relative to repo root
func (s *GitHistoryService) normalizeFilePath(filePath string) string {
	if filePath == "" {
		return ""
	}

	// Remove leading slashes
	filePath = strings.TrimPrefix(filePath, "/")

	// Remove common prefixes that might be added during test execution
	// These prefixes can come from different test environments (CI/CD, local, etc.)
	prefixesToRemove := []string{
		"src/github.com/ankur22/test-management-poc/",
		"test-management-poc/",
		"src/github.com/",
		"github.com/",
	}

	for _, prefix := range prefixesToRemove {
		if strings.HasPrefix(filePath, prefix) {
			filePath = strings.TrimPrefix(filePath, prefix)
			break // Only remove one prefix
		}
	}

	// If path starts with "tests/" but doesn't exist in git, try "mock-project/tests/"
	// This handles cases where the streamer normalized paths incorrectly
	if strings.HasPrefix(filePath, "tests/") {
		// Check if file exists with mock-project prefix
		mockProjectPath := "mock-project/" + filePath
		cmd := exec.Command("git", "ls-files", "--error-unmatch", mockProjectPath)
		cmd.Dir = s.repoRoot
		if err := cmd.Run(); err == nil {
			// File exists with mock-project prefix, use that
			return mockProjectPath
		}
	}

	// If path is absolute, make it relative to repo root
	if filepath.IsAbs(filePath) {
		relPath, err := filepath.Rel(s.repoRoot, filePath)
		if err == nil {
			return relPath
		}
	}

	return filePath
}

// resolveGitHubUsername resolves a GitHub username from an email address
// Uses GitHub Search API and caches results
func (s *GitHistoryService) resolveGitHubUsername(email string) (string, error) {
	if email == "" {
		return "", fmt.Errorf("email is empty")
	}

	// Check cache first
	s.cacheMu.RLock()
	if cached, exists := s.emailCache[email]; exists {
		// Cache valid for 24 hours
		if time.Since(cached.cachedAt) < 24*time.Hour {
			s.cacheMu.RUnlock()
			return cached.username, nil
		}
	}
	s.cacheMu.RUnlock()

	// If no GitHub client, return empty (no error)
	if s.githubClient == nil {
		return "", nil
	}

	// Query GitHub Search API
	username, err := s.searchGitHubUserByEmail(email)
	if err != nil {
		// Don't fail - just return empty username
		return "", nil
	}

	// Cache result
	if username != "" {
		s.cacheMu.Lock()
		s.emailCache[email] = cachedUsername{
			username: username,
			cachedAt: time.Now(),
		}
		s.cacheMu.Unlock()
	}

	return username, nil
}

// searchGitHubUserByEmail searches GitHub for a user by email
// Uses GitHub Search API via GitHubClient
func (s *GitHistoryService) searchGitHubUserByEmail(email string) (string, error) {
	if s.githubClient == nil {
		return "", nil // No GitHub client, skip API call
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.githubClient.SearchUserByEmail(ctx, email)
}
