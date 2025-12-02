# Research: Test Result Integration Patterns

Research on how Robot Framework, Allure Report, and Orangebeard.io handle test result ingestion from multiple formats.

---

## Overview: Two Main Integration Patterns

### Pattern 1: Listener-Based (Runtime Integration)
- **How it works:** Test frameworks execute with a listener/plugin that captures results in real-time
- **Integration point:** CI/CD pipeline or test execution command
- **Codebase changes:** Minimal to none - listeners are invoked at runtime
- **Examples:** Allure listeners, Orangebeard listeners

### Pattern 2: File-Based (Post-Execution Processing)
- **How it works:** Test frameworks output results to files (XML, JSON), then tools parse these files
- **Integration point:** CI/CD pipeline (post-test step) or standalone tool
- **Codebase changes:** None - works with existing test output formats
- **Examples:** JUnit XML parsing, Allure results directory

---

## 1. Allure Report

### Integration Method: **Listener-Based + File-Based Hybrid**

Allure uses a **two-phase approach**:

#### Phase 1: Result Collection (Listener-Based)
- Framework-specific listeners capture test execution events
- Listeners write results to `allure-results/` directory as JSON files
- Each test framework has its own listener:
  - `allure-robotframework` for Robot Framework
  - `allure-pytest` for pytest
  - `allure-junit` for JUnit/TestNG
  - Built-in support for NUnit, Mocha, etc.

#### Phase 2: Report Generation (File-Based)
- `allure generate` command reads JSON files from `allure-results/`
- Generates HTML report from aggregated results

### Supported Formats

**Native Support (via listeners):**
- Robot Framework → `allure-robotframework` listener
- pytest → `allure-pytest` plugin
- JUnit/TestNG → `allure-junit` adapter
- NUnit → Built-in support
- Mocha/Jest → Built-in support
- Cucumber → `allure-cucumber` adapter

**File Format:**
- Allure stores results as **JSON files** in `allure-results/` directory
- Each test execution creates multiple JSON files:
  - `*-result.json` - Test execution results
  - `*-container.json` - Test suite containers
  - `*-attachment.json` - Attachments (screenshots, logs)

### Integration Points

**CI/CD Integration (Recommended):**
```yaml
# GitHub Actions example
- name: Run tests with Allure
  run: |
    pytest --alluredir=allure-results tests/
    # or
    robot --listener allure_robotframework tests/

- name: Generate Allure report
  run: allure generate allure-results -o allure-report

- name: Publish Allure report
  uses: actions/upload-artifact@v3
  with:
    name: allure-report
    path: allure-report/
```

**Codebase Integration:**
- Minimal changes needed
- Add listener/plugin to test execution command
- Can be done via `pytest.ini`, `robot.ini`, or command-line flags

### Key Insights
- ✅ **No codebase changes required** - listeners are runtime additions
- ✅ **Works with existing test output** - can also parse JUnit XML if needed
- ✅ **CI/CD friendly** - results are files that can be archived/uploaded
- ✅ **Framework agnostic** - each framework has its own adapter

---

## 2. Orangebeard.io

### Integration Method: **Listener-Based (Real-Time Streaming)**

Orangebeard uses **real-time streaming** via listeners that send results to their API during test execution.

#### How It Works
1. Install framework-specific listener package
2. Configure `orangebeard.json` with API credentials
3. Run tests with listener attached
4. Listener streams results to Orangebeard API in real-time

### Supported Formats

**Native Support (via listeners):**
- Robot Framework → `orangebeard-robotframework`
- pytest → `orangebeard-pytest`
- JUnit/TestNG → `orangebeard-junit`
- Cucumber → `orangebeard-cucumber`
- Playwright → `orangebeard-playwright`
- Selenium → `orangebeard-selenium`

**API Format:**
- Results are sent via **REST API** to Orangebeard endpoints
- Data format is JSON, normalized by the listener
- Listeners handle framework-specific format conversion

### Integration Points

**CI/CD Integration (Primary Method):**
```yaml
# GitHub Actions example
- name: Install Orangebeard listener
  run: pip install orangebeard-robotframework

- name: Configure Orangebeard
  run: |
    echo '{
      "endpoint": "https://app.orangebeard.io/org",
      "token": "${{ secrets.ORANGEBEARD_TOKEN }}",
      "project": "MyProject"
    }' > orangebeard.json

- name: Run tests with Orangebeard
  run: robot --listener orangebeard_robotframework.listener tests/
```

**Codebase Integration:**
- Can add listener configuration to codebase for local testing
- Configuration file (`orangebeard.json`) can be committed (without tokens)
- Tokens stored as CI/CD secrets

### Key Insights
- ✅ **No codebase changes required** - listeners are runtime additions
- ✅ **Real-time streaming** - results appear immediately during test execution
- ✅ **CI/CD optimized** - designed for pipeline integration
- ✅ **Centralized** - all results go to Orangebeard platform
- ⚠️ **Requires API access** - needs network connection during test execution

