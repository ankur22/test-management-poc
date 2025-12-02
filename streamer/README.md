# Test Result Streaming Tool

Command-line tool that reads Go test JSON output, normalizes it, and sends it to the backend API.

**Note:** Normalization logic is in the client for extensibility. This allows different normalization strategies, custom transformations, and easier integration with various test frameworks without requiring backend changes.

## Usage

```bash
# Build the tool
go build -o streamer .

# Run tests and output to JSON file
go test -json ./mock-project/backend/go/... > test-results.json

# Stream raw test results to backend (normalization happens in backend)
./streamer --file test-results.json --backend-url http://localhost:8081 --project mock-project --test-type unit
```

## Command-Line Options

- `--file` (required) - Path to Go test JSON output file
- `--backend-url` - Backend API URL (default: `http://localhost:8081`)
- `--project` - Project name (default: `default`)
- `--test-type` - Test type: unit, integration, load, browser (default: `unit`)
- `--github-issue-id` - GitHub issue ID (optional)
- `--pipeline-run-id` - Pipeline run ID (optional)

## How It Works

1. **Reads Go test JSON** - Parses JSON lines from `go test -json` output
2. **Normalizes format** - Converts Go test events to normalized schema:
   - Extracts package name as test suite
   - Tracks test start/end times
   - Calculates durations
   - Determines overall status (passed/failed/skipped)
   - Collects individual test results
3. **Sends to backend** - POSTs normalized JSON to backend API (`/test-results`)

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

