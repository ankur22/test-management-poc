# Test Management System - Milestones & Implementation Plan

**Status:** Working Document - Updated as we progress  
**Goal:** Build a minimal viable test management system that aggregates, normalizes, and reports on test results

---

## Milestone 0: Foundation & Planning ✅
**Status:** In Progress  
**Goal:** Define MVP scope and create implementation plan

### Deliverables
- [x] Agent definitions created
- [x] Milestones document created
- [ ] MVP requirements finalized
- [ ] Tech stack decisions confirmed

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
- [ ] JavaScript test framework setup (Jest or similar)
- [ ] Tests for HTML page JavaScript functionality:
  - [ ] Submit button disabled when textbox is empty
  - [ ] Submit button enabled when textbox has value
  - [ ] Async POST request to /api/hello works
  - [ ] Greeting updates correctly on successful response
  - [ ] Error handling works correctly
- [ ] Tests output JSON format compatible with streamer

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
- [ ] k6 browser test script that:
  - [ ] Loads the HTML page
  - [ ] Verifies initial state (greeting shows "Hello World", submit button disabled)
  - [ ] Enters text in textbox
  - [ ] Verifies submit button becomes enabled
  - [ ] Clicks submit button
  - [ ] Verifies greeting updates to "Hello {value}"
  - [ ] Handles error cases (if backend is down)
- [ ] Test script outputs JSON format compatible with streamer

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
- [ ] k6 load test script that:
  - [ ] Tests GET / endpoint (HTML page)
  - [ ] Tests POST /api/hello endpoint
  - [ ] Uses minimal load (e.g., 5-10 VUs for 30 seconds - POC level)
  - [ ] Includes basic checks (status codes, response times)
- [ ] Test script outputs JSON format compatible with streamer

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
- [ ] Normalization logic for Jest JSON output
- [ ] Normalization logic for k6 browser JSON output
- [ ] Normalization logic for k6 load JSON output
- [ ] Update streamer CLI to support new test types:
  - [ ] `--tool jest` for JavaScript tests
  - [ ] `--tool k6-browser` for k6 browser tests
  - [ ] `--tool k6` for k6 load tests
- [ ] Ensure normalization happens in client (extensibility principle)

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
- [ ] Update dashboard to show test results by tool (go, jest, k6, k6-browser)
- [ ] Add filter/breakdown by test type (unit, browser, load)
- [ ] Ensure all test types are visible in test suites overview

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
**Status:** Not Started  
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
- [ ] GitHub Actions workflow files in `.github/workflows/`
- [ ] Workflow for Go tests
- [ ] Workflow for JavaScript tests
- [ ] Workflow for k6 load tests
- [ ] Workflow for k6 browser tests
- [ ] Basic workflow structure with:
  - [ ] Checkout code
  - [ ] Setup test environment (Go, Node.js, k6)
  - [ ] Run tests and capture output
  - [ ] Stream results to backend
  - [ ] Handle failures gracefully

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
- [ ] Extend database schema to store `pipeline_run_id` (if not already present)
- [ ] Update streamer to accept `--pipeline-run-id` parameter
- [ ] Extract pipeline run ID from GitHub Actions environment variables
- [ ] Include pipeline run ID in normalized test results
- [ ] Update Grafana dashboard to show pipeline run ID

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
- [ ] Backend deployment strategy (tunneling service for local development)
- [ ] Backend URL configuration for GitHub Actions
- [ ] Health check endpoint verification
- [ ] Tunneling service setup (ngrok/Cloudflare Tunnel)
- [ ] GitHub Secrets configuration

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
- [ ] Workflow status reflects test results (pass/fail)
- [ ] Basic error handling and reporting
- [ ] Workflow continues even if streaming fails (don't fail workflow on backend issues)

**Workflow Behavior:**
- If tests fail → workflow fails
- If tests pass but streaming fails → workflow passes but logs warning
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
- [ ] GitHub Actions workflows exist for all test types
- [ ] Workflows run automatically on push/PR
- [ ] Tests execute successfully in CI environment
- [ ] Results are streamed to backend automatically
- [ ] Pipeline run IDs are tracked and visible in Grafana
- [ ] End-to-end flow works: `push code → GitHub Actions → run tests → stream results → backend → grafana`

**Manual Test Flow:**
1. Push code to repository
2. GitHub Actions workflows trigger automatically
3. Tests execute in CI environment
4. Results are streamed to backend
5. Verify in Grafana: Test results appear with pipeline run ID
6. Verify workflow status: Passes if tests pass, fails if tests fail

---

## Milestone 4: GitHub Issue Integration 🎯
**Status:** Not Started  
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
- [ ] Extend streamer CLI to accept `--github-issue-id` parameter
- [ ] Update database schema to store `github_issue_id` (if not already present)
- [ ] Include GitHub issue ID in normalized test results
- [ ] Support issue number extraction from environment variables (e.g., `GITHUB_ISSUE_ID`)
- [ ] Update GitHub Actions workflows to pass issue number when available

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
- [ ] GitHub API client in backend (using GitHub REST API)
- [ ] Endpoint to fetch issue metadata: `GET /api/issues/:issue_id`
- [ ] Cache issue metadata to reduce API calls
- [ ] Handle GitHub API rate limits gracefully
- [ ] Support GitHub Personal Access Token authentication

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
- [ ] Database table for issue metadata: `github_issues`
- [ ] Store issue title, state, labels, URL
- [ ] Update issue metadata when fetching from GitHub API
- [ ] Query issue metadata when displaying test results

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
- [ ] Add GitHub issue ID column to test results tables
- [ ] Add issue title column (from cached metadata)
- [ ] Add issue state column (open/closed)
- [ ] Add clickable link from issue ID to GitHub issue
- [ ] Add issue labels display (optional, can be deferred)
- [ ] Update test suite detail dashboard to show issue information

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
- [ ] Extract issue number from PR title/body (e.g., "Fixes #123", "Closes #456")
- [ ] Extract issue number from commit messages (optional)
- [ ] Pass issue number to streamer via `--github-issue-id` parameter
- [ ] Handle cases where no issue number is found (optional parameter)
- [ ] Support multiple issue numbers (use first one found, or comma-separated)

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
**Deliverables:**
- [ ] Update README with GitHub issue integration instructions
- [ ] Document how to link test results to issues manually
- [ ] Document automatic issue number extraction in GitHub Actions
- [ ] Document GitHub token setup for API access
- [ ] Provide examples of PR titles that trigger issue linking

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
- [ ] Streamer accepts `--github-issue-id` parameter
- [ ] GitHub issue ID is stored in database with test results
- [ ] Backend can fetch issue metadata from GitHub API
- [ ] Issue metadata is cached and stored in database
- [ ] Grafana dashboards display issue information
- [ ] Clickable links from dashboard to GitHub issues work
- [ ] GitHub Actions workflows extract issue numbers from PR titles
- [ ] End-to-end flow works: `PR with "Fixes #123" → GitHub Actions → extract issue → stream results → backend → fetch metadata → grafana → clickable link`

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

## Future Milestones (Out of Scope for Milestone 4)

### Milestone 5: Advanced Reporting
- Historical trends
- Test flakiness detection
- Performance metrics
- Custom dashboards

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
- Manual execution for MVP (no CI/CD yet)
- Single project focus (no multi-project yet)

---

## Notes

- This is a **working document** - update as we learn and progress
- Focus on **bare minimum** - resist feature creep
- Each milestone should be **independently testable**
- If something is unclear, **ask why** before implementing

