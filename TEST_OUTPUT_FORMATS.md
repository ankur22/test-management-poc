# Test Output Formats - JSON File Generation Guide

**Status:** Research Document  
**Purpose:** Document how JavaScript (Jest), k6 load, and k6 browser tests can output JSON files for ingestion by the streaming tool  
**Pattern:** File-based JSON ingestion (same as Go tests in Milestone 1)

---

## Overview

This document details how to generate JSON output files from three test types:
1. **JavaScript Unit Tests (Jest)** - Tests for HTML page JavaScript functionality
2. **k6 Load Tests** - Backend load/performance testing
3. **k6 Browser Tests** - Frontend end-to-end testing

All follow the same pattern as Go tests: **run tests → output JSON file → streamer reads file → normalize → send to backend**

---

## 1. JavaScript Unit Tests (Jest)

### Test Target
JavaScript functionality in the HTML page served by the Go server:
- Submit button enable/disable logic
- Async POST request to `/api/hello`
- Greeting text update on success
- Error handling

### Framework
**Jest** - Popular JavaScript testing framework with built-in JSON reporter

### Installation & Setup

```bash
# Initialize npm project (if not already done)
cd mock-project/tests/javascript
npm init -y

# Install Jest
npm install --save-dev jest

# Install jsdom for DOM testing (since we're testing HTML page functionality)
npm install --save-dev jest-environment-jsdom
```

### Configuration (`package.json`)

```json
{
  "scripts": {
    "test": "jest",
    "test:json": "jest --json --outputFile=jest-results.json"
  },
  "jest": {
    "testEnvironment": "jsdom",
    "testMatch": ["**/*.test.js"],
    "collectCoverage": false
  }
}
```

### Running Tests & Generating JSON

```bash
# Run tests and output JSON to file
npm run test:json

# Or directly:
jest --json --outputFile=jest-results.json

# Output file: jest-results.json
```

### Jest JSON Output Format

Jest outputs a single JSON object (not JSONL like Go):

```json
{
  "numFailedTests": 0,
  "numFailedTestSuites": 0,
  "numPassedTests": 5,
  "numPassedTestSuites": 1,
  "numPendingTests": 0,
  "numPendingTestSuites": 0,
  "numRuntimeErrorTestSuites": 0,
  "numTodoTests": 0,
  "numTotalTests": 5,
  "numTotalTestSuites": 1,
  "openHandles": [],
  "snapshot": {
    "added": 0,
    "didUpdate": false,
    "failure": false,
    "filesAdded": 0,
    "filesRemoved": 0,
    "filesRemoved": 0,
    "filesUnmatched": 0,
  },
  "startTime": 1704110400000,
  "success": true,
  "testResults": [
    {
      "assertionResults": [
        {
          "ancestorTitles": [],
          "duration": 15,
          "failureMessages": [],
          "fullName": "submit button is disabled when textbox is empty",
          "location": null,
          "status": "passed",
          "title": "submit button is disabled when textbox is empty"
        },
        {
          "ancestorTitles": [],
          "duration": 12,
          "failureMessages": [],
          "fullName": "submit button is enabled when textbox has value",
          "location": null,
          "status": "passed",
          "title": "submit button is enabled when textbox has value"
        },
        {
          "ancestorTitles": [],
          "duration": 45,
          "failureMessages": [],
          "fullName": "async POST request updates greeting on success",
          "location": null,
          "status": "passed",
          "title": "async POST request updates greeting on success"
        }
      ],
      "endTime": 1704110401072,
      "message": "",
      "name": "/path/to/mock-project/tests/javascript/html-page.test.js",
      "startTime": 1704110400000,
      "status": "passed",
      "summary": ""
    }
  ],
  "wasInterrupted": false
}
```

### Key Fields for Normalization

- **Test Suite:** Extract from `testResults[].name` (filename without path/ext)
- **Start Time:** `startTime` (milliseconds since epoch)
- **End Time:** `endTime` from last test result
- **Duration:** `endTime - startTime` (milliseconds)
- **Overall Status:** `success` → "passed" or "failed"
- **Individual Tests:** `testResults[].assertionResults[]`
  - Name: `fullName` or `title`
  - Status: `status` ("passed", "failed", "pending")
  - Duration: `duration` (milliseconds)
  - Error: `failureMessages[]` (array, join for failed tests)

### Example Test File Structure

