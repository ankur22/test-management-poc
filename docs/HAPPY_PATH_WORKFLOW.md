# Happy Path Workflow: Issue Creation to Test Results Visualization

This document describes the complete end-to-end workflow from creating a GitHub issue for a new feature through test execution, result streaming, and visualization in Grafana.

---

## Overview

**Goal:** Understand how the test management system works from start to finish when developing and testing a new feature.

**Prerequisites:**
- Milestone 1-3 completed (MVP, Multiple Test Types, CI/CD Integration)
- Milestone 4 completed (GitHub Issue Integration)
- Backend running locally (or via tunnel)
- Grafana configured and running
- GitHub repository with GitHub Actions workflows set up

---

## Step-by-Step Happy Path

### Step 1: Create GitHub Issue for New Feature

**Actor:** Developer/Product Manager  
**Action:** Create a new GitHub issue describing the feature

**Example:**
```
Title: Add user authentication endpoint
Description: 
  - Create POST /api/auth/login endpoint
  - Validate credentials
  - Return JWT token
Labels: feature, backend
```

**GitHub Issue Created:**
- Issue #123 created
- Issue URL: `https://github.com/owner/repo/issues/123`
- Issue state: `open`

**System State:**
- Issue exists in GitHub
- No test results linked yet
- Dashboard shows no results for this issue

---

### Step 2: Developer Creates Feature Branch

**Actor:** Developer  
**Action:** Create a feature branch and start development

```bash
git checkout -b feature/add-auth-endpoint
# Start coding...
```

**System State:**
- Feature branch exists
- No tests run yet
- No test results in system

---

### Step 3: Developer Writes Tests

**Actor:** Developer  
**Action:** Write tests for the new feature

**Example - Go Test:**
```go
// mock-project/backend/go/auth_test.go
func TestLoginEndpoint(t *testing.T) {
    // Test implementation
    // ...
}
```

**Example - JavaScript Test:**
```javascript
// mock-project/tests/javascript/auth.test.js
describe('Authentication', () => {
  test('login endpoint works', () => {
    // Test implementation
  });
});
```

**System State:**
- Tests written locally
- Tests not yet executed
- No test results in system

---

### Step 4: Developer Runs Tests Locally (Optional)

**Actor:** Developer  
**Action:** Run tests locally to verify they work

```bash
# Run Go tests
cd mock-project/backend/go
go test -json ./... > test-results.json

# Stream results manually (optional)
./streamer \
  --file test-results.json \
  --backend-url http://localhost:8081 \
  --tool go \
  --test-type unit \
  --github-issue-id "123" \
  --project mock-project
```

**System State:**
- Tests executed locally
- Results streamed to backend (if done manually)
- Results visible in Grafana dashboard
- Issue #123 linked to test results

---

### Step 5: Developer Creates Pull Request

**Actor:** Developer  
**Action:** Create PR with issue reference in title

**PR Title:**
```
Fixes #123: Add user authentication endpoint
```

**PR Body:**
```
This PR implements the authentication endpoint as described in #123.

Changes:
- Added POST /api/auth/login endpoint
- Added tests for authentication
- Updated API documentation

Closes #123
```

**System State:**
- PR created with issue reference
- GitHub Actions workflows will trigger on PR
- No CI/CD test results yet

---

### Step 6: GitHub Actions Workflows Trigger

**Actor:** GitHub Actions (Automated)  
**Action:** Workflows automatically run on PR creation

**Workflows Triggered:**
1. `go-tests.yml` - Runs Go unit tests
2. `javascript-tests.yml` - Runs JavaScript tests
3. `k6-load-tests.yml` - Runs k6 load tests
4. `k6-browser-tests.yml` - Runs k6 browser tests

**System State:**
- Workflows executing in parallel
- Tests running in CI environment
- No results streamed yet

---

### Step 7: Issue Number Extraction

**Actor:** GitHub Actions Workflow  
**Action:** Extract issue number from PR title