---

## 3. Robot Framework (as a Test Framework)

### Output Formats

Robot Framework can output test results in multiple formats:

1. **XML (default):** `output.xml` - Comprehensive test execution data
2. **HTML:** `report.html` - Human-readable report
3. **JSON:** `output.json` - Machine-readable format
4. **XUnit XML:** `xunit.xml` - JUnit-compatible format

### Integration Patterns

**Pattern A: Listener-Based**
```bash
robot --listener allure_robotframework tests/
robot --listener orangebeard_robotframework.listener tests/
```

**Pattern B: File-Based (Post-Processing)**
```bash
# Generate results
robot --outputdir results tests/

# Parse output.xml and send to reporting tool
python parse_robot_results.py results/output.xml
```

### Key Insights
- ✅ **Multiple output formats** - XML, JSON, HTML, XUnit
- ✅ **Listener support** - Can attach multiple listeners
- ✅ **Post-processing friendly** - Output files can be parsed later

---

## Comparison Table

| Tool | Integration Method | Data Format | Integration Point | Codebase Changes |
|------|------------------|-------------|-------------------|------------------|
| **Allure Report** | Listener → JSON files → Report generation | JSON files in `allure-results/` | CI/CD (test execution + post-step) | None |
| **Orangebeard.io** | Listener → API streaming | JSON via REST API | CI/CD (test execution) | None |
| **Robot Framework** | Output files (XML/JSON) | XML, JSON, HTML, XUnit | CI/CD (post-test step) | None |

---

## Implications for Our System

### Recommended Approach: **File-Based JSON for MVP (Milestone 1)**

**Decision:** Start with file-based JSON ingestion for Milestone 1, add streaming later if needed.

**Why File-Based for MVP:**
- ✅ **Simpler implementation** - No stdin handling, buffering, or real-time processing
- ✅ **Easier debugging** - Can inspect JSON files before sending to backend
- ✅ **Simpler backend** - Standard POST endpoint with JSON body (no streaming connections)
- ✅ **Better error handling** - Can validate file before processing
- ✅ **Follows MVP principle** - Bare minimum that works, can enhance later
- ✅ **Proven pattern** - Similar to Allure's file-based approach

**Future Enhancement:** Add stdin streaming support after MVP is validated (Pattern 2 below)

### Two Patterns (MVP vs Future)

#### Pattern 1: File-Based JSON (Milestone 1 - Recommended)
- Test framework outputs JSON file (`go test -json > results.json`)
- Streaming tool reads JSON file, normalizes, sends to backend API
- Runs in CI/CD pipeline as post-execution step
- **Similar to:** Allure's file-based approach
- **Why:** Simplest MVP implementation

#### Pattern 2: Real-Time Streaming (Future Enhancement)
- Command-line tool reads test output from stdin
- Normalizes format and streams to backend API in real-time
- Runs in CI/CD pipeline during test execution
- **Similar to:** Orangebeard listener pattern
- **Why:** Can add later if real-time results are needed

### Integration Points

**For Milestone 1 (Go Tests) - File-Based:**
```bash
# Step 1: Run tests and output to JSON file
go test -json ./mock-project/backend/go/... > test-results.json

# Step 2: Stream normalized results to backend
./streamer --file test-results.json --backend-url http://localhost:8081 --tool go --test-type unit
```

**Future (Multiple Frameworks):**
- Each framework outputs its native format (JSON, XML, etc.)
- Streaming tool normalizes to our schema
- Backend stores normalized results
- Grafana visualizes from normalized data

**Future Enhancement (Real-Time Streaming):**
```bash
# If we add stdin support later
go test -json ./... | ./streamer --backend-url http://localhost:8081 --tool go
```

### Key Design Decisions for Milestone 1

1. **Streaming Tool:** File-based JSON reader (simpler than stdin)
2. **Normalization:** Happens in streaming tool (like Allure adapters)
3. **Storage:** Backend API receives normalized JSON via POST (standard HTTP)
4. **No Codebase Changes:** Tests run normally, output JSON, tool processes file
5. **CI/CD Integration:** Post-execution step that reads JSON file and sends to backend

---

## References

- [Allure Report Documentation](https://allurereport.org/docs/)
- [Orangebeard.io Documentation](https://docs.orangebeard.io/)
- [Robot Framework Reporting](https://docs.robotframework.org/docs/reporting_test_results/)

---

## Next Steps

1. **Milestone 1:** Implement file-based JSON ingestion for Go tests
   - Tool reads JSON file from `go test -json` output
   - Normalizes to our schema
   - Sends normalized JSON to backend API via POST
   - Simplest MVP approach

2. **Future Enhancements:**
   - Add stdin streaming support (if real-time results needed)
   - Add support for other formats:
     - JUnit XML (common format, many tools output this)
     - Framework-specific JSON formats (Jest, pytest, etc.)
   - Batch processing for multiple test result files

3. **MVP Focus:** File-based JSON ingestion is the simplest path to a working system