```javascript
// mock-project/tests/javascript/html-page.test.js
describe('HTML Page JavaScript', () => {
  test('submit button is disabled when textbox is empty', () => {
    // Test implementation
  });

  test('submit button is enabled when textbox has value', () => {
    // Test implementation
  });

  test('async POST request updates greeting on success', async () => {
    // Test implementation
  });
});
```

### Normalization Mapping

**Jest JSON → Normalized Schema:**
- `test_suite`: Extract from test file name (e.g., "html-page")
- `tool`: "jest"
- `test_type`: "unit"
- `status`: Map `success` boolean → "passed"/"failed"
- `start_time`: Convert `startTime` (ms) to ISO timestamp
- `end_time`: Convert `endTime` (ms) to ISO timestamp
- `duration_ms`: `endTime - startTime`
- `tests[]`: Map `assertionResults[]` to `Test[]` array

---

## 2. k6 Load Test

### Test Target
Backend server endpoints under load:
- GET `/` (HTML page)
- POST `/api/hello` (API endpoint)
- Minimal load (5-10 VUs for 30 seconds - POC level)

### Framework
**k6** - Load testing tool with JSON output support

### Installation

```bash
# Install k6 (macOS)
brew install k6

# Or download from https://k6.io/docs/getting-started/installation/
```

### Test Script Location
`mock-project/tests/k6/load/backend-load.js`

### Running Tests & Generating JSON

```bash
# Run k6 load test with summary export (official, though undocumented, way)
k6 run --summary-export=summary.json --new-machine-readable-summary=true mock-project/tests/k6/load/backend-load.js

# Output file: summary.json
```

**Important:** k6 uses the `--summary-export` flag with `--new-machine-readable-summary=true` to generate JSON output. This is the official (though undocumented) way and does not require `handleSummary()`. The `--out json=` flag outputs metrics in JSON Lines format (for real-time streaming), not test results summary.

### k6 JSON Output Format (via --summary-export)

k6 outputs a single JSON object via `--summary-export` with the following structure. Custom metrics (test suite name, start/end times, pass/fail) are included in the `results.metrics[]` array:

```json
{
  "config": {
    "duration": 30.5,
    "execution": "local",
    "script": "..."
  },
  "metadata": {
    "generated_at": "2025-12-03T11:11:46.051889Z",
    "k6_version": "1.4.1"
  },
  "results": {
    "checks": {
      "metrics": [],
      "results": []
    },
    "metrics": [
      {
        "contains": "default",
        "name": "testsuite_name_backend_load",
        "type": "gauge",
        "values": {
          "value": 1,
          "min": 1,
          "max": 1
        }
      },
      {
        "contains": "default",
        "name": "testname_backend_load_test",
        "type": "gauge",
        "values": {
          "value": 1,
          "min": 1,
          "max": 1
        }
      },
      {
        "contains": "default",
        "name": "testtype_load",
        "type": "gauge",
        "values": {
          "value": 1,
          "min": 1,
          "max": 1
        }
      },
      {
        "contains": "default",
        "name": "start_time",
        "type": "gauge",
        "values": {
          "value": 1704110400000,
          "min": 1704110400000,
          "max": 1704110400000
        }
      },
      {
        "contains": "default",
        "name": "end_time",
        "type": "gauge",
        "values": {
          "value": 1704110430000,
          "min": 1704110430000,
          "max": 1704110430000
        }
      },
      {
        "contains": "default",
        "name": "pass",
        "type": "gauge",
        "values": {
          "value": 1,
          "min": 1,
          "max": 1
        }
      },
      {
        "contains": "time",
        "name": "http_req_duration",
        "type": "trend",
        "values": {
          "avg": 45.2,
          "min": 12.5,
          "max": 234.8,
          "med": 38.1,
          "p90": 89.3,
          "p95": 120.5
        }
      },
      {
        "contains": "default",
        "name": "http_reqs",
        "type": "counter",
        "values": {
          "count": 150,
          "rate": 5.0
        }
      },
      {
        "contains": "default",
        "name": "checks",
        "type": "rate",
        "values": {
          "rate": 1.0,
          "passes": 300,
          "fails": 0
        }
      },
      {
        "contains": "default",
        "name": "vus",
        "type": "gauge",
        "values": {
          "value": 10,
          "min": 1,
          "max": 10
        }
      },
      {
        "contains": "default",
        "name": "vus_max",
        "type": "gauge",
        "values": {
          "value": 10,
          "min": 1,
          "max": 10
        }
      },
      {
        "contains": "time",
        "name": "iteration_duration",
        "type": "trend",
        "values": {
          "avg": 120.5,
          "min": 45.2,
          "max": 350.8,
          "med": 100.0,
          "p90": 200.0,
          "p95": 250.0
        }
      }
    ]
  },
  "version": "1.0.0"
}
```

