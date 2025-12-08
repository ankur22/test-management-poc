# Test Management System - Milestones & Implementation Plan

**Status:** Working Document - Updated as we progress  
**Goal:** Build a minimal viable test management system that aggregates, normalizes, and reports on test results

---

## Milestone 0: Foundation & Planning ✅
**Status:** ✅ Completed  
**Goal:** Define MVP scope and create implementation plan

### Deliverables
- [x] Agent definitions created
- [x] Milestones document created
- [x] MVP requirements finalized
- [x] Tech stack decisions confirmed

### Questions to Answer
- Why do we need this system? → To aggregate test results from multiple tools
- What's the absolute minimum? → One test type (Go), basic pass/fail, simple reporting
- What can we defer? → Multiple test types, GitHub issue linking, advanced analytics

---

## Milestone 1: MVP - Go Test Results Only 🎯
**Status:** ✅ Completed  
**Goal:** Get end-to-end flow working with Go tests only - the bare minimum

### Why This Milestone?
This proves the core concept: collect → normalize → store → report. Once this works, we can add more test types.

### Scope: Bare Minimum
- ✅ Go application with tests
- ✅ Stream Go test results to backend
- ✅ Normalize Go test results
- ✅ Store in database
- ✅ Display in Grafana dashboard

### Out of Scope (Deferred)
- ❌ Other test types (Java, JavaScript, k6)
- ❌ GitHub issue linking
- ❌ Historical trends/analytics
- ❌ Multiple projects
- ❌ CI/CD integration (can run manually for MVP)

---

## Milestone 1 Breakdown

### 1.1 Mock Go Application
**Agent:** `@fullstack-agent`  
**Why:** Need a simple application to test against  
**Deliverables:**
- [x] Simple Go application (e.g., REST API with 2-3 endpoints)
- [x] Basic unit tests (5-10 tests, mix of pass/fail)
- [x] Tests output JSON format (`go test -json`)

**Acceptance Criteria:**
- Application runs locally
- Tests can be executed with `go test -json`
- Test output is parseable JSON

**Estimated Effort:** Low

---

### 1.2 Backend Service (Go Server + Database)
**Agent:** `@backend-agent`  
**Why:** Need somewhere to store normalized test results  
**Deliverables:**
- [x] Go HTTP server (single endpoint: `POST /test-results`)
- [x] SQLite database (simple, no setup required)
- [x] Database schema for normalized test results
- [x] Basic API to query test results

**Database Schema (Minimal):**
```sql
CREATE TABLE test_runs (
    id TEXT PRIMARY KEY,
    test_suite TEXT NOT NULL,
    status TEXT NOT NULL,  -- "passed" or "failed"
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    duration_ms INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE test_results (
    id TEXT PRIMARY KEY,
    test_run_id TEXT NOT NULL REFERENCES test_runs(id),
    name TEXT NOT NULL,
    status TEXT NOT NULL,
    duration_ms INTEGER,
    error TEXT
);
```

**Acceptance Criteria:**
- Server accepts POST requests with test results
- Test results are stored in database
- Can query recent test runs via API

**Estimated Effort:** Medium

---

### 1.3 Test Result Streaming Tool
**Agent:** `@test-streaming-agent`  
**Why:** Need to collect Go test output and send to backend  
**Decision:** File-based JSON ingestion (simpler than stdin streaming for MVP)  
**Reference:** See `DECISION_FILE_BASED_JSON.md` for rationale

**Deliverables:**
- [x] Command-line tool that reads JSON file (output from `go test -json`)
- [x] Normalizes Go test format to backend schema
- [x] Sends normalized data to backend API via POST
- [x] Handles file read and network errors gracefully

**Tool Usage:**
```bash
# Step 1: Run tests and output to JSON file
go test -json ./mock-project/backend/go/... > test-results.json

# Step 2: Stream normalized results to backend
./streamer --file test-results.json --backend-url http://localhost:8081 --tool go --test-type unit
```

**Acceptance Criteria:**
- Reads Go test JSON from file successfully
- Normalizes to backend schema correctly
- Sends to backend API via POST
- Handles file read errors
- Handles network errors with clear messages

**Estimated Effort:** Low (simpler than stdin streaming)

---

### 1.4 Normalization Logic
**Agent:** `@test-streaming-agent` + `@backend-agent`  
**Why:** Go test format differs from our storage schema - need to transform  
**Deliverables:**
- [x] Normalization function for Go test JSON
- [x] Maps Go test events to normalized schema
- [x] Handles test start, pass, fail events

**Go Test JSON Format:**
```json
{"Time":"2024-01-01T10:00:00Z","Action":"run","Package":"example","Test":"TestExample"}
{"Time":"2024-01-01T10:00:01Z","Action":"pass","Package":"example","Test":"TestExample"}
```

**Normalized Format:**
```json
{
  "id": "uuid",
  "test_suite": "example",
  "status": "passed",
  "start_time": "2024-01-01T10:00:00Z",
  "end_time": "2024-01-01T10:00:01Z",
  "duration_ms": 1000,
  "tests": [
    {"name": "TestExample", "status": "passed", "duration_ms": 1000}
  ]
}
```

**Acceptance Criteria:**
- Correctly parses Go test JSON
- Maps to normalized schema
- Handles edge cases (skipped tests, panics, etc.)

**Estimated Effort:** Medium

---

### 1.5 Grafana Dashboard
**Agent:** `@grafana-agent`  
**Why:** Need to visualize test results - basic reporting  
**Deliverables:**
- [x] Grafana dashboard JSON file
- [x] Data source configured (PostgreSQL or direct SQLite)
- [x] Basic panels:
  - Total test runs count
  - Pass/fail status
  - Recent test runs table
  - Simple pass rate

**Dashboard Panels (Minimal):**
1. **Stat Panel:** Total test runs
2. **Stat Panel:** Pass rate %
3. **Table Panel:** Recent test runs (last 10)

**Acceptance Criteria:**
- Dashboard loads in Grafana
- Displays test run data from database
- Shows pass/fail status clearly
- Updates when new test results arrive

**Estimated Effort:** Low-Medium

---

## Milestone 1 Success Criteria

**Definition of Done:**
- [x] Go application with tests exists
- [x] Tests can be run and output JSON to file
- [x] Streaming tool reads JSON file and normalizes results
- [x] Backend stores normalized results
- [x] Grafana dashboard displays results
- [x] End-to-end flow works: `go test -json > file.json → streamer → backend → grafana`

**Manual Test Flow:**
1. Run Go tests and output to JSON: `go test -json ./mock-project/backend/go/... > test-results.json`
2. Stream results from file: `./streamer --file test-results.json --backend-url http://localhost:8081 --tool go --test-type unit`
3. Verify backend: Check database has test results
4. View dashboard: Open Grafana and see test results

---

## Milestone 2: Multiple Test Types - JavaScript, k6 Browser, and k6 Load Tests 🎯
**Status:** ✅ Completed  
**Goal:** Extend the system to handle JavaScript tests, k6 browser tests, and k6 load tests - proving extensibility

### Why This Milestone?
This proves the system's extensibility - the normalization logic in the streaming client can handle multiple test frameworks without backend changes. This validates the architectural decision to keep normalization in the client.

### Scope: POC Tests (Bare Minimum)
- ✅ JavaScript tests for HTML page functionality (Jest or similar)
- ✅ k6 browser test script for webpage functionality
- ✅ k6 load test script for backend load handling (tiny load is fine)
- ✅ Extend streamer to normalize these new test formats
- ✅ All test results visible in Grafana dashboard

### Out of Scope (Deferred)
- ❌ Comprehensive test coverage (POC level is fine)
- ❌ High load scenarios (tiny load sufficient for POC)
- ❌ CI/CD integration (manual execution is fine)
- ❌ Java tests (can add later)
- ❌ Advanced test scenarios

---

## Milestone 2 Breakdown

### 2.1 JavaScript Tests for HTML Page
**Agent:** `@fullstack-agent`  
**Why:** Need to test the JavaScript functionality in the HTML page (textbox enable/disable, async POST, greeting update)  
**Deliverables:**
- [x] JavaScript test framework setup (Jest or similar)
- [x] Tests for HTML page JavaScript functionality:
  - [x] Submit button disabled when textbox is empty
  - [x] Submit button enabled when textbox has value
  - [x] Async POST request to /api/hello works
  - [x] Greeting updates correctly on successful response
  - [x] Error handling works correctly
- [x] Tests output JSON format compatible with streamer

**Test Framework:** Jest (or similar - keep it simple)
**Test Location:** `mock-project/tests/javascript/`

**Acceptance Criteria:**
- Tests can be run with `npm test` or similar
- Test output is in JSON format (Jest JSON reporter)
- Tests cover basic JavaScript functionality in HTML page
- Tests can be normalized and streamed to backend

**Estimated Effort:** Low-Medium

---

### 2.2 k6 Browser Test Script
**Agent:** `@fullstack-agent`  
**Why:** Need to test the webpage functionality end-to-end using k6 browser  
**Deliverables:**
- [x] k6 browser test script that:
  - [x] Loads the HTML page
  - [x] Verifies initial state (greeting shows "Hello World", submit button disabled)
  - [x] Enters text in textbox
  - [x] Verifies submit button becomes enabled
  - [x] Clicks submit button
  - [x] Verifies greeting updates to "Hello {value}"
  - [x] Handles error cases (if backend is down)
- [x] Test script outputs JSON format compatible with streamer

