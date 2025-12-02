# Backend Service

Go HTTP server with SQLite database for storing normalized test results.

## Endpoints

- **POST /test-results** - Accepts normalized test results and stores them in database

## Architecture: Normalization in Client

**Why normalization happens in client:**
- ✅ **Extensibility** - Different clients can implement different normalization strategies
- ✅ **Flexibility** - Custom transformations without backend changes
- ✅ **Framework support** - Easy to add support for new test frameworks
- ✅ **Client control** - Clients can adapt normalization to their needs

The backend focuses on storage and querying. Normalization logic is in the client (streamer) for maximum extensibility.

## Database Schema

The database uses SQLite with two tables:

- **test_runs** - Stores test run metadata
- **test_results** - Stores individual test case results

Schema aligns with the normalized format:
- Supports project, test_suite, test_type, tool, status
- Tracks start_time, end_time, duration_ms
- Optional GitHub issue and pipeline run linking
- Indexes for efficient querying

## Running the Server

```bash
# Default (uses test_results.db, port 8080)
go run .

# With environment variables
DB_PATH=./data/test.db PORT=8080 go run .
```

## Running Tests

```bash
# Standard test output
go test -v ./...

# JSON output (for test result streaming)
go test -json ./... > test-results.json
```

## Environment Variables

- `DB_PATH` - Path to SQLite database file (default: `test_results.db`)
- `PORT` - Server port (default: `8080`)

## API Usage

### Endpoint: POST /test-results

Accepts normalized test results (normalization happens in client):

```bash
curl -X POST http://localhost:8081/test-results \
  -H "Content-Type: application/json" \
  -d '{
    "project": "test-project",
    "test_suite": "example",
    "test_type": "unit",
    "tool": "go",
    "status": "passed",
    "start_time": "2024-01-01T10:00:00Z",
    "end_time": "2024-01-01T10:00:01Z",
    "duration_ms": 1000,
    "tests": [
      {
        "name": "TestExample",
        "status": "passed",
        "duration_ms": 1000
      }
    ]
  }'
```

## Normalization

Normalization logic is in the client (`streamer/normalizer.go`), not the backend. This allows:
- Different normalization strategies per client
- Custom transformations without backend changes
- Easy support for new test frameworks
- Client-side extensibility

## Test Coverage

- Tests POST /test-results with normalized data
- Tests method validation
- Tests invalid JSON handling
- Tests missing required fields
- Tests default values
- Tests multiple test cases in a run

**Note:** Normalization logic tests are in `streamer/normalizer_test.go`