**Key Structure:**
- `config` - Test configuration including `duration` (seconds), `execution`, and `script` content
- `metadata` - Test metadata including `generated_at` (ISO timestamp) and `k6_version`
- `results` - Test results containing:
  - `checks` - Check results (empty arrays in this format)
  - `metrics[]` - Array of all collected metrics, including:
    - **Custom metrics** (if added to script):
      - `testsuite_name_<suite_name>` - Test suite identifier (e.g., `testsuite_name_quickpizza`)
      - `testname_<test_name>` - Individual test name identifier (e.g., `testname_click_pizza_please`)
      - `testtype_<type>` - Test type identifier (e.g., `testtype_frontend`, `testtype_load`, `testtype_functional`)
      - `start_time` - Test start timestamp (milliseconds since epoch)
      - `end_time` - Test end timestamp (milliseconds since epoch)
      - `pass` - Pass indicator (value: 1 if passed)
      - `fail` - Fail indicator (value: 1 if failed)
    - **Built-in metrics**: http_req_duration, checks, vus, iteration_duration, etc.
- `version` - JSON format version

### Example k6 Load Test Script

```javascript
// mock-project/tests/k6/load/backend-load.js
import http from 'k6/http';
import { check } from 'k6';
import { Gauge } from 'k6/metrics';

// Custom metrics to track test suite name, test name, test type, start/end times, and pass/fail status
const testSuiteName = new Gauge('testsuite_name_backend_load');
const testName = new Gauge('testname_backend_load_test');
const testType = new Gauge('testtype_load');
const startTime = new Gauge('start_time');
const endTime = new Gauge('end_time');
const pass = new Gauge('pass');
const fail = new Gauge('fail');

export const options = {
  vus: 10,        // 10 virtual users (POC level)
  duration: '30s', // 30 seconds
};

export default function () {
  // Record test suite name, test name, test type, and start time
  testSuiteName.add(true);
  testName.add(true);
  testType.add(true); // Metric name encodes test type: 'testtype_load', 'testtype_browser', 'testtype_frontend', etc.
  startTime.add(Date.now());

  try {
    // Test GET /
    const homeRes = http.get('http://localhost:8081/');
    check(homeRes, {
      'homepage status is 200': (r) => r.status === 200,
      'homepage response time < 500ms': (r) => r.timings.duration < 500,
    });

    // Test POST /api/hello
    const apiRes = http.post(
      'http://localhost:8081/api/hello',
      JSON.stringify({ value: 'k6-test' }),
      { headers: { 'Content-Type': 'application/json' } }
    );
    check(apiRes, {
      'api status is 200': (r) => r.status === 200,
      'api response time < 500ms': (r) => r.timings.duration < 500,
    });

    // Record pass status
    pass.add(true);
  } catch (error) {
    // Record fail status
    fail.add(true);
  } finally {
    // Record end time
    endTime.add(Date.now());
  }
}
```

**Key Points:**
- **Custom Metrics:** Use `Gauge` metrics to track test suite name, test name, start time, end time, and pass/fail status
- **Test Suite Name:** Create a gauge with naming pattern `testsuite_name_<suite_name>` (e.g., `testsuite_name_backend_load`)
- **Test Name:** Create a gauge with naming pattern `testname_<test_name>` (e.g., `testname_backend_load_test`)
- **Start/End Times:** Use `Date.now()` to record timestamps in milliseconds since epoch
- **Pass/Fail Status:** Track overall test status using `pass` and `fail` gauges
- **Command:** Use `k6 run --summary-export=summary.json --new-machine-readable-summary=true` to generate JSON output (no `handleSummary()` needed)

### Key Fields for Normalization

