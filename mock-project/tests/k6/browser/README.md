# k6 Browser Tests for Frontend E2E Testing

This directory contains k6 browser tests for end-to-end testing of the HTML page functionality.

## Test Target

The `frontend-e2e.js` test script verifies:
- Page loads successfully
- Initial state (greeting shows "Hello World", submit button disabled)
- Textbox input enables submit button
- Submit button click triggers async POST request
- Greeting updates correctly after successful API response

## Prerequisites

- k6 installed (v0.43.0+ for browser support)
  ```bash
  brew install k6
  ```

## Running Tests

### Standard Test Run
```bash
cd mock-project/tests/k6/browser
k6 run frontend-e2e.js
```

### Generate JSON Output (for streaming to backend)
```bash
k6 run --summary-export=summary.json --new-machine-readable-summary=true frontend-e2e.js
```

The `--summary-export` flag with `--new-machine-readable-summary=true` generates a JSON file that can be normalized and streamed to the backend.

## Test Configuration

- **Browser:** Chromium (default)
- **Iterations:** 1 (single run for E2E test)
- **Backend URL:** Configurable via `BACKEND_URL` environment variable (defaults to `http://localhost:8081`)

## Custom Metrics

The test script includes custom `Gauge` metrics for normalization:
- `testsuite_name_frontend_e2e` - Test suite identifier
- `testname_frontend_e2e_test` - Individual test name
- `testtype_browser` - Test type identifier
- `start_time` - Test start timestamp (milliseconds)
- `end_time` - Test end timestamp (milliseconds)
- `pass` - Pass indicator (value: 1 if passed)
- `fail` - Fail indicator (value: 1 if failed)

## Integration with Streamer

After generating `summary.json`, you can stream it to the backend using the `streamer` tool:

```bash
../../../../streamer --file summary.json --backend-url http://localhost:8081 --tool k6-browser --test-type browser
```

## Test Assertions

The test uses `expect` from `k6-utils` for assertions (not `check`):
- `expect().toBeVisible()` - Verify element visibility
- `expect().toHaveText()` - Verify text content
- `expect().toBeDisabled()` - Verify button disabled state
- `expect().toBeEnabled()` - Verify button enabled state

## References

- [k6 Browser Module](https://k6.io/docs/using-k6-browser/)
- [k6 Browser Playwright APIs](https://grafana.com/docs/k6/latest/using-k6-browser/playwright-apis-in-k6/)
- [k6 Testing Library (expect)](https://grafana.com/docs/k6/latest/javascript-api/jslib/testing/)
- [Migrating from Playwright to k6](https://grafana.com/docs/k6/latest/using-k6-browser/migrate-from-playwright-to-k6/)

