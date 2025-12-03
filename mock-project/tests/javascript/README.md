# JavaScript Unit Tests

JavaScript unit tests for the HTML page functionality served by the Go server.

## Setup

```bash
# Install dependencies
npm install

# Run tests
npm test

# Run tests and output JSON (for test result streaming)
npm run test:json
```

## Test Coverage

Tests cover the following functionality:

1. **Submit button enable/disable logic**
   - Button is disabled when textbox is empty
   - Button is disabled when textbox contains only whitespace
   - Button is enabled when textbox has value
   - Button becomes disabled when textbox value is cleared

2. **Async POST request to /api/hello**
   - Successful request updates greeting text
   - Request is not sent if textbox is empty
   - Error handling for network errors
   - Error handling for HTTP error responses
   - Greeting updates correctly with different values

3. **Initial state**
   - Greeting shows "Hello World" initially
   - Submit button is disabled initially
   - Textbox is empty initially

## Test Output Format

Tests output JSON format compatible with Jest JSON reporter:

```bash
npm run test:json
# Output: jest-results.json
```

The JSON output can be normalized and streamed to the backend using the streaming tool:

```bash
./streamer --file jest-results.json --backend-url http://localhost:8081 --tool jest --test-type unit
```

## Files

- `html-page.js` - Extracted JavaScript functionality from HTML page (for testing)
- `html-page.test.js` - Jest test file with all test cases
- `package.json` - npm configuration with Jest setup
- `jest-results.json` - JSON output file (generated after running tests)