**Workflow Step:**
```yaml
- name: Extract issue number
  id: extract-issue
  run: |
    ISSUE_ID=$(echo "${{ github.event.pull_request.title }}" | \
      grep -oE '(?:Fixes|Closes|Resolves)\s+#[0-9]+' | \
      head -1 | \
      grep -oE '[0-9]+' || echo "")
    echo "issue_id=$ISSUE_ID" >> $GITHUB_OUTPUT
```

**Result:**
- `ISSUE_ID = "123"` extracted from PR title "Fixes #123: Add user authentication endpoint"
- Issue number available for streaming step

**System State:**
- Issue number extracted: `123`
- Ready to link test results to issue

---

### Step 8: Tests Execute in CI/CD

**Actor:** GitHub Actions Workflow  
**Action:** Execute tests and capture results

**Example - Go Tests Workflow:**
```yaml
- name: Run Go tests
  run: |
    cd mock-project/backend/go
    go test -json ./... > test-results.json

- name: Stream results to backend
  env:
    BACKEND_URL: ${{ secrets.BACKEND_URL }}
  run: |
    ./streamer/streamer \
      --file mock-project/backend/go/test-results.json \
      --backend-url "$BACKEND_URL" \
      --tool go \
      --test-type unit \
      --project mock-project \
      --github-issue-id "${{ steps.extract-issue.outputs.issue_id }}" \
      --pipeline-run-id ${{ github.run_id }}
```

**Test Execution:**
- Go tests: ✅ Pass (5 tests, 0 failures)
- JavaScript tests: ✅ Pass (3 tests, 0 failures)
- k6 load tests: ✅ Pass (all checks passed)
- k6 browser tests: ✅ Pass (all checks passed)

**System State:**
- Tests executed successfully
- Results captured in JSON files
- Ready to stream to backend

---

### Step 9: Test Results Streamed to Backend

**Actor:** Streamer Tool (via GitHub Actions)  
**Action:** Normalize and send test results to backend

**What Happens:**
1. Streamer reads test result JSON files
2. Normalizes results to unified schema:
   ```json
   {
     "id": "uuid-123",
     "project": "mock-project",
     "test_suite": "auth",
     "test_type": "unit",
     "tool": "go",
     "status": "passed",
     "start_time": "2024-01-15T10:00:00Z",
     "end_time": "2024-01-15T10:00:05Z",
     "duration_ms": 5000,
     "github_issue_id": "123",
     "pipeline_run_id": "7890123456",
     "tests": [
       {"name": "TestLoginEndpoint", "status": "passed", "duration_ms": 100}
     ],
     "environment": {
       "os": "linux",
       "arch": "amd64",
       "github_repository": "owner/repo"
     }
   }
   ```
3. Sends normalized data to backend API: `POST /test-results`

**Backend Processing:**
1. Receives normalized test results
2. Stores in `test_runs` table with `github_issue_id = "123"`
3. Stores individual test cases in `test_results` table
4. Triggers issue metadata fetch (if not cached)

**System State:**
- Test results stored in database
- Linked to issue #123
- Issue metadata fetch triggered

---

### Step 10: Backend Fetches Issue Metadata

**Actor:** Backend Service  
**Action:** Fetch issue metadata from GitHub API

**What Happens:**
1. Backend checks if issue #123 metadata exists in `github_issues` table
2. If missing or stale (> 10 minutes old), fetches from GitHub API:
   ```
   GET https://api.github.com/repos/owner/repo/issues/123
   Authorization: token <GITHUB_TOKEN>
   ```
3. Receives issue metadata:
   ```json
   {
     "id": 123,
     "title": "Add user authentication endpoint",
     "state": "open",
     "labels": [
       {"name": "feature"},
       {"name": "backend"}
     ],
     "url": "https://github.com/owner/repo/issues/123"
   }
   ```
4. Stores/updates in `github_issues` table:
   ```sql
   INSERT INTO github_issues (id, repository, title, state, labels, url, updated_at)
   VALUES ('123', 'owner/repo', 'Add user authentication endpoint', 
           'open', '["feature","backend"]', 
           'https://github.com/owner/repo/issues/123', 
           CURRENT_TIMESTAMP)
   ```