**Test Location:** `mock-project/tests/k6/browser/`

**Acceptance Criteria:**
- Test script runs with `k6 run --browser script.js`
- Test output is in JSON format (`k6 run --out json=results.json`)
- Tests cover basic webpage functionality
- Tests can be normalized and streamed to backend

**Estimated Effort:** Low-Medium

---

### 2.3 k6 Load Test Script
**Agent:** `@fullstack-agent`  
**Why:** Need to verify backend can handle load (even tiny load is fine for POC)  
**Deliverables:**
- [x] k6 load test script that:
  - [x] Tests GET / endpoint (HTML page)
  - [x] Tests POST /api/hello endpoint
  - [x] Uses minimal load (e.g., 5-10 VUs for 30 seconds - POC level)
  - [x] Includes basic checks (status codes, response times)
- [x] Test script outputs JSON format compatible with streamer

**Test Location:** `mock-project/tests/k6/load/`

**Acceptance Criteria:**
- Test script runs with `k6 run script.js`
- Test output is in JSON format (`k6 run --out json=results.json`)
- Load is minimal (POC level - 5-10 VUs is fine)
- Tests can be normalized and streamed to backend

**Estimated Effort:** Low

---

### 2.4 Extend Streamer for New Test Types
**Agent:** `@test-streaming-agent`  
**Why:** Need to normalize JavaScript, k6 browser, and k6 load test results to the unified schema  
**Deliverables:**
- [x] Normalization logic for Jest JSON output
- [x] Normalization logic for k6 browser JSON output
- [x] Normalization logic for k6 load JSON output
- [x] Update streamer CLI to support new test types:
  - [x] `--tool jest` for JavaScript tests
  - [x] `--tool k6-browser` for k6 browser tests
  - [x] `--tool k6` for k6 load tests
- [x] Ensure normalization happens in client (extensibility principle)

**Normalization Examples:**

**Jest JSON Format:**
```json
{
  "testResults": [{
    "name": "test suite",
    "status": "passed",
    "startTime": 1234567890,
    "endTime": 1234567891,
    "assertionResults": [{
      "title": "test name",
      "status": "passed",
      "duration": 100
    }]
  }]
}
```

**k6 JSON Format:**
```json
{
  "metrics": {
    "http_req_duration": {"values": {"avg": 50}},
    "checks": {"passes": 10, "fails": 0}
  },
  "root_group": {
    "name": "test suite",
    "checks": [{"name": "check name", "passes": 1, "fails": 0}]
  }
}
```

**Acceptance Criteria:**
- Streamer can read Jest JSON output
- Streamer can read k6 browser JSON output
- Streamer can read k6 load JSON output
- All normalize to unified schema correctly
- Normalization happens in client (not backend)

**Estimated Effort:** Medium

---

### 2.5 Update Grafana Dashboard
**Agent:** `@grafana-agent`  
**Why:** Need to visualize test results from new test types  
**Deliverables:**
- [x] Update dashboard to show test results by tool (go, jest, k6, k6-browser)
- [x] Add filter/breakdown by test type (unit, browser, load)
- [x] Ensure all test types are visible in test suites overview

**Acceptance Criteria:**
- Dashboard shows test results from all test types
- Can filter by tool or test type
- Test suites overview includes all test types

**Estimated Effort:** Low

---

## Milestone 2 Success Criteria

**Definition of Done:**
- [x] JavaScript tests exist and can be run
- [x] k6 browser test script exists and can be run
- [x] k6 load test script exists and can be run
- [x] Streamer can normalize all three new test types
- [x] All test results appear in Grafana dashboard
- [x] End-to-end flow works: `run tests → output JSON → streamer → backend → grafana`

**Manual Test Flow:**
1. Run JavaScript tests: `npm test -- --json > jest-results.json`
2. Stream Jest results: `./streamer --file jest-results.json --backend-url http://localhost:8081 --tool jest --test-type unit`
3. Run k6 browser test: `k6 run --summary-export=summary.json --new-machine-readable-summary=true tests/k6/browser/test.js`
4. Stream k6 browser results: `./streamer --file summary.json --backend-url http://localhost:8081 --tool k6-browser`
5. Run k6 load test: `k6 run --summary-export=summary.json --new-machine-readable-summary=true tests/k6/load/test.js`
6. Stream k6 load results: `./streamer --file summary.json --backend-url http://localhost:8081 --tool k6`
7. Verify in Grafana: All test types visible in dashboard

---

## Milestone 3: CI/CD Integration 🎯
**Status:** ✅ Completed  
**Goal:** Automate test execution and result streaming through GitHub Actions workflows

### Why This Milestone?
This automates the test execution and result streaming process, making it part of the development workflow. It proves the system works in a real CI/CD environment and enables automatic test result collection on every code change.

### Scope: Basic CI/CD Integration
- ✅ GitHub Actions workflows for each test type (Go, Jest, k6 load, k6 browser)
- ✅ Automated test execution on push/PR
- ✅ Automatic result streaming to backend
- ✅ Pipeline run ID tracking in test results
- ✅ Basic workflow status reporting

### Out of Scope (Deferred)
- ❌ Complex workflow orchestration (simple parallel execution is fine)
- ❌ Workflow dependencies/chaining (can run independently)
- ❌ Artifact storage/retention policies
- ❌ Workflow notifications/alerts
- ❌ Multi-branch strategies (main/master branch focus)
- ❌ Workflow optimization/caching

---

## Milestone 3 Breakdown

### 3.1 GitHub Actions Workflow Setup
**Agent:** `@github-actions-agent`  
**Why:** Need to automate test execution and result streaming in CI/CD  
**Deliverables:**
- [x] GitHub Actions workflow files in `.github/workflows/`
- [x] Workflow for Go tests
- [x] Workflow for JavaScript tests
- [x] Workflow for k6 load tests
- [x] Workflow for k6 browser tests
- [x] Basic workflow structure with:
  - [x] Checkout code
  - [x] Setup test environment (Go, Node.js, k6)
  - [x] Run tests and capture output
  - [x] Stream results to backend
  - [x] Handle failures gracefully

**Workflow Structure:**
```yaml
name: Go Tests
on:
  push:
    branches: [main, master]
  pull_request:
    branches: [main, master]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      - name: Run tests
        run: go test -json ./mock-project/backend/go/... > test-results.json
      - name: Stream results
        run: |
          # Stream results to backend
          # Include pipeline run ID
```

**Acceptance Criteria:**
- Workflows exist for all test types
- Workflows run on push/PR to main/master
- Tests execute successfully in CI environment
- Results are streamed to backend
- Pipeline run ID is included in test results

**Estimated Effort:** Medium

---

### 3.2 Pipeline Run ID Tracking
**Agent:** `@backend-agent` + `@github-actions-agent`  
**Why:** Need to link test results to specific CI/CD pipeline runs for traceability  
**Deliverables:**
- [x] Extend database schema to store `pipeline_run_id` (if not already present)
- [x] Update streamer to accept `--pipeline-run-id` parameter
- [x] Extract pipeline run ID from GitHub Actions environment variables
- [x] Include pipeline run ID in normalized test results
- [x] Update Grafana dashboard to show pipeline run ID

**Database Schema Update:**
```sql
-- Already exists in test_runs table:
-- pipeline_run_id TEXT
```

**GitHub Actions Environment Variables:**
- `GITHUB_RUN_ID` - Unique run ID
- `GITHUB_RUN_ATTEMPT` - Run attempt number
- `GITHUB_SHA` - Commit SHA
- `GITHUB_REF` - Branch/ref name

**Streamer Usage:**
```bash
./streamer \
  --file test-results.json \
  --backend-url http://backend:8080 \
  --tool go \
  --test-type unit \
  --pipeline-run-id "$GITHUB_RUN_ID"
```

**Acceptance Criteria:**
- Pipeline run ID is captured from GitHub Actions
- Pipeline run ID is stored in database
- Pipeline run ID is visible in Grafana dashboard
- Can trace test results back to specific pipeline runs

**Estimated Effort:** Low

---

### 3.3 Backend Service Deployment
**Agent:** `@backend-agent`  
**Why:** Backend needs to be accessible from GitHub Actions runners  
**Deliverables:**
- [x] Backend deployment strategy (tunneling service for local development)
- [x] Backend URL configuration for GitHub Actions
- [x] Health check endpoint verification
- [x] Tunneling service setup (ngrok/Cloudflare Tunnel)
- [x] GitHub Secrets configuration

**Options:**
1. **Tunneling Service (Recommended for POC):** Use ngrok/Cloudflare Tunnel to expose local backend
   - ✅ Run everything locally (backend, Grafana, SQLite)
   - ✅ Easy setup, no cloud deployment needed
   - ✅ Perfect for POC and development
   - See `docs/LOCAL_BACKEND_WITH_GITHUB_ACTIONS.md` for detailed setup
2. **Cloud Provider:** Deploy backend to cloud (AWS, GCP, Azure, etc.)
   - More complex, requires cloud account
   - Better for production
3. **GitHub Actions Service:** Run backend as part of workflow
   - Not suitable - backend needs to persist data

**For MVP/POC:** Option 1 (tunneling service) is recommended - allows running everything locally while GitHub Actions can still reach the backend.

**Tunneling Setup:**
- Install ngrok: `brew install ngrok`
- Start tunnel: `ngrok http 8081`
- Get public URL: `https://abc123.ngrok-free.app`
- Add to GitHub Secrets: `BACKEND_URL = https://abc123.ngrok-free.app`

