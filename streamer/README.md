# Test Result Streaming Tool

Command-line tool that reads test JSON output from multiple frameworks, normalizes it, and sends it to the backend API.

**Note:** Normalization logic is in the client for extensibility. This allows different normalization strategies, custom transformations, and easier integration with various test frameworks without requiring backend changes.

## Supported Test Frameworks

- **Go tests** - Reads `go test -json` output
- **Jest (JavaScript)** - Reads Jest JSON reporter output
- **k6 load tests** - Coming soon
- **k6 browser tests** - Coming soon

## Usage

### Go Tests

```bash
# Build the tool
go build -o streamer .

# Run tests and output to JSON file
go test -json ./mock-project/backend/go/... > test-results.json

# Stream normalized results to backend
./streamer --file test-results.json --backend-url http://localhost:8081 --project mock-project --tool go --test-type unit
```

### Jest Tests

```bash
# Run Jest tests and output JSON
cd mock-project/tests/javascript
npm run test:json

# Stream normalized results to backend
./streamer --file jest-results.json --backend-url http://localhost:8081 --project mock-project --tool jest --test-type unit
```

## Command-Line Options

- `--file` (required) - Path to test JSON output file
- `--backend-url` - Backend API URL (default: `http://localhost:8081`)
- `--project` - Project name (default: `default`)
- `--tool` - Test tool: go, jest, k6, k6-browser (default: `go`)
- `--test-type` - Test type: unit, integration, load, browser (default: `unit`)
- `--github-issue-id` - GitHub issue ID (optional)
- `--pipeline-run-id` - Pipeline run ID (optional)

## How It Works

1. **Reads test JSON** - Parses JSON output based on tool type:
   - **Go**: Reads JSONL format from `go test -json`
   - **Jest**: Reads single JSON object from Jest JSON reporter
2. **Normalizes format** - Converts framework-specific output to normalized schema:
   - Extracts test suite name
   - Tracks test start/end times
   - Calculates durations
   - Determines overall status (passed/failed/skipped)
   - Collects individual test results
3. **Sends to backend** - POSTs normalized JSON to backend API (`/test-results`)

## Normalization

The tool automatically routes to the correct normalizer based on the `--tool` flag:
- `--tool go` → Uses `NormalizeGoTestResults()` for Go test JSONL
- `--tool jest` → Uses `NormalizeJestResults()` for Jest JSON

## Architecture: Normalization in Client

**Why normalization happens in client:**
- ✅ **Extensibility** - Different clients can implement different normalization strategies
- ✅ **Flexibility** - Custom transformations without backend changes
- ✅ **Framework support** - Easy to add support for new test frameworks
- ✅ **Client control** - Clients can adapt normalization to their needs

The streaming tool normalizes Go test events before sending to the backend. This keeps the backend simple and focused on storage, while allowing clients to implement custom normalization logic as needed.

### Example Flow

**Go Test JSON Input:**
```json
{"Time":"2024-01-01T10:00:00Z","Action":"start","Package":"github.com/example/package"}
{"Time":"2024-01-01T10:00:01Z","Action":"run","Package":"github.com/example/package","Test":"TestExample"}
{"Time":"2024-01-01T10:00:02Z","Action":"pass","Package":"github.com/example/package","Test":"TestExample","Elapsed":1.0}
```

**Streamer normalizes and sends to backend (`/test-results`):**
```json
{
  "id": "uuid",
  "project": "mock-project",
  "test_suite": "package",
  "test_type": "unit",
  "tool": "go",
  "status": "passed",
  "start_time": "2024-01-01T10:00:00Z",
  "end_time": "2024-01-01T10:00:02Z",
  "duration_ms": 2000,
  "tests": [
    {
      "name": "TestExample",
      "status": "passed",
      "duration_ms": 1000
    }
  ]
}
```

## Running Tests

```bash
# Standard test output
go test -v ./...

# JSON output (for test result streaming)
go test -json ./... > test-results.json
```

## Error Handling

- Handles malformed JSON lines gracefully (skips them)
- Validates required fields before sending
- Provides clear error messages
- Checks backend connectivity before sending

## Integration with Backend

The streamer sends normalized test results to `POST /test-results`:

- Backend endpoint: `/test-results` (accepts normalized data)
- Request format: `Normalization happens in client (see `normalizer.go`)
- Backend stores normalized data in database

