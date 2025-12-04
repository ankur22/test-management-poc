package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// CaptureEnvironmentInfo captures environment metadata for test runs
func CaptureEnvironmentInfo(testType string, tool string) *EnvironmentInfo {
	env := &EnvironmentInfo{}

	// Capture OS
	env.OS = runtime.GOOS

	// Capture OS Version
	env.OSVersion = getOSVersion()

	// Capture Architecture
	env.Arch = runtime.GOARCH

	// Capture Chrome version for browser tests
	if testType == "browser" || tool == "k6-browser" {
		// First try to get from environment variable (set by host when running k6)
		if chromeVersion := os.Getenv("CHROME_VERSION"); chromeVersion != "" {
			env.ChromeVersion = chromeVersion
		} else {
			// Fallback to trying to detect Chrome
			env.ChromeVersion = getChromeVersion()
		}
	}

	// Capture GitHub Actions version/info
	if isGitHubActions() {
		env.GitHubActionsVersion = getGitHubActionsVersion()
		// Capture GitHub repository for linking to Actions runs
		if repo := os.Getenv("GITHUB_REPOSITORY"); repo != "" {
			env.GitHubRepository = repo
		}
	}

	return env
}

// getOSVersion attempts to determine the OS version
func getOSVersion() string {
	switch runtime.GOOS {
	case "linux":
		return getLinuxVersion()
	case "darwin":
		return getDarwinVersion()
	case "windows":
		return getWindowsVersion()
	default:
		return runtime.GOOS
	}
}

// getLinuxVersion gets Linux distribution version
func getLinuxVersion() string {
	// Try /etc/os-release first (most common)
	if content, err := os.ReadFile("/etc/os-release"); err == nil {
		lines := strings.Split(string(content), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				version := strings.TrimPrefix(line, "PRETTY_NAME=")
				version = strings.Trim(version, `"`)
				return version
			}
			if strings.HasPrefix(line, "NAME=") && !strings.Contains(string(content), "PRETTY_NAME") {
				name := strings.TrimPrefix(line, "NAME=")
				name = strings.Trim(name, `"`)
				if version := strings.TrimPrefix(line, "VERSION_ID="); version != line {
					version = strings.Trim(version, `"`)
					return fmt.Sprintf("%s %s", name, version)
				}
				return name
			}
		}
	}

	// Fallback: try lsb_release
	if cmd := exec.Command("lsb_release", "-d"); cmd != nil {
		if output, err := cmd.Output(); err == nil {
			version := strings.TrimSpace(string(output))
			version = strings.TrimPrefix(version, "Description:\t")
			return version
		}
	}

	// Fallback: uname
	if cmd := exec.Command("uname", "-a"); cmd != nil {
		if output, err := cmd.Output(); err == nil {
			return strings.TrimSpace(string(output))
		}
	}

	return "Linux (unknown version)"
}

// getDarwinVersion gets macOS version
func getDarwinVersion() string {
	if cmd := exec.Command("sw_vers", "-productVersion"); cmd != nil {
		if output, err := cmd.Output(); err == nil {
			version := strings.TrimSpace(string(output))
			// Try to get product name too
			if cmdName := exec.Command("sw_vers", "-productName"); cmdName != nil {
				if nameOutput, err := cmdName.Output(); err == nil {
					name := strings.TrimSpace(string(nameOutput))
					return fmt.Sprintf("%s %s", name, version)
				}
			}
			return fmt.Sprintf("macOS %s", version)
		}
	}
	return "macOS (unknown version)"
}

// getWindowsVersion gets Windows version
func getWindowsVersion() string {
	if cmd := exec.Command("cmd", "/c", "ver"); cmd != nil {
		if output, err := cmd.Output(); err == nil {
			return strings.TrimSpace(string(output))
		}
	}
	return "Windows (unknown version)"
}

// getChromeVersion attempts to get Chrome version
func getChromeVersion() string {
	// Try common Chrome binary locations
	chromePaths := []string{
		"google-chrome",
		"chromium",
		"chromium-browser",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/usr/bin/google-chrome",
		"/usr/bin/chromium",
		"/usr/bin/chromium-browser",
	}

	for _, chromePath := range chromePaths {
		var cmd *exec.Cmd
		if strings.Contains(chromePath, " ") {
			// Handle paths with spaces (macOS)
			parts := strings.Fields(chromePath)
			cmd = exec.Command(parts[0], append(parts[1:], "--version")...)
		} else {
			cmd = exec.Command(chromePath, "--version")
		}

		if output, err := cmd.Output(); err == nil {
			version := strings.TrimSpace(string(output))
			// Extract version number (e.g., "Google Chrome 120.0.6099.109" -> "120.0.6099.109")
			parts := strings.Fields(version)
			for _, part := range parts {
				if strings.Contains(part, ".") && len(part) > 5 {
					return part
				}
			}
			return version
		}
	}

	return ""
}

// isGitHubActions checks if running in GitHub Actions
func isGitHubActions() bool {
	return os.Getenv("GITHUB_ACTIONS") == "true"
}

// getGitHubActionsVersion gets GitHub Actions runner information
func getGitHubActionsVersion() string {
	runnerOS := os.Getenv("RUNNER_OS")
	if runnerOS == "" {
		runnerOS = runtime.GOOS
	}

	runnerName := os.Getenv("RUNNER_NAME")
	if runnerName != "" {
		return fmt.Sprintf("%s (%s)", runnerName, runnerOS)
	}

	// Fallback: use GITHUB_RUNNER_OS if available
	if runnerOSEnv := os.Getenv("GITHUB_RUNNER_OS"); runnerOSEnv != "" {
		return runnerOSEnv
	}

	return fmt.Sprintf("GitHub Actions (%s)", runnerOS)
}
