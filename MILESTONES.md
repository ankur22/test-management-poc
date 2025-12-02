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
**Status:** Not Started  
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
- [ ] Simple Go application (e.g., REST API with 2-3 endpoints)
- [ ] Basic unit tests (5-10 tests, mix of pass/fail)
- [ ] Tests output JSON format (`go test -json`)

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
- [ ] Go HTTP server (single endpoint: `POST /test-results`)
- [ ] SQLite database (simple, no setup required)
- [ ] Database schema for normalized test results
- [ ] Basic API to query test results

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
- [ ] Command-line tool that reads JSON file (output from `go test -json`)
- [ ] Normalizes Go test format to backend schema
- [ ] Sends normalized data to backend API via POST
- [ ] Handles file read and network errors gracefully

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
- [ ] Normalization function for Go test JSON
- [ ] Maps Go test events to normalized schema
- [ ] Handles test start, pass, fail events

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
- [ ] Grafana dashboard JSON file
- [ ] Data source configured (PostgreSQL or direct SQLite)
- [ ] Basic panels:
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
- [ ] Go application with tests exists
- [ ] Tests can be run and output JSON to file
- [ ] Streaming tool reads JSON file and normalizes results
- [ ] Backend stores normalized results
- [ ] Grafana dashboard displays results
- [ ] End-to-end flow works: `go test -json > file.json → streamer → backend → grafana`

**Manual Test Flow:**
1. Run Go tests and output to JSON: `go test -json ./mock-project/backend/go/... > test-results.json`
2. Stream results from file: `./streamer --file test-results.json --backend-url http://localhost:8081 --tool go --test-type unit`
3. Verify backend: Check database has test results
4. View dashboard: Open Grafana and see test results

---

## Future Milestones (Out of Scope for MVP)

### Milestone 2: CI/CD Integration
- GitHub Actions workflows
- Automated test execution
- Pipeline run linking

### Milestone 3: Multiple Test Types
- Java tests
- JavaScript/Jest tests
- k6 load tests
- k6 browser tests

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

