# k6 Load Tests for Backend Server

This directory contains k6 load tests for testing backend server endpoints under load.

## Test Target

The `backend-load.js` test script tests:
- `GET /` endpoint (HTML page) under load
- `POST /api/hello` endpoint under load
- Response times and status codes
- Minimal load (5 VUs for 30 seconds - POC level)

## Prerequisites

- k6 installed
  ```bash
  brew install k6
  ```

## Running Tests

### Standard Test Run
```bash
cd mock-project/tests/k6/load
k6 run backend-load.js
```

### Generate JSON Output (for streaming to backend)
```bash
k6 run --summary-export=summary.json --new-machine-readable-summary=true backend-load.js
```

The `--summary-export` flag with `--new-machine-readable-summary=true` generates a JSON file that can be normalized and streamed to the backend.

## Test Configuration

- **Virtual Users:** 5 (POC level - minimal load)
- **Duration:** 30 seconds
- **Backend URL:** Configurable via `BACKEND_URL` environment variable (defaults to `http://localhost:8081`)

Example with custom backend URL:
```bash
BACKEND_URL=http://localhost:8081 k6 run --summary-export=summary.json --new-machine-readable-summary=true backend-load.js
```

## Test Checks

The test includes checks for:
- Homepage status is 200
- Homepage response time < 500ms
- Homepage contains "Hello World"
- API status is 200
- API response time < 500ms
- API returns correct value

## Custom Metrics

The test script includes custom `Gauge` metrics for normalization:
- `testsuite_name_backend_load` - Test suite identifier
- `testname_backend_load_test` - Individual test name
- `testtype_load` - Test type identifier
- `start_time` - Test start timestamp (milliseconds)
- `end_time` - Test end timestamp (milliseconds)
- `pass` - Pass indicator (value: 1 if all checks passed)
- `fail` - Fail indicator (value: 1 if any check failed)

## Integration with Streamer

After generating `summary.json`, you can stream it to the backend using the `streamer` tool:

```bash
../../../../streamer --file summary.json --backend-url http://localhost:8081 --tool k6 --test-type load
```

## References

- [k6 Documentation](https://k6.io/docs/)
- [k6 HTTP Module](https://k6.io/docs/javascript-api/k6-http/)
- [k6 Checks](https://k6.io/docs/javascript-api/k6/check/)