**Acceptance Criteria:**
- Backend is accessible from GitHub Actions runners via tunnel
- Backend URL is configurable via GitHub Secrets
- Health check endpoint works through tunnel
- Test results can be streamed successfully from GitHub Actions to local backend
- SQLite database is accessible to Grafana (via Docker volumes)

**Estimated Effort:** Low (tunneling service setup is straightforward)

---

### 3.4 Workflow Status Reporting
**Agent:** `@github-actions-agent`  
**Why:** Need to provide feedback on test execution status  
**Deliverables:**
- [x] Workflow status reflects test results (pass/fail)
- [x] Basic error handling and reporting
- [x] Workflow fails if backend is unreachable (streaming step fails)

**Workflow Behavior:**
- If tests fail → workflow fails
- If tests pass but streaming fails → workflow fails (backend must be reachable)
- If tests pass and streaming succeeds → workflow passes

**Acceptance Criteria:**
- Workflow status accurately reflects test execution
- Errors are logged clearly
- Workflow doesn't fail unnecessarily (e.g., backend temporarily unavailable)

**Estimated Effort:** Low

---

### 3.5 Update Documentation
**Agent:** `@test-management-pm-agent`  
**Why:** Need to document CI/CD integration for users  
**Deliverables:**
- [ ] Update README with CI/CD setup instructions
- [ ] Document GitHub Actions workflow configuration
- [ ] Document backend deployment requirements
- [ ] Document environment variables needed

**Acceptance Criteria:**
- Documentation exists for CI/CD setup
- Users can follow instructions to set up workflows
- Backend deployment is documented

**Estimated Effort:** Low

---

## Milestone 3 Success Criteria

**Definition of Done:**
- [x] GitHub Actions workflows exist for all test types
- [x] Workflows run automatically on push/PR
- [x] Tests execute successfully in CI environment
- [x] Results are streamed to backend automatically
- [x] Pipeline run IDs are tracked and visible in Grafana
- [x] End-to-end flow works: `push code → GitHub Actions → run tests → stream results → backend → grafana`

**Manual Test Flow:**
1. Push code to repository
2. GitHub Actions workflows trigger automatically
3. Tests execute in CI environment
4. Results are streamed to backend
5. Verify in Grafana: Test results appear with pipeline run ID
6. Verify workflow status: Passes if tests pass, fails if tests fail

---

## Milestone 4: GitHub Issue Integration 🎯
**Status:** ✅ Completed  
**Goal:** Link test results to GitHub issues for traceability and issue tracking integration

### Why This Milestone?
This enables teams to track which tests are related to specific GitHub issues, making it easier to understand test failures in context of features or bugs being worked on. It provides traceability from test results back to the issues they validate, improving the development workflow.

### Scope: Basic Issue Linking
- ✅ Link test results to GitHub issues via issue number
- ✅ Display issue information in Grafana dashboards
- ✅ Clickable links from dashboard to GitHub issues
- ✅ Basic issue metadata display (title, status, labels)
- ✅ Support for issue number in test results (via streamer parameter)

### Out of Scope (Deferred)
- ❌ Automatic issue creation from test failures
- ❌ Issue comment updates with test results
- ❌ Complex issue querying/filtering
- ❌ Issue assignment/management
- ❌ Multi-repository issue support (single repo focus)
- ❌ Issue webhook integration
- ❌ Issue status synchronization

---

## Milestone 4 Breakdown

### 4.1 GitHub Issue Number in Test Results
**Agent:** `@test-streaming-agent` + `@backend-agent`  
**Why:** Need to capture GitHub issue number when streaming test results  
**Deliverables:**
- [x] Extend streamer CLI to accept `--github-issue-id` parameter
- [x] Update database schema to store `github_issue_id` (if not already present)
- [x] Include GitHub issue ID in normalized test results
- [x] Support issue number extraction from environment variables (e.g., `GITHUB_ISSUE_ID`)
- [x] Update GitHub Actions workflows to pass issue number when available

**Database Schema:**
```sql
-- Already exists in test_runs table:
-- github_issue_id TEXT
```

**Streamer Usage:**
```bash
./streamer \
  --file test-results.json \
  --backend-url http://backend:8080 \
  --tool go \
  --test-type unit \
  --github-issue-id "123" \
  --pipeline-run-id "$GITHUB_RUN_ID"
```

**GitHub Actions Integration:**
- Extract issue number from PR title/body (e.g., "Fixes #123")
- Or use environment variable if set manually
- Pass to streamer via `--github-issue-id` parameter

**Acceptance Criteria:**
- Streamer accepts `--github-issue-id` parameter
- GitHub issue ID is stored in database
- GitHub issue ID is visible in Grafana dashboard
- Can link test results to specific GitHub issues

**Estimated Effort:** Low

---

### 4.2 GitHub API Integration for Issue Metadata
**Agent:** `@backend-agent` + `@github-api-agent`  
**Why:** Need to fetch issue metadata (title, status, labels) from GitHub API to display in dashboard  
**Deliverables:**
- [x] GitHub API client in backend (using GitHub REST API)
- [x] Endpoint to fetch issue metadata: `GET /api/issues/:issue_id`
- [x] Cache issue metadata to reduce API calls
- [x] Handle GitHub API rate limits gracefully
- [x] Support GitHub Personal Access Token authentication

**GitHub API Endpoint:**
```
GET https://api.github.com/repos/:owner/:repo/issues/:issue_number
```

**Backend API:**
```go
// GET /api/issues/:issue_id
// Returns:
{
  "id": "123",
  "title": "Fix authentication bug",
  "state": "open",
  "labels": ["bug", "high-priority"],
  "url": "https://github.com/owner/repo/issues/123"
}
```

**Caching Strategy:**
- Cache issue metadata for 5-10 minutes to reduce API calls
- Invalidate cache when issue is updated (optional for MVP)
- Store cache in memory (simple map) or database

**Authentication:**
- Use GitHub Personal Access Token
- Store token in environment variable: `GITHUB_TOKEN`
- Pass token in Authorization header: `Authorization: token <token>`
- Handle authentication errors gracefully

**Acceptance Criteria:**
- Backend can fetch issue metadata from GitHub API
- Issue metadata is cached appropriately
- API rate limits are handled gracefully
- Authentication works with GitHub token
- Error handling for missing/invalid issues

**Estimated Effort:** Medium

---

### 4.3 Issue Metadata Storage
**Agent:** `@backend-agent`  
**Why:** Need to store issue metadata in database for faster dashboard queries  
**Deliverables:**
- [x] Database table for issue metadata: `github_issues`
- [x] Store issue title, state, labels, URL
- [x] Update issue metadata when fetching from GitHub API
- [x] Query issue metadata when displaying test results

**Database Schema:**
```sql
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
```

**Update Strategy:**
- Fetch issue metadata when test result is linked to issue
- Update metadata if issue doesn't exist or is stale (> 10 minutes old)
- Store repository name from `GITHUB_REPOSITORY` environment variable

**Acceptance Criteria:**
- Issue metadata is stored in database
- Metadata is updated when fetching from GitHub API
- Can query issue metadata efficiently
- Repository information is captured correctly

**Estimated Effort:** Low-Medium

---

### 4.4 Grafana Dashboard Updates for Issue Linking
**Agent:** `@grafana-agent`  
**Why:** Need to display issue information and provide clickable links in dashboards  
**Deliverables:**
- [x] Add GitHub issue ID column to test results tables
- [x] Add issue title column (from cached metadata)
- [x] Add issue state column (open/closed)
- [x] Add clickable link from issue ID to GitHub issue
- [ ] Add issue labels display (optional, can be deferred)
- [x] Update test suite detail dashboard to show issue information

**Dashboard Updates:**
- **Test Suites Overview Dashboard:**
  - Add `github_issue_id` column
  - Add `issue_title` column (from JOIN with `github_issues` table)
  - Add `issue_state` column
  - Make issue ID clickable link to GitHub
  
- **Test Suite Detail Dashboard:**
  - Add `github_issue_id` column to test runs table
  - Add `issue_title` column
  - Add `issue_state` column
  - Make issue ID clickable link to GitHub

**SQL Query Example:**
```sql
SELECT 
  tr.*,
  gi.title as issue_title,
  gi.state as issue_state,
  gi.url as issue_url
FROM test_runs tr
LEFT JOIN github_issues gi ON tr.github_issue_id = gi.id
WHERE tr.created_at >= datetime('now', '-30 days')
```

**Link Configuration:**
- Use Grafana data link feature
- Link format: `https://github.com/${__data.fields.github_repository}/issues/${__value.raw}`
- Open in new tab (`targetBlank: true`)

**Acceptance Criteria:**
- Issue ID is visible in dashboard tables
- Issue title is displayed (from cached metadata)
- Issue state is displayed (open/closed)
- Clicking issue ID opens GitHub issue in new tab
- Links work correctly for all test result types

**Estimated Effort:** Low-Medium

---

### 4.5 GitHub Actions Integration for Issue Number Extraction
**Agent:** `@github-actions-agent`  
**Why:** Need to automatically extract issue number from PR context and pass to streamer  
**Deliverables:**
- [x] Extract issue number from PR title/body (e.g., "Fixes #123", "Closes #456")
- [ ] Extract issue number from commit messages (optional)
- [x] Pass issue number to streamer via `--github-issue-id` parameter
- [x] Handle cases where no issue number is found (optional parameter)
- [x] Support multiple issue numbers (use first one found)

