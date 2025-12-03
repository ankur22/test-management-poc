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
**Status:** Not Started  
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
- [ ] JavaScript tests exist and can be run
- [ ] k6 browser test script exists and can be run
- [ ] k6 load test script exists and can be run
- [ ] Streamer can normalize all three new test types
- [ ] All test results appear in Grafana dashboard
- [ ] End-to-end flow works: `run tests → output JSON → streamer → backend → grafana`

**Manual Test Flow:**
1. Run JavaScript tests: `npm test -- --json > jest-results.json`
2. Stream Jest results: `./streamer --file jest-results.json --backend-url http://localhost:8081 --tool jest --test-type unit`
3. Run k6 browser test: `k6 run --browser --out json=k6-browser-results.json tests/k6/browser/test.js`
4. Stream k6 browser results: `./streamer --file k6-browser-results.json --backend-url http://localhost:8081 --tool k6-browser --test-type browser`
5. Run k6 load test: `k6 run --out json=k6-load-results.json tests/k6/load/test.js`
6. Stream k6 load results: `./streamer --file k6-load-results.json --backend-url http://localhost:8081 --tool k6 --test-type load`
7. Verify in Grafana: All test types visible in dashboard

---

## Future Milestones (Out of Scope for Milestone 2)

### Milestone 3: CI/CD Integration
- GitHub Actions workflows
- Automated test execution
- Pipeline run linking

### Milestone 4: Additional Test Types
- Java tests
- Python pytest tests
- Other frameworks

### Milestone 5: GitHub Issue Integration
- Read GitHub issues
- Link issues to test results
- Navigate from dashboard to issues

### Milestone 6: Advanced Reporting
- Historical trends
- Test flakiness detection
- Performance metrics
- Custom dashboards

### Milestone 4: GitHub Issue Integration
- Read GitHub issues
- Link issues to test results
- Navigate from dashboard to issues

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

