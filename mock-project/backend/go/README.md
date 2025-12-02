# Mock Go Server

Simple Go HTTP server with two endpoints for testing the test management system.

## Endpoints

1. **GET /** - Serves HTML page with text box and submit button
2. **POST /api/hello** - Accepts JSON `{"value": "string"}` and returns it back

## Running the Server

```bash
go run main.go
```

Server starts on `http://localhost:8081`

## Running Tests

```bash
# Standard test output
go test -v ./...

# JSON output (for test result streaming)
go test -json ./... > test-results.json
```

## Test Coverage

- `TestHandleIndex` - Tests GET / returns HTML page
- `TestHandleIndexMethodNotAllowed` - Tests non-GET methods are rejected
- `TestHandleHello` - Tests POST /api/hello returns JSON as received
- `TestHandleHelloMethodNotAllowed` - Tests non-POST methods are rejected
- `TestHandleHelloInvalidJSON` - Tests invalid JSON handling
- `TestHandleHelloEmptyValue` - Tests empty value handling

## HTML Page Features

- Text box for input
- Submit button (disabled until text is entered)
- JavaScript sends async POST request on submit
- Page updates greeting from "Hello World" to "Hello {value}"

## Test Output Format

Tests output JSON format compatible with `go test -json` for integration with the test streaming tool.

