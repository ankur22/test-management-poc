# Backend Database Schema

## Schema Alignment

The backend database schema aligns with the normalized test result format defined in `agents/test-streaming-agent.md` and `MILESTONES.md`.

## Database Tables

### test_runs

Stores test run metadata:

| Column | Type | Description | Source |
|--------|------|-------------|--------|
| id | TEXT PRIMARY KEY | Unique test run ID | Generated UUID if not provided |
| project | TEXT NOT NULL | Project name | From NormalizedTestRun.Project (default: "default") |
| test_suite | TEXT NOT NULL | Test suite name | From NormalizedTestRun.TestSuite (required) |
| test_type | TEXT NOT NULL | Test type (unit/integration/load/browser) | From NormalizedTestRun.TestType (default: "unit") |
| tool | TEXT NOT NULL | Testing tool (go/java/jest/k6) | From NormalizedTestRun.Tool (required) |
| status | TEXT NOT NULL | Overall status (passed/failed/skipped) | From NormalizedTestRun.Status (required) |
| start_time | TIMESTAMP NOT NULL | Test run start time | From NormalizedTestRun.StartTime |
| end_time | TIMESTAMP NOT NULL | Test run end time | From NormalizedTestRun.EndTime |
| duration_ms | INTEGER NOT NULL | Duration in milliseconds | From NormalizedTestRun.Duration |
| github_issue_id | TEXT | Optional GitHub issue link | From NormalizedTestRun.GitHubIssueID |
| pipeline_run_id | TEXT | Optional pipeline run ID | From NormalizedTestRun.PipelineRunID |
| os | TEXT | Operating system (e.g., "linux", "darwin", "windows") | From NormalizedTestRun.Environment.OS |
| os_version | TEXT | OS version (e.g., "Ubuntu 22.04", "macOS 14.0") | From NormalizedTestRun.Environment.OSVersion |
| arch | TEXT | CPU architecture (e.g., "amd64", "arm64", "arm") | From NormalizedTestRun.Environment.Arch |
| chrome_version | TEXT | Chrome version for browser tests | From NormalizedTestRun.Environment.ChromeVersion |
| github_actions_version | TEXT | GitHub Actions runner info | From NormalizedTestRun.Environment.GitHubActionsVersion |
| created_at | TIMESTAMP | Record creation time | Auto-generated |

### test_results

Stores individual test case results:

| Column | Type | Description | Source |
|--------|------|-------------|--------|
| id | TEXT PRIMARY KEY | Unique test result ID | Generated as "{test_run_id}-test-{index}" |
| test_run_id | TEXT NOT NULL | Foreign key to test_runs | From NormalizedTestRun.ID |
| name | TEXT NOT NULL | Test case name | From Test.Name |
| status | TEXT NOT NULL | Test status (passed/failed/skipped) | From Test.Status |
| duration_ms | INTEGER | Test duration in milliseconds | From Test.Duration |
| error | TEXT | Error message if failed | From Test.Error |
| created_at | TIMESTAMP | Record creation time | Auto-generated |

### github_issues

Stores GitHub issue metadata for faster dashboard queries:

| Column | Type | Description | Source |
|--------|------|-------------|--------|
| id | TEXT PRIMARY KEY | Issue number (e.g., "123") | From GitHub API issue number |
| repository | TEXT NOT NULL | Repository in "owner/repo" format | From GITHUB_REPOSITORY env var |
| title | TEXT | Issue title | From GitHub API |
| state | TEXT | Issue state ("open" or "closed") | From GitHub API |
| labels | TEXT | JSON array of label names | From GitHub API (marshaled to JSON) |
| url | TEXT | GitHub issue URL | From GitHub API |
| updated_at | TIMESTAMP | Last update time | Set when metadata is fetched/updated |
| created_at | TIMESTAMP | Record creation time | Auto-generated |

**Caching Strategy:**
- Metadata is cached for 10 minutes to reduce GitHub API calls
- Metadata is automatically fetched when test results are saved with `github_issue_id`
- Metadata is updated if it doesn't exist or is stale (> 10 minutes old)

## Indexes

- `idx_test_runs_project` - For querying by project
- `idx_test_runs_github_issue` - For linking to GitHub issues
- `idx_test_runs_created_at` - For time-based queries (Grafana dashboards)
- `idx_test_results_test_run_id` - For joining test results with test runs
- `idx_github_issues_repository` - For querying issues by repository

## API Contract

### POST /test-results

**Request Body:** `NormalizedTestRun` JSON

**Required Fields:**
- `test_suite` - Test suite name
- `tool` - Testing tool identifier
- `status` - Overall test run status

**Optional Fields (with defaults):**
- `id` - Auto-generated UUID if not provided
- `project` - Defaults to "default"
- `test_type` - Defaults to "unit"
- `start_time` / `end_time` - Defaults to current time
- `duration_ms` - Calculated from start/end time if not provided
- `github_issue_id` - Optional
- `pipeline_run_id` - Optional
- `environment` - Optional environment metadata object:
  - `os` - Operating system (e.g., "linux", "darwin", "windows")
  - `os_version` - OS version (e.g., "Ubuntu 22.04", "macOS 14.0")
  - `arch` - CPU architecture (e.g., "amd64", "arm64", "arm")
  - `chrome_version` - Chrome version (for browser tests)
  - `github_actions_version` - GitHub Actions runner info
- `tests` - Array of individual test results

**Response:** 
- Status: `201 Created`
- Body: The saved `NormalizedTestRun` with generated ID

**Side Effects:**
- If `github_issue_id` is provided, issue metadata is automatically fetched from GitHub API (asynchronously)
- Issue metadata is cached in `github_issues` table for 10 minutes

### GET /api/issues/:issue_id

**Path Parameters:**
- `issue_id` - GitHub issue number (e.g., "123")

**Response:**
- Status: `200 OK` - Returns cached issue metadata
- Status: `404 Not Found` - Issue metadata not found in database
- Status: `500 Internal Server Error` - Database query error

**Response Body:** `IssueMetadata` JSON
```json
{
  "id": "123",
  "repository": "ankur22/test-management-poc",
  "title": "Add user authentication endpoint",
  "state": "open",
  "labels": ["feature", "backend"],
  "url": "https://github.com/ankur22/test-management-poc/issues/123",
  "updated_at": "2024-01-15T10:00:00Z",
  "created_at": "2024-01-15T09:00:00Z"
}
```

**Note:** This endpoint returns cached metadata from the database. To fetch fresh metadata, trigger a test result save with the issue ID, or wait for the cache to expire (10 minutes).

## Example Request

```json
{
  "project": "test-project",
  "test_suite": "example",
  "test_type": "unit",
  "tool": "go",
  "status": "passed",
  "start_time": "2024-01-01T10:00:00Z",
  "end_time": "2024-01-01T10:00:01Z",
  "duration_ms": 1000,
  "environment": {
    "os": "linux",
    "os_version": "Ubuntu 22.04",
    "arch": "amd64",
    "chrome_version": "",
    "github_actions_version": "GitHub Actions (Linux)"
  },
  "tests": [
    {
      "name": "TestExample",
      "status": "passed",
      "duration_ms": 1000
    },
    {
      "name": "TestFailure",
      "status": "failed",
      "duration_ms": 500,
      "error": "assertion failed"
    }
  ]
}
```

