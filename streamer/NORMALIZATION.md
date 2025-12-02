# Normalization Logic Documentation

## Overview

The streaming tool normalizes Go test JSON output (from `go test -json`) into the unified schema expected by the backend API.

## Go Test JSON Format

Go test JSON output is a stream of JSON objects, one per line. Each object represents an event:

```json
{"Time":"2024-01-01T10:00:00Z","Action":"start","Package":"github.com/example/package"}
{"Time":"2024-01-01T10:00:01Z","Action":"run","Package":"github.com/example/package","Test":"TestExample"}
{"Time":"2024-01-01T10:00:02Z","Action":"pass","Package":"github.com/example/package","Test":"TestExample","Elapsed":1.0}
```

### Key Actions

- **start** - Test run started (package-level)
- **run** - Individual test case started
- **pass** - Test case passed
- **fail** - Test case failed
- **skip** - Test case skipped
- **output** - Test output (stdout/stderr)

## Normalization Process

### 1. Extract Package/Test Suite

- Reads package name from events
- Extracts last component as test suite name
- Example: `github.com/example/package` → `package`

### 2. Determine Time Range

- **Start Time**: First "start" action or first event time
- **End Time**: Last event time
- **Duration**: Calculated as `end_time - start_time` in milliseconds

### 3. Process Individual Tests

For each test:
- Track "run" action (test started)
- Track "pass"/"fail"/"skip" actions (test completed)
- Extract duration from `Elapsed` field (converted to milliseconds)
- Collect error output for failed tests

### 4. Determine Overall Status

- **failed** - If any test failed
- **passed** - If all tests passed (and at least one test exists)
- **skipped** - If all tests skipped

### 5. Error Collection

For failed tests:
- Collects output lines containing "FAIL", "Error", "error:", or "--- FAIL:"
- Combines into error message

## Edge Cases Handled

1. **Malformed JSON lines** - Skipped gracefully
2. **Missing package name** - Returns error
3. **Tests without completion** - Marked as "failed" with "test did not complete"
4. **Zero duration** - Uses elapsed time from pass/fail events
5. **Empty test results** - Overall status set to "failed"

## Schema Alignment

The normalized output matches `backend/models.go`:

- ✅ All required fields: test_suite, tool, status
- ✅ Optional fields with defaults: project, test_type
- ✅ Time tracking: start_time, end_time, duration_ms
- ✅ Individual test results: name, status, duration_ms, error
- ✅ Optional linking: github_issue_id, pipeline_run_id

## Example Transformation

**Input (Go test JSON):**
```json
{"Time":"2024-01-01T10:00:00Z","Action":"start","Package":"github.com/example/package"}
{"Time":"2024-01-01T10:00:01Z","Action":"run","Package":"github.com/example/package","Test":"TestPass"}
{"Time":"2024-01-01T10:00:01.5Z","Action":"pass","Package":"github.com/example/package","Test":"TestPass","Elapsed":0.5}
{"Time":"2024-01-01T10:00:02Z","Action":"run","Package":"github.com/example/package","Test":"TestFail"}
{"Time":"2024-01-01T10:00:02.5Z","Action":"output","Package":"github.com/example/package","Test":"TestFail","Output":"--- FAIL: TestFail\n"}
{"Time":"2024-01-01T10:00:03Z","Action":"fail","Package":"github.com/example/package","Test":"TestFail","Elapsed":1.0}
```

**Output (Normalized):**
```json
{
  "id": "uuid",
  "project": "default",
  "test_suite": "package",
  "test_type": "unit",
  "tool": "go",
  "status": "failed",
  "start_time": "2024-01-01T10:00:00Z",
  "end_time": "2024-01-01T10:00:03Z",
  "duration_ms": 3000,
  "tests": [
    {
      "name": "TestPass",
      "status": "passed",
      "duration_ms": 500
    },
    {
      "name": "TestFail",
      "status": "failed",
      "duration_ms": 1000,
      "error": "--- FAIL: TestFail\n"
    }
  ]
}
```