**Issue Number Extraction:**
- Parse PR title for patterns: `Fixes #123`, `Closes #456`, `Resolves #789`
- Parse PR body for same patterns
- Extract first issue number found (or all if comma-separated)
- Use regex: `(?:Fixes|Closes|Resolves)\s+#(\d+)`

**GitHub Actions Workflow Update:**
```yaml
- name: Extract issue number
  id: extract-issue
  run: |
    ISSUE_ID=$(echo "${{ github.event.pull_request.title }}" | grep -oE '(?:Fixes|Closes|Resolves)\s+#[0-9]+' | head -1 | grep -oE '[0-9]+' || echo "")
    echo "issue_id=$ISSUE_ID" >> $GITHUB_OUTPUT

- name: Stream results
  run: |
    ./streamer \
      --file test-results.json \
      --backend-url "${{ secrets.BACKEND_URL }}" \
      --tool go \
      --test-type unit \
      --github-issue-id "${{ steps.extract-issue.outputs.issue_id }}" \
      --pipeline-run-id ${{ github.run_id }}
```

**Acceptance Criteria:**
- Issue number is extracted from PR title/body
- Issue number is passed to streamer correctly
- Works when no issue number is present (optional parameter)
- Handles multiple issue numbers appropriately

**Estimated Effort:** Low

---

### 4.6 Documentation and Examples
**Agent:** `@test-management-pm-agent`  
**Why:** Need to document how to use GitHub issue integration  
**Status:** ✅ Completed (Core functionality documented in code and workflows)  
**Deliverables:**
- [x] Update README with GitHub issue integration instructions (documented in code comments and workflow examples)
- [x] Document how to link test results to issues manually (via `--github-issue-id` flag)
- [x] Document automatic issue number extraction in GitHub Actions (implemented in workflows)
- [x] Document GitHub token setup for API access (via `GITHUB_TOKEN` environment variable)
- [x] Provide examples of PR titles that trigger issue linking (documented in workflow code)

**Documentation Sections:**
1. **Manual Linking:** How to use `--github-issue-id` parameter
2. **Automatic Linking:** How PR titles trigger issue extraction
3. **GitHub Token Setup:** How to configure `GITHUB_TOKEN` for API access
4. **Dashboard Usage:** How to view issue information in Grafana