- **Test Suite:** Extract from `results.metrics[]` array - find metric with `name` starting with `testsuite_name_` (e.g., "backend_load" from `testsuite_name_backend_load`)
- **Start Time:** From `results.metrics[]` - find metric with `name: "start_time"`, use `values.value` (milliseconds since epoch)
- **End Time:** From `results.metrics[]` - find metric with `name: "end_time"`, use `values.value` (milliseconds since epoch)
- **Duration:** Calculate `end_time - start_time` (milliseconds), or use `config.duration` converted to milliseconds
- **Overall Status:** Based on custom metrics or checks:
  - If `pass` metric exists and `values.value === 1` → "passed"
  - If `fail` metric exists and `values.value === 1` → "failed"
  - Fallback: Check `checks` metric `values.fails === 0` → "passed"/"failed"
- **Individual Tests:** Map from `results.checks.results[]` if available, or create single test from overall status:
  - Name: Extract from `testname_<test_name>` metric or use test suite name
  - Status: Based on overall status
  - Duration: Use `iteration_duration` metric `values.avg` or calculate from start/end times
  - Error: Include if status is "failed"

### Normalization Mapping

**k6 JSON (--summary-export) → Normalized Schema:**
- `test_suite`: Extract from `results.metrics[]` array - find metric with `name` starting with `testsuite_name_` (e.g., "backend_load" from `testsuite_name_backend_load`)
  - Iterate through `results.metrics[]` array
  - Find metric where `name` starts with `testsuite_name_`
  - Extract suite name from metric name (remove `testsuite_name_` prefix)
  - Fallback: Extract from script filename
- `test_name`: Extract from `results.metrics[]` array - find metric with `name` starting with `testname_` (e.g., "backend_load_test" from `testname_backend_load_test`)
  - Iterate through `results.metrics[]` array
  - Find metric where `name` starts with `testname_`
  - Extract test name from metric name (remove `testname_` prefix)
  - Fallback: Use test suite name if custom metric not found
- `tool`: "k6"
- `test_type`: Extract from `results.metrics[]` array - find metric with `name` starting with `testtype_` (e.g., "load" from `testtype_load`)
  - Iterate through `results.metrics[]` array
  - Find metric where `name` starts with `testtype_`
  - Extract test type from metric name (remove `testtype_` prefix)
  - Map common values: "frontend" → "browser", "load" → "load", "functional" → "functional"
  - Fallback: Infer from script location or filename (e.g., `k6/load/` → "load", `k6/browser/` → "browser")
- `status`: Map custom metrics from `results.metrics[]` array:
  - Find metric with `name: "pass"` - if `values.value === 1` → "passed"
  - Find metric with `name: "fail"` - if `values.value === 1` → "failed"
  - Fallback: Find `checks` metric and check `values.fails === 0` → "passed"/"failed"
- `start_time`: From `results.metrics[]` array - find metric with `name: "start_time"`, use `values.value` (convert milliseconds to ISO timestamp)
  - Fallback: Use `metadata.generated_at` or current time
- `end_time`: From `results.metrics[]` array - find metric with `name: "end_time"`, use `values.value` (convert milliseconds to ISO timestamp)
  - Fallback: `start_time + duration_ms`
- `duration_ms`: Calculate from `start_time` and `end_time` metrics: `end_time.values.value - start_time.values.value`
  - Fallback: Use `config.duration` converted to milliseconds
- `tests[]`: Create from overall test status or map from `results.checks.results[]` if available

---

## 3. k6 Browser Test

### Test Target
Frontend webpage functionality end-to-end:
- Load HTML page
- Verify initial state (greeting, disabled submit button)
- Enter text in textbox
- Verify submit button becomes enabled
- Click submit button
- Verify greeting updates

### Framework
**k6 Browser** - k6's browser automation module

### Installation

```bash
# k6 browser requires k6 with browser module
# Install k6 (same as load tests)
brew install k6

# Browser module is included in k6 v0.43.0+
# No special installation needed - browser APIs are automatically available when imported
```

### Test Script Location
`mock-project/tests/k6/browser/frontend-e2e.js`

### Running Tests & Generating JSON

```bash
# Run k6 browser test with summary export (same command as load tests)
k6 run --summary-export=summary.json --new-machine-readable-summary=true mock-project/tests/k6/browser/frontend-e2e.js

# Output file: summary.json
```

**Important:** 
- k6 browser tests use the same CLI command as load tests (no `--browser` flag needed)
- The browser module is automatically detected when browser APIs are imported
- Use `--summary-export` flag with `--new-machine-readable-summary=true` to generate JSON output (same as load tests)
- The `--out json=` flag outputs metrics in JSON Lines format, not test results summary