**Caching:**
- Metadata cached for 10 minutes
- Reduces GitHub API calls
- Faster dashboard queries

**System State:**
- Issue metadata stored in database
- Ready for dashboard display
- Metadata cached for future queries

---

### Step 11: Grafana Dashboard Updates

**Actor:** Grafana (Automated)  
**Action:** Dashboard queries database and displays results

**Dashboard Query:**
```sql
SELECT 
  tr.test_suite,
  tr.tool,
  tr.test_type,
  tr.status as run_status,
  tr.github_issue_id,
  tr.pipeline_run_id,
  gi.title as issue_title,
  gi.state as issue_state,
  gi.url as issue_url,
  COUNT(t.id) as test_count,
  SUM(CASE WHEN t.status = 'passed' THEN 1 ELSE 0 END) as passed_count,
  SUM(CASE WHEN t.status = 'failed' THEN 1 ELSE 0 END) as failed_count
FROM test_runs tr
LEFT JOIN github_issues gi ON tr.github_issue_id = gi.id
LEFT JOIN test_results t ON t.test_run_id = tr.id
WHERE tr.github_issue_id = '123'
  AND tr.created_at >= datetime('now', '-30 days')
GROUP BY tr.id
ORDER BY tr.created_at DESC
```

**Dashboard Display:**
- **Test Suites Overview Dashboard:**
  - Shows test run for issue #123
  - Displays issue title: "Add user authentication endpoint"
  - Shows issue state: "open"
  - Shows test status: "passed" (green)
  - Clickable link on issue ID → opens GitHub issue

- **Test Suite Detail Dashboard:**
  - Shows individual test cases
  - Links to pipeline run ID (clickable → GitHub Actions)
  - Shows environment info (OS, arch, etc.)

**System State:**
- Test results visible in Grafana
- Issue information displayed
- Clickable links working
- Complete traceability achieved

---

### Step 12: Developer Reviews Results

**Actor:** Developer/Team  
**Action:** Review test results in Grafana dashboard

**What They See:**
1. **Test Suites Overview:**
   - Issue #123: "Add user authentication endpoint" (open)
   - Latest test run: ✅ Passed
   - Tool: go, jest, k6, k6-browser
   - Test types: unit, browser, load
   - Pipeline run ID: 7890123456 (clickable)

2. **Test Suite Detail:**
   - Individual test cases:
     - `TestLoginEndpoint` ✅ Passed (100ms)
     - `TestLoginInvalidCredentials` ✅ Passed (50ms)
     - `TestLoginMissingFields` ✅ Passed (75ms)
   - Environment: Linux, amd64
   - Chrome version: 143.0.7499.40 (for browser tests)

3. **Clickable Links:**
   - Click issue ID → Opens GitHub issue #123
   - Click pipeline run ID → Opens GitHub Actions run

**Actions Available:**
- View test details
- Navigate to GitHub issue
- Navigate to GitHub Actions run
- Filter by tool, test type, OS, etc.

**System State:**
- Complete visibility into test results
- Traceability from tests → issue → PR → pipeline
- Ready for PR merge decision

---

### Step 13: PR Merged (Optional)

**Actor:** Developer/Reviewer  
**Action:** Merge PR after reviewing test results

**What Happens:**
- PR merged to main branch
- Issue #123 can be closed (manually or automatically)
- New test runs continue to link to issue #123
- Historical test results remain linked to issue

**System State:**
- PR merged
- Issue can be closed
- Test history preserved
- Ready for next feature

---

## Complete Data Flow Diagram