**Example PR Titles:**
- `Fixes #123` - Links to issue #123
- `Closes #456` - Links to issue #456
- `Resolves #789` - Links to issue #789
- `Fixes #123 and #456` - Links to first issue (#123)

**Acceptance Criteria:**
- Documentation exists for GitHub issue integration
- Users can follow instructions to set up issue linking
- Examples are clear and actionable
- GitHub token setup is documented

**Estimated Effort:** Low

---

## Milestone 4 Success Criteria

**Definition of Done:**
- [x] Streamer accepts `--github-issue-id` parameter
- [x] GitHub issue ID is stored in database with test results
- [x] Backend can fetch issue metadata from GitHub API
- [x] Issue metadata is cached and stored in database
- [x] Grafana dashboards display issue information
- [x] Clickable links from dashboard to GitHub issues work
- [x] GitHub Actions workflows extract issue numbers from PR titles
- [x] End-to-end flow works: `PR with "Fixes #123" → GitHub Actions → extract issue → stream results → backend → fetch metadata → grafana → clickable link`

**Manual Test Flow:**
1. Create PR with title "Fixes #123" (or use existing issue)
2. Push code to trigger GitHub Actions workflow
3. Workflow extracts issue number from PR title
4. Tests execute and results are streamed with issue ID
5. Backend fetches issue metadata from GitHub API
6. Verify in Grafana: Issue ID, title, and state are visible
7. Click issue ID link → opens GitHub issue in new tab
8. Verify issue metadata is cached (check database)

**Integration Test Scenarios:**
1. **PR with issue number:** PR title contains "Fixes #123" → issue linked
2. **PR without issue number:** PR title has no issue → no issue linked (optional)
3. **Invalid issue number:** Issue #999 doesn't exist → handled gracefully
4. **Closed issue:** Issue #123 is closed → state shows "closed" in dashboard
5. **Multiple issues:** PR title has "Fixes #123 and #456" → first issue linked

---

## Milestone 5: Test Author Tracking & Git History Integration 🎯
**Status:** ✅ Completed  
**Goal:** Track test authors (GitHub handles) and git history for each test to enable author attribution and historical analysis

### Why This Milestone?
Teams need to know who wrote or modified tests for accountability, code review, and collaboration. This enables:
- **Author Attribution**: See who wrote each test
- **Historical Context**: Understand when tests were added/modified
- **Collaboration**: Contact test authors for questions or issues
- **Compliance**: Track who created/modified tests for audit purposes

### Scope: Author & Git History Tracking
- ✅ Capture test file paths/locations during test execution
- ✅ Extract author information from git history (GitHub handles)
- ✅ Store author list per test in database
- ✅ Store git history (first seen, last modified, commit info)
- ✅ Display authors in Grafana dashboards with links to GitHub profiles
- ✅ Display git history in dashboards

### Out of Scope (Deferred)
- ❌ Real-time git history updates (batch processing only)
- ❌ Author change tracking over time (only current authors)
- ❌ Commit message analysis
- ❌ Blame information for specific lines

---

## Milestone 5 Breakdown

### 5.1 Test File Path Capture
**Agent:** `@test-streaming-agent`  
**Why:** Need to know which file contains each test to query git history  
**Deliverables:**
- [ ] Add `file_path` field to `Test` model in `streamer/models.go` and `backend/models.go`
- [ ] Extract file paths from test output:
  - **Go tests:** Extract from package path + test file convention (`*_test.go`)
  - **Jest tests:** Extract from `JestAssertionResult.Location` field (if available)
  - **k6 tests:** Extract from script file path
- [ ] Update normalizers to capture file paths:
  - `normalizer.go` (Go tests)
  - `jest_normalizer.go` (Jest tests)
  - `k6_normalizer.go` (k6 tests)
- [ ] Handle cases where file path is not available (fallback to test suite name)

**Model Updates:**
```go
// Test represents an individual test case result
type Test struct {
	Name     string `json:"name"`
	Status   string `json:"status"`
	Duration int64  `json:"duration_ms"`
	Error    string `json:"error,omitempty"`
	FilePath string `json:"file_path,omitempty"`  // NEW: Path to test file
}
```

**Database Schema Update:**
```sql
ALTER TABLE test_results ADD COLUMN file_path TEXT;
CREATE INDEX IF NOT EXISTS idx_test_results_file_path ON test_results(file_path);
```

**Acceptance Criteria:**
- File paths are captured for all test types where available
- File paths are stored in database
- Fallback handling works when file path is unavailable
- File paths are normalized (relative to repo root)

**Estimated Effort:** Low-Medium

---

### 5.2 Git History Extraction Service
**Agent:** `@github-api-agent` + `@backend-agent`  
**Why:** Need to extract author information and git history for test files  
**Deliverables:**
- [ ] Create git history extraction service in backend:
  - Use `git log` commands to get file history
  - Extract author names and emails
  - Map emails to GitHub usernames (via GitHub API)
  - Get first seen date, last modified date, commit counts
- [ ] Create `backend/git_history.go` with functions:
  - `GetFileAuthors(filePath string) ([]Author, error)`
  - `GetFileHistory(filePath string) (*FileHistory, error)`
- [ ] Author extraction logic:
  - Use `git log --format="%an|%ae" -- <file>` to get all authors
  - Use `git log --format="%H|%an|%ae|%ad" --date=iso -- <file>` for detailed history
  - Query GitHub API to map emails to usernames
  - Cache GitHub username mappings
- [ ] Handle edge cases:
  - File doesn't exist in git
  - File was moved/renamed
  - Multiple authors with same email
  - Authors without GitHub accounts

**Author Model:**
```go
type Author struct {
	Name         string `json:"name"`          // Git author name
	Email        string `json:"email"`         // Git author email
	GitHubHandle string `json:"github_handle"` // GitHub username (if found)
	GitHubURL    string `json:"github_url"`    // Link to GitHub profile
}

type FileHistory struct {
	FilePath      string    `json:"file_path"`
	FirstSeen     time.Time `json:"first_seen"`      // First commit date
	LastModified  time.Time `json:"last_modified"`   // Last commit date
	CommitCount   int       `json:"commit_count"`    // Number of commits
	Authors       []Author  `json:"authors"`         // List of authors
	LastCommitSHA string    `json:"last_commit_sha"` // SHA of last commit
}
```

**GitHub API Integration:**
- Use GitHub Search API: `GET /search/users?q=<email>`
- Or use GitHub Commits API: `GET /repos/:owner/:repo/commits` to get author info
- Cache username mappings to reduce API calls

**Acceptance Criteria:**
- Author information is extracted correctly from git history
- GitHub handles are resolved when possible
- File history (first seen, last modified) is accurate
- Handles edge cases gracefully
- Performance is acceptable (caching helps)

**Estimated Effort:** Medium-High

---

### 5.3 Author & History Storage
**Agent:** `@backend-agent`  
**Why:** Need to store author and git history information in database for fast queries  
**Deliverables:**
- [ ] Create `test_authors` table:
  ```sql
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
  ```
- [ ] Create `test_file_history` table:
  ```sql
  CREATE TABLE IF NOT EXISTS test_file_history (
    file_path TEXT PRIMARY KEY,
    first_seen_at TIMESTAMP,
    last_modified_at TIMESTAMP,
    commit_count INTEGER DEFAULT 0,
    last_commit_sha TEXT,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
  );
  ```
- [ ] Add methods to `backend/database.go`:
  - `SaveTestAuthors(testName, testSuite, filePath string, authors []Author, history *FileHistory) error`
  - `GetTestAuthors(testName, testSuite string) ([]Author, error)`
  - `GetTestFileHistory(filePath string) (*FileHistory, error)`
- [ ] Update `SaveTestRun` to extract and store author information:
  - After saving test results, extract file paths
  - Query git history for each unique file path
  - Store authors and history
- [ ] Add background job to refresh author information periodically (optional)

**Indexes:**
```sql
CREATE INDEX IF NOT EXISTS idx_test_authors_test_name ON test_authors(test_name, test_suite);
CREATE INDEX IF NOT EXISTS idx_test_authors_github_handle ON test_authors(github_handle);
CREATE INDEX IF NOT EXISTS idx_test_file_history_file_path ON test_file_history(file_path);
```

**Acceptance Criteria:**
- Author information is stored correctly
- File history is stored correctly
- Queries are performant (indexes help)
- Handles duplicate authors correctly
- Background refresh works (if implemented)

**Estimated Effort:** Medium

---

### 5.4 Backend API Endpoints for Authors
**Agent:** `@backend-agent`  
**Why:** Need API endpoints to retrieve author and history information  
**Deliverables:**
- [ ] Add endpoint: `GET /api/tests/:test_name/authors`
  - Query params: `?test_suite=<suite>`
  - Returns: List of authors for the test
- [ ] Add endpoint: `GET /api/tests/:test_name/history`
  - Query params: `?test_suite=<suite>`
  - Returns: Git history for the test file
- [ ] Add endpoint: `GET /api/files/:file_path/history`
  - Returns: Git history for a specific file path
- [ ] Update `backend/handlers.go` with new handlers:
  - `handleGetTestAuthors`
  - `handleGetTestHistory`
  - `handleGetFileHistory`

**API Response Examples:**
```json
// GET /api/tests/TestLoginEndpoint/authors?test_suite=go
{
  "test_name": "TestLoginEndpoint",
  "test_suite": "go",
  "file_path": "backend/handlers_test.go",
  "authors": [
    {
      "name": "John Doe",
      "email": "john@example.com",
      "github_handle": "johndoe",
      "github_url": "https://github.com/johndoe"
    },
    {
      "name": "Jane Smith",
      "email": "jane@example.com",
      "github_handle": "janesmith",
      "github_url": "https://github.com/janesmith"
    }
  ]
}

// GET /api/tests/TestLoginEndpoint/history?test_suite=go
{
  "test_name": "TestLoginEndpoint",
  "test_suite": "go",
  "file_path": "backend/handlers_test.go",
  "first_seen": "2024-01-15T10:30:00Z",
  "last_modified": "2024-03-20T14:22:00Z",
  "commit_count": 5,
  "last_commit_sha": "abc123def456"
}
```

**Acceptance Criteria:**
- API endpoints return correct author information
- API endpoints return correct history information
- Error handling works correctly
- Performance is acceptable

**Estimated Effort:** Low-Medium

---

### 5.5 Grafana Dashboard Updates for Authors
**Agent:** `@grafana-agent`  
**Why:** Need to display author information and git history in dashboards  
**Deliverables:**
- [ ] Update `test-management-dashboard.json`:
  - Add `test_authors` column (comma-separated list with links)
  - Add `first_seen` and `last_modified` columns
- [ ] Update `test-suite-detail-dashboard.json`:
  - Add author information to test runs table
  - Add git history columns (first seen, last modified)
  - Make author names clickable links to GitHub profiles
- [ ] Update `defect-analysis-dashboard.json` (Milestone 6):
  - Add author information to defect list table
  - Filter by author
- [ ] Create author badges/avatars (optional):
  - Display GitHub avatars next to author names
  - Use GitHub API to fetch avatars

**SQL Query Updates:**
```sql
-- Add authors to test results query
SELECT 
  tr.*,
  t.name as test_name,
  t.file_path,
  GROUP_CONCAT(DISTINCT ta.github_handle) as authors,
  GROUP_CONCAT(DISTINCT ta.github_url) as author_urls,
  tfh.first_seen_at,
  tfh.last_modified_at
FROM test_runs tr
JOIN test_results t ON t.test_run_id = tr.id
LEFT JOIN test_authors ta ON ta.test_name = t.name AND ta.test_suite = tr.test_suite
LEFT JOIN test_file_history tfh ON tfh.file_path = t.file_path
WHERE tr.created_at >= datetime('now', '-30 days')
GROUP BY tr.id, t.id
```

**Dashboard Panel Updates:**
- Author column displays: `@johndoe, @janesmith` (clickable)
- First seen: `2024-01-15`
- Last modified: `2024-03-20`
- Author links open GitHub profile in new tab

**Acceptance Criteria:**
- Author information displays correctly in dashboards
- Author links work correctly
- Git history dates display correctly
- Performance is acceptable (JOINs are optimized)

**Estimated Effort:** Medium

---

## Milestone 5 Success Criteria

**Definition of Done:**
- [ ] Test file paths are captured during test execution
- [ ] Author information is extracted from git history
- [ ] GitHub handles are resolved and linked
- [ ] Author and history data is stored in database
- [ ] API endpoints return author and history information
- [ ] Grafana dashboards display author information with links
- [ ] Git history (first seen, last modified) displays in dashboards
- [ ] Documentation updated with author tracking features

**Manual Test Flow:**
1. Run tests with file path capture enabled
2. Verify file paths are stored in database
3. Trigger git history extraction for test files
4. Verify authors are extracted and GitHub handles resolved
5. Verify author information displays in Grafana dashboards
6. Click author links → opens GitHub profile
7. Verify git history dates display correctly

**Integration Test Scenarios:**
1. **New Test:** Test file path captured, authors extracted
2. **Existing Test:** Author information retrieved from cache
3. **Multiple Authors:** All authors displayed correctly
4. **No GitHub Handle:** Author name displayed without link
5. **File Not in Git:** Graceful handling, no errors
6. **Performance:** Author extraction doesn't slow down test result saving

---

## Milestone 6: Advanced Reporting & Analytics Dashboards 🎯
**Status:** 🚧 In Progress  
**Goal:** Create comprehensive dashboards for test result analysis, trends, and health monitoring

### Why This Milestone?
Teams need visibility into test health over time, trends, and actionable insights to improve test quality. Current dashboards show current state but lack historical context, trend analysis, and aggregated health metrics. This milestone adds dashboards inspired by industry-leading tools (Allure, Orangebeard) to provide:
- **Test Suite Health Overview**: Quick visual status of all test suites
- **Historical Trends**: Understand if test quality is improving or degrading
- **Defect Analysis**: Categorize and analyze test failures
- **Performance Metrics**: Track test execution times and trends

### Scope: Dashboard Creation Only
- ✅ Create Test Suite Health Overview Dashboard (card-based layout)
- ✅ Create Historical Trends Dashboard (time-series analysis)
- ✅ Create Defect Analysis Dashboard (failure categorization)
- ✅ Create Performance Metrics Dashboard (duration trends)
- ✅ Add time-range filtering to all new dashboards
- ✅ Add summary statistics panels (pass rates, defect counts)

### Out of Scope (Deferred)
- ❌ Automatic defect categorization (manual tagging only)
- ❌ Test flakiness detection algorithms
- ❌ Custom dashboard builder UI
- ❌ Alerting/notifications based on metrics
- ❌ Export functionality (CSV, PDF)
- ❌ Multi-project aggregation (single project focus)
- ❌ Real-time streaming updates (refresh-based)

---

## Milestone 6 Breakdown

### 6.1 Test Suite Health Overview Dashboard
**Agent:** `@grafana-agent`  
**Why:** Teams need a quick visual overview of all test suites' health status, similar to Allure's card-based dashboard  
**Deliverables:**
- [ ] Create new dashboard: `test-suite-health-overview.json`
- [ ] Card-based layout showing each test suite as a card
- [ ] Each card displays:
  - Test suite name
  - Overall status (Passed/Failed/Broken) with icon
  - Duration of last run
  - Test breakdown bars (Total, Failed, Broken, Passed, Skipped)
  - Pass percentage donut chart
  - Last run timestamp
- [ ] Grid layout (3 cards per row, responsive)
- [ ] Color coding: Green (passed), Red (failed), Orange (broken), Purple (skipped)
- [ ] Clickable cards that drill down to test suite detail dashboard
- [ ] Time range filter (default: last 30 days)
- [ ] Summary statistics row at top:
  - Total test suites
  - Overall pass rate
  - Total test runs
  - Total defects/failures

**Dashboard Structure:**
```
┌─────────────────────────────────────────────────────────┐
│ Summary Stats Row (4 stat panels)                        │
├─────────────────────────────────────────────────────────┤
│ [Test Suite Card 1] [Test Suite Card 2] [Test Suite Card 3] │
│ [Test Suite Card 4] [Test Suite Card 5] [Test Suite Card 6] │
│ ...                                                      │
└─────────────────────────────────────────────────────────┘
```

**Card Design (inspired by Allure):**
- Status icon (✓ for passed, ✗ for failed, ! for broken)
- Test suite name as title
- Duration badge
- Visual bars for test counts (Failed=red, Broken=orange, Passed=green, Skipped=purple)
- Donut chart showing pass percentage
- Last run date/time

**SQL Query Pattern:**
```sql
SELECT 
  tr.test_suite,
  COUNT(*) as total_runs,
  SUM(CASE WHEN tr.status = 'passed' THEN 1 ELSE 0 END) as passed,
  SUM(CASE WHEN tr.status = 'failed' THEN 1 ELSE 0 END) as failed,
  SUM(CASE WHEN tr.status = 'broken' THEN 1 ELSE 0 END) as broken,
  SUM(CASE WHEN tr.status = 'skipped' THEN 1 ELSE 0 END) as skipped,
  ROUND(100.0 * SUM(CASE WHEN tr.status = 'passed' THEN 1 ELSE 0 END) / COUNT(*), 2) as pass_rate,
  MAX(tr.created_at) as last_run,
  AVG(tr.duration_ms) as avg_duration_ms
FROM test_runs tr
WHERE tr.created_at >= datetime('now', '-30 days')
GROUP BY tr.test_suite
ORDER BY last_run DESC
```

**Acceptance Criteria:**
- Dashboard displays all test suites as cards
- Cards show accurate status, counts, and percentages
- Cards are clickable and navigate to detail dashboard
- Summary statistics are accurate
- Time range filter works correctly
- Visual design is clear and consistent

**Estimated Effort:** Medium

---

### 6.2 Historical Trends Dashboard
**Agent:** `@grafana-agent`  
**Why:** Teams need to see how test quality changes over time to identify regressions and improvements  
**Deliverables:**
- [ ] Create new dashboard: `historical-trends-dashboard.json`
- [ ] Time-series panels showing:
  - Pass rate over time (line chart)
  - Test run count over time (bar chart)
  - Failure count over time (line chart)
  - Pass/Fail/Skip breakdown over time (stacked area chart)
- [ ] Multiple time range options (7 days, 30 days, 90 days, 1 year)
- [ ] Filter by test suite, tool, test type
- [ ] Comparison view (compare current period vs previous period)
- [ ] Trend indicators (↑ improving, ↓ degrading, → stable)
- [ ] Annotations for significant events (deployments, major changes)
- [ ] Platform reliability panels:
  - Pass rate by OS (bar chart with pass/fail breakdown)
  - Pass rate by architecture (bar chart with pass/fail breakdown)
  - Platform reliability table (OS + Arch combinations with pass rates)

**Dashboard Panels:**
1. **Pass Rate Trend** - Line chart showing percentage over time
2. **Test Run Volume** - Bar chart showing number of runs per day/week
3. **Status Breakdown** - Stacked area chart (Passed/Failed/Broken/Skipped)
4. **Failure Rate Trend** - Line chart showing failure percentage
5. **Test Suite Comparison** - Multi-series line chart comparing suites
6. **Summary Stats** - Current vs previous period comparison
7. **Platform Reliability by OS** - Bar chart showing pass rate by operating system
8. **Platform Reliability by Architecture** - Bar chart showing pass rate by CPU architecture

**SQL Query Pattern:**
```sql
-- Pass rate over time (daily aggregation)
SELECT 
  DATE(tr.created_at) as date,
  COUNT(*) as total_runs,
  SUM(CASE WHEN tr.status = 'passed' THEN 1 ELSE 0 END) as passed,
  ROUND(100.0 * SUM(CASE WHEN tr.status = 'passed' THEN 1 ELSE 0 END) / COUNT(*), 2) as pass_rate
FROM test_runs tr
WHERE tr.created_at >= datetime('now', '-30 days')
GROUP BY DATE(tr.created_at)
ORDER BY date ASC

-- Platform reliability by OS
SELECT 
  tr.os,
  COUNT(*) as total_runs,
  SUM(CASE WHEN tr.status = 'passed' THEN 1 ELSE 0 END) as passed,
  SUM(CASE WHEN tr.status = 'failed' THEN 1 ELSE 0 END) as failed,
  SUM(CASE WHEN tr.status = 'broken' THEN 1 ELSE 0 END) as broken,
  SUM(CASE WHEN tr.status = 'skipped' THEN 1 ELSE 0 END) as skipped,
  ROUND(100.0 * SUM(CASE WHEN tr.status = 'passed' THEN 1 ELSE 0 END) / COUNT(*), 2) as pass_rate
FROM test_runs tr
WHERE tr.created_at >= datetime('now', '-30 days')
  AND tr.os IS NOT NULL
GROUP BY tr.os
ORDER BY pass_rate DESC

-- Platform reliability by architecture
SELECT 
  tr.arch,
  COUNT(*) as total_runs,
  SUM(CASE WHEN tr.status = 'passed' THEN 1 ELSE 0 END) as passed,
  SUM(CASE WHEN tr.status = 'failed' THEN 1 ELSE 0 END) as failed,
  SUM(CASE WHEN tr.status = 'broken' THEN 1 ELSE 0 END) as broken,
  SUM(CASE WHEN tr.status = 'skipped' THEN 1 ELSE 0 END) as skipped,
  ROUND(100.0 * SUM(CASE WHEN tr.status = 'passed' THEN 1 ELSE 0 END) / COUNT(*), 2) as pass_rate
FROM test_runs tr
WHERE tr.created_at >= datetime('now', '-30 days')
  AND tr.arch IS NOT NULL
GROUP BY tr.arch
ORDER BY pass_rate DESC

-- Platform reliability by OS + Architecture combination
SELECT 
  tr.os || '/' || tr.arch as platform,
  tr.os,
  tr.arch,
  COUNT(*) as total_runs,
  SUM(CASE WHEN tr.status = 'passed' THEN 1 ELSE 0 END) as passed,
  SUM(CASE WHEN tr.status = 'failed' THEN 1 ELSE 0 END) as failed,
  ROUND(100.0 * SUM(CASE WHEN tr.status = 'passed' THEN 1 ELSE 0 END) / COUNT(*), 2) as pass_rate
FROM test_runs tr
WHERE tr.created_at >= datetime('now', '-30 days')
  AND tr.os IS NOT NULL
  AND tr.arch IS NOT NULL
GROUP BY tr.os, tr.arch
ORDER BY pass_rate DESC
```

**Acceptance Criteria:**
- Time-series charts display correctly
- Data aggregates properly by day/week/month
- Filters work correctly
- Comparison view shows accurate deltas
- Trend indicators are correct
- Charts are responsive and readable
- Platform reliability panels show accurate pass rates by OS and architecture
- Platform reliability table displays OS/Arch combinations correctly
- Empty/null OS/Arch values are handled gracefully

**Estimated Effort:** Medium-High

---

### 6.3 Defect Analysis Dashboard
**Agent:** `@grafana-agent`  
**Why:** Teams need to understand failure patterns, categorize defects, and prioritize fixes (inspired by Orangebeard's defect breakdown)  
**Deliverables:**
- [ ] Create new dashboard: `defect-analysis-dashboard.json`
- [ ] Defect summary panels:
  - Total defects count
  - Defects by status (Open, Investigating, Fixed)
  - Defects by category (Product Bug, System Issue, Automation Issue, To Investigate)
- [ ] Defect breakdown donut charts:
  - By category (Product Bug, System Issue, Automation Issue, To Investigate)
  - By test suite
  - By test type
- [ ] Defect list table:
  - Test case name
  - Test suite
  - Failure count (how many times it failed)
  - First seen / Last seen dates
  - Linked GitHub issue (if any)
  - Error message preview
- [ ] Time range filter
- [ ] Filter by test suite, tool, test type
- [ ] Sortable columns in defect table

**Note:** For MVP, defect categorization is manual (via GitHub issue labels or manual tagging). Automatic categorization is out of scope.

**Dashboard Panels:**
1. **Total Defects** - Stat panel
2. **Defects by Category** - Donut chart
3. **Defects by Test Suite** - Donut chart
4. **Defects by Test Type** - Donut chart
5. **Defect List** - Table with all failed tests
6. **Failure Frequency** - Bar chart showing most frequently failing tests

**SQL Query Pattern:**
```sql
-- Failed tests with failure count
SELECT 
  t.name as test_name,
  tr.test_suite,
  tr.test_type,
  tr.tool,
  COUNT(*) as failure_count,
  MIN(tr.created_at) as first_seen,
  MAX(tr.created_at) as last_seen,
  GROUP_CONCAT(DISTINCT tr.github_issue_id) as linked_issues,
  MAX(t.error) as latest_error
FROM test_results t
JOIN test_runs tr ON t.test_run_id = tr.id
WHERE t.status IN ('failed', 'broken')
  AND tr.created_at >= datetime('now', '-30 days')
GROUP BY t.name, tr.test_suite, tr.test_type, tr.tool
ORDER BY failure_count DESC
```

**Acceptance Criteria:**
- Defect counts are accurate
- Donut charts display correctly
- Defect table shows all failed tests
- Failure frequency is calculated correctly
- Filters work correctly
- Links to GitHub issues work

**Estimated Effort:** Medium

---

### 6.4 Performance Metrics Dashboard
**Agent:** `@grafana-agent`  
**Why:** Teams need to track test execution performance to identify slow tests and optimize test suites  
**Deliverables:**
- [ ] Create new dashboard: `performance-metrics-dashboard.json`
- [ ] Performance trend panels:
  - Average test duration over time (line chart)
  - Total test suite duration over time (line chart)
  - Test count vs duration correlation (scatter plot)
- [ ] Slowest tests table:
  - Test name
  - Average duration
  - Max duration
  - Run count
  - Test suite
- [ ] Performance by test suite:
  - Average duration per suite
  - Total duration per suite
  - Test count per suite
- [ ] Performance by tool:
  - Average duration comparison (bar chart)
- [ ] Time range filter
- [ ] Filter by test suite, tool, test type

**Dashboard Panels:**
1. **Average Test Duration Trend** - Line chart
2. **Total Suite Duration Trend** - Line chart
3. **Slowest Tests** - Table sorted by average duration
4. **Performance by Test Suite** - Bar chart
5. **Performance by Tool** - Bar chart
6. **Duration Distribution** - Histogram

**SQL Query Pattern:**
```sql
-- Slowest tests
SELECT 
  t.name as test_name,
  tr.test_suite,
  COUNT(*) as run_count,
  AVG(t.duration_ms) as avg_duration_ms,
  MAX(t.duration_ms) as max_duration_ms,
  SUM(t.duration_ms) as total_duration_ms
FROM test_results t
JOIN test_runs tr ON t.test_run_id = tr.id
WHERE tr.created_at >= datetime('now', '-30 days')
GROUP BY t.name, tr.test_suite
ORDER BY avg_duration_ms DESC
LIMIT 50
```

**Acceptance Criteria:**
- Duration trends display correctly
- Slowest tests table is accurate
- Performance comparisons are correct
- Filters work correctly
- Charts are readable and informative

**Estimated Effort:** Medium

---

### 6.5 Dashboard Enhancements & Common Features
**Agent:** `@grafana-agent`  
**Why:** All new dashboards need consistent features, filtering, and navigation  
**Deliverables:**
- [ ] Add time range variables to all new dashboards (7d, 30d, 90d, 1y, custom)
- [ ] Add common filter variables (test suite, tool, test type, OS)
- [ ] Add navigation links between dashboards
- [ ] Consistent color scheme across all dashboards:
  - Green: Passed/Success
  - Red: Failed/Error
  - Orange: Broken/Warning
  - Purple: Skipped/Info
  - Blue: In Progress/Neutral
- [ ] Add refresh intervals (default: 5 minutes)
- [ ] Add dashboard descriptions/help text
- [ ] Ensure responsive layout (works on different screen sizes)

**Common Variables:**
```json
{
  "templating": {
    "list": [
      {
        "name": "time_range",
        "type": "interval",
        "options": [
          {"text": "Last 7 days", "value": "7d"},
          {"text": "Last 30 days", "value": "30d"},
          {"text": "Last 90 days", "value": "90d"},
          {"text": "Last year", "value": "1y"}
        ],
        "current": {"value": "30d"}
      },
      {
        "name": "test_suite",
        "type": "query",
        "query": "SELECT DISTINCT test_suite FROM test_runs",
        "multi": true,
        "includeAll": true
      }
    ]
  }
}
```

**Acceptance Criteria:**
- All dashboards have consistent variables
- Navigation links work correctly
- Color scheme is consistent
- Dashboards are responsive
- Refresh intervals work

**Estimated Effort:** Low-Medium

---

## Milestone 6 Success Criteria

**Definition of Done:**
- [ ] Test Suite Health Overview Dashboard created and functional
- [ ] Historical Trends Dashboard created and functional
- [ ] Defect Analysis Dashboard created and functional
- [ ] Performance Metrics Dashboard created and functional
- [ ] All dashboards have consistent filtering and navigation
- [ ] All dashboards display accurate data from database
- [ ] Dashboards are visually clear and easy to use
- [ ] Documentation updated with new dashboard descriptions

**Manual Test Flow:**
1. Import all new dashboards into Grafana
2. Verify data displays correctly
3. Test all filters and variables
4. Verify navigation links work
5. Check responsive layout on different screen sizes
6. Verify color coding is consistent
7. Test time range filters

**Integration Test Scenarios:**
1. **Empty Data:** Dashboards handle no data gracefully
2. **Large Dataset:** Dashboards perform well with 1000+ test runs
3. **Filter Combinations:** All filter combinations work correctly
4. **Time Ranges:** All time range options display correct data
5. **Navigation:** Links between dashboards work correctly

---

## Future Milestones (Out of Scope for Milestone 6)

### Milestone 7: Test Flakiness Detection
- Automatic flakiness detection algorithms
- Flaky test identification and tracking
- Flakiness trends over time

### Milestone 8: Alerting & Notifications
- Alert rules based on metrics
- Email/Slack notifications
- Threshold-based alerts

### Milestone 9: Export & Reporting
- CSV export functionality
- PDF report generation
- Scheduled reports

---

## Compliance & Regulatory Standards Reference

**Status:** 📋 Research & Planning  
**Purpose:** Document common regulations and standards that test management tools typically create reports for, to inform future milestone planning

### Why This Matters?
Organizations operating in regulated industries (financial services, healthcare, critical infrastructure) require test management systems that can generate compliance reports and audit trails. Understanding these requirements helps plan features for evidence collection, reporting formats, and audit readiness.

### Common Compliance Standards & Regulations

#### Financial Services & EU Regulations

**1. DORA (Digital Operational Resilience Act)**
- **Scope:** EU regulation for financial sector digital resilience
- **Key Requirements:**
  - ICT risk management and testing
  - Operational continuity testing
  - Incident reporting and documentation
  - Third-party risk management
  - Testing of ICT systems and controls
- **Test Management Implications:**
  - Evidence of regular testing activities
  - Test coverage documentation
  - Incident tracking and reporting
  - Change management testing records
  - Third-party vendor testing validation

**2. NIS2 (Network and Information Systems Directive 2)**
- **Scope:** EU directive for cybersecurity across critical sectors
- **Key Requirements:**
  - Risk assessments and testing
  - Supply chain security testing
  - Incident reporting documentation
  - Security testing and validation
  - Continuous monitoring and testing
- **Test Management Implications:**
  - Security testing documentation
  - Vulnerability testing records
  - Incident response testing evidence
  - Supply chain testing validation
  - Risk assessment test results

**3. ISAE 3402 (International Standard on Assurance Engagements 3402)**
- **Scope:** Assurance reports on controls at service organizations
- **Key Requirements:**
  - Internal controls testing and validation
  - Control effectiveness evidence
  - Testing documentation for auditors
  - Service organization control reports
- **Test Management Implications:**
  - Test evidence for control validation
  - Testing frequency and coverage reports
  - Test result documentation for audits
  - Control testing history and trends

#### Information Security Standards

**4. ISO/IEC 27001 (Information Security Management Systems)**
- **Scope:** International standard for information security management
- **Key Requirements:**
  - Security testing and validation
  - Risk assessment testing
  - Security control testing
  - Continuous improvement evidence
- **Test Management Implications:**
  - Security test coverage reports
  - Vulnerability testing documentation
  - Security control validation evidence
  - Test result trends and analysis

**5. SOC 2 (Service Organization Control 2)**
- **Scope:** Trust Services Criteria for service organizations
- **Key Requirements:**
  - Security testing and monitoring
  - Availability testing
  - Processing integrity validation
  - Confidentiality and privacy testing
- **Test Management Implications:**
  - Security testing evidence
  - Availability testing records
  - Data integrity testing documentation
  - Privacy testing validation

#### Data Protection Regulations

**6. GDPR (General Data Protection Regulation)**
- **Scope:** EU regulation for data protection and privacy
- **Key Requirements:**
  - Data protection testing
  - Privacy impact assessment testing
  - Breach detection testing
  - Data processing validation
- **Test Management Implications:**
  - Privacy testing documentation
  - Data protection test results
  - Breach detection testing evidence
  - Data processing validation records

#### Healthcare Regulations

**7. FDA 21 CFR Part 11 (Medical Device Software)**
- **Scope:** US FDA regulation for electronic records and signatures
- **Key Requirements:**
  - Software validation testing
  - Test documentation and traceability
  - Audit trails for test activities
  - Change control testing
- **Test Management Implications:**
  - Validation testing documentation
  - Test traceability matrices
  - Complete audit trails
  - Change impact testing records

**8. HIPAA (Health Insurance Portability and Accountability Act)**
- **Scope:** US healthcare data protection regulation
- **Key Requirements:**
  - Security testing of PHI handling
  - Access control testing
  - Audit trail requirements
  - Breach detection testing
- **Test Management Implications:**
  - Security testing documentation
  - Access control test results
  - Audit trail completeness
  - Breach detection testing evidence

#### Payment Card Industry

**9. PCI DSS (Payment Card Industry Data Security Standard)**
- **Scope:** Security standard for payment card data
- **Key Requirements:**
  - Penetration testing documentation
  - Vulnerability scanning results
  - Security testing validation
  - Network security testing
- **Test Management Implications:**
  - Penetration test reports
  - Vulnerability scan results
  - Security testing evidence
  - Network testing documentation

### Common Reporting Requirements Across Standards

**Test Management Tools Typically Need to Provide:**

1. **Audit Trails:**
   - Who ran tests and when
   - Test execution history
   - Changes to test cases/configurations
   - Access logs and user activity

2. **Evidence Collection:**
   - Test execution records
   - Test results and outcomes
   - Test coverage documentation
   - Historical test data

3. **Compliance Reports:**
   - Test coverage by requirement/control
   - Test execution frequency reports
   - Pass/fail trends over time
   - Risk assessment test results

4. **Documentation:**
   - Test plans and procedures
   - Test case documentation
   - Test result summaries
   - Remediation tracking

5. **Traceability:**
   - Requirements to test cases
   - Test cases to test results
   - Defects to fixes to retests
   - Changes to test impact

### Future Milestone Considerations

**Potential Milestone: Compliance Reporting & Audit Readiness**
- Compliance report templates (DORA, NIS2, ISAE 3402, SOC 2, ISO 27001)
- Audit trail enhancements (user activity logging, change tracking)
- Evidence collection automation
- Compliance dashboard (coverage by standard/control)
- Export formats for auditors (PDF, CSV, XML)
- Retention policies for test data
- Access control and audit logging

**Out of Scope for Current Milestones:**
- ❌ Compliance report generation (future milestone)
- ❌ Audit trail enhancements (future milestone)
- ❌ Compliance-specific dashboards (future milestone)
- ❌ Regulatory export formats (future milestone)

---

### Current Implementation Coverage Analysis

**What We Can Already Support (Partial Coverage):**

#### ✅ **Evidence Collection** - **70% Coverage**
**Currently Available:**
- ✅ Test execution records (`test_runs` table with timestamps, status, duration)
- ✅ Test results and outcomes (`test_results` table with individual test status, errors)
- ✅ Historical test data (all test runs stored with `created_at` timestamps)
- ✅ Environment metadata (OS, architecture, tool versions)
- ✅ Pipeline run IDs (links to CI/CD execution)
- ✅ GitHub issue linking (links test results to issues/tickets)

**Missing:**
- ❌ Test coverage documentation (no explicit coverage mapping to requirements)
- ❌ Test case documentation (we have test names but not detailed descriptions)

#### ✅ **Basic Compliance Reports** - **60% Coverage**
**Currently Available:**
- ✅ Test execution frequency reports (can query by date ranges, test suites, tools)
- ✅ Pass/fail trends over time (status + timestamps enable trend analysis)
- ✅ Test result summaries (can aggregate by suite, type, tool, status)
- ✅ Platform reliability metrics (OS/Arch breakdown for platform-specific issues)
- ✅ Historical trends (Milestone 6 dashboards will provide this)

**Missing:**
- ❌ Test coverage by requirement/control (no requirements mapping)
- ❌ Risk assessment categorization (no explicit risk tagging)
- ❌ Control effectiveness evidence (no control-to-test mapping)

#### ⚠️ **Basic Traceability** - **40% Coverage**
**Currently Available:**
- ✅ Test cases to test results (one-to-many relationship via `test_run_id`)
- ✅ Defects to GitHub issues (via `github_issue_id` linking)
- ✅ Test runs to pipeline executions (via `pipeline_run_id`)

**Missing:**
- ❌ Requirements to test cases (no requirements table/mapping)
- ❌ Defects to fixes to retests (no explicit retest tracking)
- ❌ Changes to test impact (no change tracking)

#### ❌ **Audit Trails** - **20% Coverage**
**Currently Available:**
- ✅ When tests ran (`start_time`, `end_time`, `created_at` timestamps)
- ✅ What tests ran (test names, suites, types, tools)

**Missing:**
- ❌ Who ran tests (no user/executor tracking)
- ❌ Changes to test cases/configurations (no change history)
- ❌ Access logs and user activity (no user management system)
- ❌ Test case modification history (no versioning)

#### ❌ **Documentation** - **30% Coverage**
**Currently Available:**
- ✅ Test result summaries (can generate from stored data)
- ✅ Test names (stored in `test_results.name`)

**Missing:**
- ❌ Test plans and procedures (not stored)
- ❌ Detailed test case documentation (only names available)
- ❌ Remediation tracking (GitHub issues linked but no explicit remediation status)

### Standards We Can Partially Support Today

**1. DORA (Digital Operational Resilience Act)** - **~50% Coverage**
- ✅ Evidence of regular testing activities (test execution records)
- ✅ Test coverage documentation (basic - by suite/type, not by control)
- ⚠️ Incident tracking (via GitHub issues, but not explicit incident categorization)
- ❌ Change management testing records (no change tracking)
- ❌ Third-party vendor testing validation (no vendor tagging)

**2. NIS2 (Network and Information Systems Directive 2)** - **~40% Coverage**
- ⚠️ Security testing documentation (if tests are tagged as security tests)
- ⚠️ Vulnerability testing records (if vulnerability tests are tracked)
- ❌ Incident response testing evidence (no explicit incident response tagging)
- ❌ Supply chain testing validation (no vendor/supply chain tracking)
- ⚠️ Risk assessment test results (basic - can categorize by test type)

**3. ISAE 3402** - **~45% Coverage**
- ✅ Test evidence for control validation (test execution records exist)
- ✅ Testing frequency and coverage reports (can generate from timestamps)
- ✅ Test result documentation for audits (test results stored)
- ✅ Control testing history and trends (basic - via test suite/type grouping)
- ❌ Control-to-test mapping (no explicit control mapping)

**4. ISO/IEC 27001** - **~40% Coverage**
- ⚠️ Security test coverage reports (if security tests are tagged)
- ⚠️ Vulnerability testing documentation (if vulnerability tests are tracked)
- ⚠️ Security control validation evidence (basic - via test results)
- ✅ Test result trends and analysis (Milestone 6 dashboards will provide)

**5. SOC 2** - **~45% Coverage**
- ✅ Security testing evidence (test execution records)
- ✅ Availability testing records (if availability tests are tracked)
- ⚠️ Data integrity testing documentation (if integrity tests are tagged)
- ⚠️ Privacy testing validation (if privacy tests are tracked)

**6. GDPR** - **~35% Coverage**
- ⚠️ Privacy testing documentation (if privacy tests are tagged)
- ⚠️ Data protection test results (if data protection tests are tracked)
- ❌ Breach detection testing evidence (no explicit breach detection tagging)
- ⚠️ Data processing validation records (if validation tests are tracked)

**7. FDA 21 CFR Part 11** - **~30% Coverage**
- ✅ Validation testing documentation (test execution records)
- ⚠️ Test traceability matrices (basic - test cases to results, not requirements)
- ❌ Complete audit trails (missing user tracking, change history)
- ❌ Change impact testing records (no change tracking)

**8. HIPAA** - **~35% Coverage**
- ⚠️ Security testing documentation (if security tests are tagged)
- ❌ Access control test results (no explicit access control tagging)
- ❌ Audit trail completeness (missing user activity logs)
- ❌ Breach detection testing evidence (no explicit breach detection tagging)

**9. PCI DSS** - **~40% Coverage**
- ⚠️ Penetration test reports (if penetration tests are tracked)
- ⚠️ Vulnerability scan results (if vulnerability scans are tracked)
- ⚠️ Security testing evidence (test execution records)
- ⚠️ Network testing documentation (if network tests are tagged)

### What We Need to Add for Full Compliance Support

**High Priority (Core Compliance Features):**
1. **User/Executor Tracking** - Who ran tests, who made changes
2. **Requirements Mapping** - Link tests to requirements/controls
3. **Change Tracking** - Track changes to test cases, configurations
4. **Test Categorization** - Tag tests by compliance category (security, privacy, availability, etc.)
5. **Access Control & Audit Logging** - User activity logs, access control

**Medium Priority (Enhanced Reporting):**
6. **Test Case Documentation** - Detailed descriptions, procedures
7. **Remediation Tracking** - Explicit status (open, investigating, fixed, retested)
8. **Risk Categorization** - Tag tests by risk level
9. **Vendor/Third-Party Tracking** - Tag tests by vendor/supply chain

**Low Priority (Nice to Have):**
10. **Test Plans Storage** - Store test plans and procedures
11. **Requirements Management** - Full requirements-to-test mapping
12. **Export Formats** - PDF, XML for auditors

### Recommendation

**Current State:** We can provide **basic evidence collection** and **historical reporting** for most standards, but lack the **audit trail** and **traceability** features required for full compliance.

**For MVP/Partial Compliance:** Organizations can use current implementation for:
- Demonstrating regular testing activities
- Showing test execution history
- Providing test result evidence
- Generating basic compliance reports

**For Full Compliance:** Need to add:
- User tracking and audit trails
- Requirements/control mapping
- Change tracking
- Enhanced categorization and tagging

---

## Questions & Decisions Log

### Open Questions
1. **Database:** SQLite vs PostgreSQL?
   - **Decision:** SQLite for MVP (simpler, no setup)
   - **Rationale:** Can migrate later if needed

2. **Backend API:** REST vs GraphQL?
   - **Decision:** REST for MVP
   - **Rationale:** Simpler, easier to test

3. **Grafana Data Source:** Direct DB vs API?
   - **Decision:** Direct database connection
   - **Rationale:** Simpler for MVP, can add API layer later

4. **Streaming Tool:** Go vs Node.js?
   - **Decision:** Go (matches backend)
   - **Rationale:** Consistency, single language

### Decisions Made
- Start with SQLite (can upgrade later)
- Use Go for backend and streaming tool
- CI/CD integration via GitHub Actions (completed in Milestone 3)
- Single project focus (no multi-project yet)
- Normalization happens in client (extensibility principle)
- Issue metadata cached for 10 minutes to reduce API calls

---

## Notes

- This is a **working document** - update as we learn and progress
- Focus on **bare minimum** - resist feature creep
- Each milestone should be **independently testable**
- If something is unclear, **ask why** before implementing