### k6 Browser JSON Output Format (via --summary-export)

k6 browser outputs the same structure as load tests via `--summary-export`, but with browser-specific metrics. Custom metrics (test suite name, start/end times, pass/fail) are included in the `results.metrics[]` array:

```json
{
  "options": {
    "summaryTimeUnit": "",
    "noColor": false,
    "summaryTrendStats": ["avg", "min", "med", "max", "p(90)", "p(95)"]
  },
  "state": {
    "isStdOutTTY": true,
    "isStdErrTTY": true,
    "testRunDurationMs": 2500.5
  },
  "root_group": {
    "name": "",
    "path": "",
    "id": "d41d8cd98f00b204e9800998ecf8427e",
    "groups": [],
    "checks": [
      {
        "name": "page loads successfully",
        "id": "d41d8cd98f00b204e9800998ecf8427e",
        "path": "::page loads successfully",
        "passes": 1,
        "fails": 0
      },
      {
        "name": "greeting shows Hello World",
        "id": "d41d8cd98f00b204e9800998ecf8427e",
        "path": "::greeting shows Hello World",
        "passes": 1,
        "fails": 0
      },
      {
        "name": "submit button is disabled initially",
        "id": "d41d8cd98f00b204e9800998ecf8427e",
        "path": "::submit button is disabled initially",
        "passes": 1,
        "fails": 0
      },
      {
        "name": "submit button enables when text entered",
        "id": "d41d8cd98f00b204e9800998ecf8427e",
        "path": "::submit button enables when text entered",
        "passes": 1,
        "fails": 0
      },
      {
        "name": "greeting updates after submit",
        "id": "d41d8cd98f00b204e9800998ecf8427e",
        "path": "::greeting updates after submit",
        "passes": 1,
        "fails": 0
      }
    ]
  },
  "metrics": {
    "testsuite_name_frontend_e2e": {
      "type": "gauge",
      "contains": "default",
      "values": {
        "value": 1,
        "min": 1,
        "max": 1
      }
    },
    "testname_frontend_e2e_test": {
      "type": "gauge",
      "contains": "default",
      "values": {
        "value": 1,
        "min": 1,
        "max": 1
      }
    },
    "testtype_browser": {
      "type": "gauge",
      "contains": "default",
      "values": {
        "value": 1,
        "min": 1,
        "max": 1
      }
    },
    "start_time": {
      "type": "gauge",
      "contains": "default",
      "values": {
        "value": 1704110400000,
        "min": 1704110400000,
        "max": 1704110400000
      }
    },
    "end_time": {
      "type": "gauge",
      "contains": "default",
      "values": {
        "value": 1704110402500,
        "min": 1704110402500,
        "max": 1704110402500
      }
    },
    "pass": {
      "type": "gauge",
      "contains": "default",
      "values": {
        "value": 1,
        "min": 1,
        "max": 1
      }
    },
    "browser_data_received": {
      "type": "counter",
      "contains": "data",
      "values": {
        "count": 1024,
        "rate": 1024.0
      }
    },
    "browser_data_sent": {
      "type": "counter",
      "contains": "data",
      "values": {
        "count": 512,
        "rate": 512.0
      }
    },
    "browser_http_req_duration": {
      "type": "trend",
      "contains": "time",
      "values": {
        "avg": 125.3,
        "min": 89.2,
        "max": 234.5
      }
    },
    "checks": {
      "type": "rate",
      "contains": "default",
      "values": {
        "rate": 1.0,
        "passes": 5,
        "fails": 0
      }
    },
    "iteration_duration": {
      "type": "trend",
      "contains": "time",
      "values": {
        "avg": 2500.5,
        "min": 2100.2,
        "max": 3200.8
      }
    }
  }
}
```

### Example k6 Browser Test Script