```
┌─────────────────┐
│ GitHub Issue    │
│ #123 Created    │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ Developer       │
│ Creates PR      │
│ "Fixes #123"    │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ GitHub Actions  │
│ Workflows       │
│ Trigger         │
└────────┬────────┘
         │
         ├─────────────────┬─────────────────┬─────────────────┐
         ▼                 ▼                 ▼                 ▼
┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐
│ Go Tests     │  │ Jest Tests   │  │ k6 Load      │  │ k6 Browser   │
│ Execute      │  │ Execute      │  │ Execute      │  │ Execute      │
└──────┬───────┘  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘
       │                  │                  │                  │
       └──────────────────┴──────────────────┴──────────────────┘
                          │
                          ▼
              ┌───────────────────────┐
              │ Extract Issue #123    │
              │ from PR Title         │
              └───────────┬───────────┘
                          │
                          ▼
              ┌───────────────────────┐
              │ Streamer Tool         │
              │ Normalize Results     │
              │ Include issue_id      │
              └───────────┬───────────┘
                          │
                          ▼
              ┌───────────────────────┐
              │ Backend API           │
              │ POST /test-results    │
              └───────────┬───────────┘
                          │
                          ├──────────────────┐
                          ▼                  ▼
              ┌──────────────────┐  ┌──────────────────┐
              │ Store Test       │  │ Fetch Issue      │
              │ Results in DB    │  │ Metadata from    │
              │                  │  │ GitHub API       │
              └──────────┬───────┘  └──────────┬───────┘
                         │                     │
                         └──────────┬──────────┘
                                    │
                                    ▼
                         ┌──────────────────┐
                         │ Store Issue      │
                         │ Metadata in DB   │
                         └──────────┬───────┘
                                    │
                                    ▼
                         ┌──────────────────┐
                         │ Grafana          │
                         │ Dashboard        │
                         │ Queries DB       │
                         │ Displays Results │
                         └──────────────────┘
```

---

## Key Integration Points

### 1. Issue Number Linking
- **Source:** PR title ("Fixes #123")
- **Extraction:** GitHub Actions workflow step
- **Storage:** `test_runs.github_issue_id` column
- **Display:** Grafana dashboard columns

### 2. Issue Metadata
- **Source:** GitHub API
- **Fetch:** Backend service (on-demand)
- **Storage:** `github_issues` table
- **Display:** Grafana dashboard (title, state, labels)

### 3. Pipeline Run Linking
- **Source:** `GITHUB_RUN_ID` environment variable
- **Storage:** `test_runs.pipeline_run_id` column
- **Display:** Grafana dashboard (clickable link)

### 4. Test Result Normalization
- **Source:** Tool-specific JSON (Go, Jest, k6)
- **Transformation:** Streamer tool (client-side)
- **Output:** Unified schema sent to backend
- **Storage:** `test_runs` and `test_results` tables

---

## Error Scenarios & Handling

### Scenario 1: Issue Number Not Found in PR Title
**Handling:**
- Workflow continues without issue ID
- Test results stored without `github_issue_id`
- Dashboard shows empty issue ID column
- Can be linked manually later if needed

### Scenario 2: GitHub API Rate Limit
**Handling:**
- Backend caches issue metadata
- Uses cached data if available
- Logs warning if fetch fails
- Dashboard shows issue ID but no metadata (graceful degradation)

### Scenario 3: Invalid Issue Number
**Handling:**
- Backend attempts to fetch issue metadata
- GitHub API returns 404
- Backend logs error but continues
- Dashboard shows issue ID but no metadata

### Scenario 4: Backend Unavailable During Streaming
**Handling:**
- Streamer retries (if implemented)
- GitHub Actions workflow fails streaming step
- Test execution still succeeds
- Results can be streamed manually later

---

## Benefits of This Workflow

1. **Traceability:** Link test results → GitHub issue → PR → Pipeline run
2. **Visibility:** See all tests related to a specific issue
3. **Automation:** No manual linking required (PR title extraction)
4. **Context:** Issue title and state visible in dashboard
5. **Navigation:** Clickable links to GitHub issues and Actions runs
6. **History:** All test runs for an issue preserved over time

---

## Next Steps After Milestone 4

Once this workflow is implemented, potential enhancements:
- Automatic issue closure when all tests pass
- Issue comment updates with test results summary
- Test flakiness detection per issue
- Historical trend analysis per issue
- Multi-repository issue support