```javascript
// mock-project/tests/k6/browser/frontend-e2e.js
import { browser } from 'k6/browser';
import { expect } from 'https://jslib.k6.io/k6-utils/1.2.0/index.js';
import { Gauge } from 'k6/metrics';

// Custom metrics to track test suite name, test name, start/end times, and pass/fail status
const testSuiteName = new Gauge('testsuite_name_frontend_e2e');
const testName = new Gauge('testname_frontend_e2e_test');
const startTime = new Gauge('start_time');
const endTime = new Gauge('end_time');
const pass = new Gauge('pass');
const fail = new Gauge('fail');

export const options = {
  scenarios: {
    ui: {
      executor: 'shared-iterations',
      options: {
        browser: {
          type: 'chromium',
        },
      },
      iterations: 1,
    },
  },
};

export default async function () {
  // Record test suite name, test name, test type, and start time
  testSuiteName.add(true);
  testName.add(true);
  testType.add(true); // Metric name encodes test type: 'testtype_browser', 'testtype_frontend', 'testtype_load', etc.
  startTime.add(Date.now());

  try {
    const page = browser.newPage();

    // Load page
    await page.goto('http://localhost:8081/');
    
    // Verify page loads (using Playwright-like API)
    const heading = page.getByRole('heading', { name: 'Hello World' });
    await expect(heading).toBeVisible();

    // Verify initial state using getByRole (preferred method for accessibility)
    const textbox = page.getByRole('textbox', { name: /enter a value/i });
    const submit = page.getByRole('button', { name: 'Submit' });
    const greeting = page.locator('#greeting');

    await expect(greeting).toHaveText('Hello World');
    await expect(submit).toBeDisabled();

    // Enter text
    await textbox.fill('TestUser');
    await expect(submit).toBeEnabled();

    // Click submit
    await submit.click();
    
    // Wait for async update
    await page.waitForTimeout(500);
    
    // Verify greeting updates
    await expect(greeting).toHaveText('Hello TestUser');

    await page.close();

    // Record pass status
    pass.add(true);
  } catch (error) {
    // Record fail status
    fail.add(true);
  } finally {
    // Record end time
    endTime.add(Date.now());
  }
}
```

**Key Points:**
- Uses Playwright-like API (`page.getByRole()`, `page.locator()`, etc.) - see [k6 Browser Playwright APIs](https://grafana.com/docs/k6/latest/using-k6-browser/playwright-apis-in-k6/)
- Uses `expect` from k6-utils for assertions (not `check`) - see [k6 Testing Library](https://grafana.com/docs/k6/latest/javascript-api/jslib/testing/)
- Browser module is automatically detected when `k6/browser` is imported
- Similar to Playwright syntax - see [Migrating from Playwright to k6](https://grafana.com/docs/k6/latest/using-k6-browser/migrate-from-playwright-to-k6/)
- **Command:** Use `k6 run --summary-export=summary.json --new-machine-readable-summary=true` to generate JSON output (no `handleSummary()` needed)

### Key Fields for Normalization

- **Test Suite:** Extract from `results.metrics[]` array - find metric with `name` starting with `testsuite_name_`
  - Iterate through `results.metrics[]` array
  - Find metric where `name` starts with `testsuite_name_`
  - Extract suite name from metric name (remove `testsuite_name_` prefix)
  - Fallback: Extract from script filename if custom metric not found
- **Test Name:** Extract from `results.metrics[]` array - find metric with `name` starting with `testname_`
  - Iterate through `results.metrics[]` array
  - Find metric where `name` starts with `testname_`
  - Extract test name from metric name (remove `testname_` prefix)
  - Fallback: Use test suite name if custom metric not found
- **Start Time:** From `results.metrics[]` array - find metric with `name: "start_time"`, use `values.value` (milliseconds since epoch)
  - Convert to ISO timestamp: `new Date(timestamp).toISOString()`
  - Fallback: Use `metadata.generated_at` or current time if metric not found
- **End Time:** From `results.metrics[]` array - find metric with `name: "end_time"`, use `values.value` (milliseconds since epoch)
  - Convert to ISO timestamp: `new Date(timestamp).toISOString()`
  - Fallback: Use `start_time + duration_ms` if metric not found
- **Duration:** Calculate from `start_time` and `end_time` metrics: `end_time.values.value - start_time.values.value` (milliseconds)
  - Fallback: Use `config.duration` converted to milliseconds if custom metrics not available
- **Overall Status:** Based on custom metrics from `results.metrics[]` array:
  - Find metric with `name: "pass"` - if `values.value === 1` → "passed"
  - Find metric with `name: "fail"` - if `values.value === 1` → "failed"
  - Fallback: Find `checks` metric and check `values.fails === 0` → "passed"/"failed"
- **Individual Tests:** Map from `results.checks.results[]` if available, or create single test from overall status:
  - Name: Extract from `testname_<test_name>` metric or use test suite name
  - Status: Based on overall status
  - Duration: Use `iteration_duration` metric `values.avg` or calculate from start/end times
  - Error: Include if status is "failed"

### Normalization Mapping

**k6 Browser JSON (--summary-export) → Normalized Schema:**
- `test_suite`: Extract from `results.metrics[]` array - find metric with `name` starting with `testsuite_name_` (e.g., "frontend_e2e" from `testsuite_name_frontend_e2e`)
  - Iterate through `results.metrics[]` array
  - Find metric where `name` starts with `testsuite_name_`
  - Extract suite name from metric name (remove `testsuite_name_` prefix)
  - Fallback: Extract from script filename
- `test_name`: Extract from `results.metrics[]` array - find metric with `name` starting with `testname_` (e.g., "frontend_e2e_test" from `testname_frontend_e2e_test`)
  - Iterate through `results.metrics[]` array
  - Find metric where `name` starts with `testname_`
  - Extract test name from metric name (remove `testname_` prefix)
  - Fallback: Use test suite name if custom metric not found
- `tool`: "k6"
- `test_type`: Extract from `results.metrics[]` array - find metric with `name` starting with `testtype_` (e.g., "browser" from `testtype_browser`, "frontend" from `testtype_frontend`)
  - Iterate through `results.metrics[]` array
  - Find metric where `name` starts with `testtype_`
  - Extract test type from metric name (remove `testtype_` prefix)
  - Map common values: "frontend" → "browser", "load" → "load", "functional" → "functional"
  - Fallback: Infer from script location or filename (e.g., `k6/browser/` → "browser")
- `status`: Map custom metrics from `results.metrics[]` array:
  - Find metric with `name: "pass"` - if `values.value === 1` → "passed"
  - Find metric with `name: "fail"` - if `values.value === 1` → "failed"
  - Fallback: Find `checks` metric and check `values.fails === 0` → "passed"/"failed"
- `start_time`: From `results.metrics[]` array - find metric with `name: "start_time"`, use `values.value` (convert milliseconds to ISO timestamp)
  - Fallback: Use `metadata.generated_at` or current time
- `end_time`: From `results.metrics[]` array - find metric with `name: "end_time"`, use `values.value` (convert milliseconds to ISO timestamp)
  - Fallback: `start_time + duration_ms`
- `duration_ms`: Calculate from `start_time` and `end_time` metrics: `end_time.values.value - start_time.values.value`
  - Fallback: Use `config.duration` converted to milliseconds
- `tests[]`: Create from overall test status or map from `results.checks.results[]` if available

---

## Summary: Command Reference

### JavaScript (Jest)
```bash
cd mock-project/tests/javascript
npm run test:json
# Output: jest-results.json
```

### k6 Load Test
```bash
k6 run --summary-export=summary.json --new-machine-readable-summary=true mock-project/tests/k6/load/backend-load.js
# Output: summary.json
```

### k6 Browser Test
```bash
# Same command as load tests - no --browser flag needed
k6 run --summary-export=summary.json --new-machine-readable-summary=true mock-project/tests/k6/browser/frontend-e2e.js
# Output: summary.json
```

### Streaming to Backend

```bash
# Jest results
./streamer --file jest-results.json --backend-url http://localhost:8081 --tool jest --test-type unit

# k6 load results (--summary-export generates summary.json)
./streamer --file summary.json --backend-url http://localhost:8081 --tool k6 --test-type load

# k6 browser results (--summary-export generates summary.json)
./streamer --file summary.json --backend-url http://localhost:8081 --tool k6-browser --test-type browser
```
```

---

## Normalization Challenges & Solutions

### Challenge 1: Different JSON Structures
- **Jest:** Single JSON object with nested arrays
- **k6:** Single JSON object with metrics and checks
- **Solution:** Create separate normalization functions for each format

### Challenge 2: Missing Timestamps (SOLVED with Custom Metrics)
- **k6:** Originally didn't include start/end times in JSON
- **Solution:** Use custom `Gauge` metrics (`start_time`, `end_time`) to track timestamps
  - Record `Date.now()` at test start and end
  - Extract from `results.metrics[]` array - find metrics with `name: "start_time"` and `name: "end_time"`, use `values.value`
  - Fallback: Use `metadata.generated_at` or `config.duration` if custom metrics not available

### Challenge 3: Test Suite and Test Name Tracking (SOLVED with Custom Metrics)
- **Jest:** Extract from test file path
- **k6:** Originally required extracting from script filename
- **Solution:** Use custom `Gauge` metrics to explicitly track both test suite name and individual test name
  - **Test Suite:** Create metric: `const testSuiteName = new Gauge('testsuite_name_<suite_name>')`
    - Extract from `results.metrics[]` array - find metric with `name` starting with `testsuite_name_`, use metric name to extract suite name
  - **Test Name:** Create metric: `const testName = new Gauge('testname_<test_name>')`
    - Extract from `results.metrics[]` array - find metric with `name` starting with `testname_`, use metric name to extract test name
    - This allows distinguishing between multiple tests within the same suite
  - Fallback: Extract from script filename if custom metrics not found

### Challenge 4: Overall Status (SOLVED with Custom Metrics)
- **k6:** Originally relied on `checks` metric `values.fails` which may not reflect overall test status
- **Solution:** Use custom `Gauge` metrics (`pass`, `fail`) to explicitly track test status
  - Record `pass.add(true)` on success, `fail.add(true)` on error
  - Extract from `results.metrics[]` array - find metrics with `name: "pass"` and `name: "fail"`, use `values.value`
  - Fallback: Find `checks` metric in `results.metrics[]` and check `values.fails === 0` if custom metrics not available

### Challenge 5: Test Type Distinction (SOLVED with Custom Metrics)
- **k6:** All k6 tests (load, browser, functional) use the same tool and produce similar JSON output
- **Problem:** Streamer needs to know test type but JSON doesn't contain this information
- **Current Solution:** Manual CLI flags (`--tool k6 --test-type load`) require user to specify
- **Better Solution:** Use custom `Gauge` metric with naming pattern to encode test type directly in JSON
  - Create metric: `const testType = new Gauge('testtype_<type>')` (e.g., `testtype_load`, `testtype_browser`, `testtype_frontend`)
  - Record: `testType.add(true)` - the test type is encoded in the metric name itself
  - Extract from `results.metrics[]` array: Find metric with `name` starting with `testtype_` prefix and extract the type
  - Common values: `testtype_load`, `testtype_browser`, `testtype_frontend`, `testtype_functional`
  - Map "frontend" → "browser" for consistency with normalized schema
  - This makes JSON self-describing and eliminates need for manual flags
  - Fallback: Infer from script location/filename if custom metric not found

### Challenge 5: Duration Calculation
- **Jest:** Explicit in JSON (milliseconds)
- **k6:** Calculate from custom metrics in `results.metrics[]` array: `end_time.values.value - start_time.values.value` (most accurate)
  - Fallback: Use `config.duration` converted to milliseconds if custom metrics not available
- **Solution:** Prefer custom metrics for accuracy, fallback to config duration

---

## Next Steps

1. **Implementation:** Create normalization functions in `streamer/normalizer.go`
2. **Testing:** Test with sample JSON outputs from each tool
3. **Integration:** Update streamer CLI to support new `--tool` options
4. **Documentation:** Update streamer README with new tool support

---

## References

- [Jest JSON Reporter](https://jestjs.io/docs/configuration#json-boolean)
- [k6 Summary Export](https://k6.io/docs/results-output/end-of-test/summary-export/) - Official summary export (though `--new-machine-readable-summary` flag is undocumented)
- [k6 JSON Output (Real-time)](https://k6.io/docs/results-output/real-time/json/) - Note: This is for metrics streaming, not test summaries
- [k6 Browser Module](https://k6.io/docs/using-k6-browser/)
- [k6 Browser Playwright APIs](https://grafana.com/docs/k6/latest/using-k6-browser/playwright-apis-in-k6/)
- [Migrating from Playwright to k6](https://grafana.com/docs/k6/latest/using-k6-browser/migrate-from-playwright-to-k6/)
- [k6 Testing Library (expect)](https://grafana.com/docs/k6/latest/javascript-api/jslib/testing/)
- [k6 Browser getByRole](https://grafana.com/docs/k6/latest/javascript-api/k6-browser/page/getbyrole/)
- [Go Test JSON Format](https://pkg.go.dev/cmd/test2json) (for comparison)

