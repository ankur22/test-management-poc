# Decision: File-Based JSON Ingestion for Milestone 1

**Date:** 2024  
**Status:** Approved  
**Agents Involved:** @test-streaming-agent, @backend-agent, @test-management-pm-agent

---

## Decision

**For Milestone 1, we will implement file-based JSON ingestion instead of real-time stdin streaming.**

### Implementation Approach

```bash
# Step 1: Run tests and output to JSON file
go test -json ./mock-project/backend/go/... > test-results.json

# Step 2: Stream normalized results to backend
./streamer --file test-results.json --backend-url http://localhost:8081 --tool go --test-type unit
```

---

## Rationale from Each Agent

### @test-management-pm-agent Perspective

**Why file-based for MVP?**
- ✅ **Simplest implementation** - Aligns with MVP-first philosophy
- ✅ **Bare minimum that works** - No need for complex stdin handling
- ✅ **Easier to validate** - Can inspect JSON file before processing
- ✅ **Lower risk** - Simpler code = fewer bugs
- ✅ **Can enhance later** - Streaming can be added post-MVP if needed

**MVP Principle:** Start with the simplest solution that solves the problem. File-based JSON is the bare minimum needed to prove the concept works.

---

### @backend-agent Perspective

**Why file-based is better for backend?**
- ✅ **Simpler API** - Standard HTTP POST with JSON body (no streaming connections)
- ✅ **Easier validation** - Can validate entire JSON payload before processing
- ✅ **Better error handling** - Clear success/failure per file upload
- ✅ **No connection management** - Standard request/response pattern
- ✅ **Easier testing** - Can test with static JSON files

**Technical Benefits:**
- Standard REST endpoint: `POST /test-results` with JSON body
- No need for streaming/WebSocket connections
- Simpler error handling and retry logic
- Easier to add batching if needed

---

### @test-streaming-agent Perspective

**Why file-based is simpler to implement?**
- ✅ **No stdin buffering** - Read entire file at once
- ✅ **Easier debugging** - Can inspect JSON file before processing
- ✅ **Simpler error handling** - File read errors are clear
- ✅ **Follows proven pattern** - Similar to Allure's file-based approach
- ✅ **CI/CD friendly** - Standard file I/O, no special handling needed

**Implementation Simplicity:**
```go
// File-based (simple)
data, err := os.ReadFile(filePath)
normalized := NormalizeResults(data)
SendToBackend(normalized)

// vs stdin streaming (more complex)
// Need buffering, line-by-line parsing, error recovery, etc.
```

---

## Comparison

| Aspect | File-Based (MVP) | Stdin Streaming (Future) |
|--------|-----------------|---------------------------|
| **Complexity** | Low | Medium-High |
| **Debugging** | Easy (inspect file) | Harder (real-time) |
| **Backend API** | Simple POST | Streaming/WebSocket |
| **Error Handling** | Clear per-file | Complex (partial data) |
| **MVP Fit** | ✅ Perfect | ⚠️ Overkill for MVP |
| **Implementation Time** | Fast | Slower |

---

## Future Enhancement Path

**Phase 1 (Milestone 1):** File-based JSON ✅
- `go test -json > results.json`
- `./streamer --file results.json`

**Phase 2 (Post-MVP):** Add stdin streaming if needed
- `go test -json ./... | ./streamer`
- Only if real-time results provide value

**Decision:** Start with Phase 1, evaluate need for Phase 2 after MVP validation.

---

## Updated Implementation Plan

### Milestone 1.3: Streaming Tool (Updated)

**Deliverables:**
- [x] Command-line tool that reads JSON file (not stdin)
- [x] Normalizes Go test JSON format to backend schema
- [x] Sends normalized data to backend API via POST
- [x] Handles file read errors gracefully

**Usage:**
```bash
go test -json ./mock-project/... > test-results.json
./streamer --file test-results.json --backend-url http://localhost:8081 --tool go --test-type unit
```

**Acceptance Criteria:**
- Tool reads JSON file successfully
- Normalizes Go test format correctly
- Sends to backend API
- Handles errors gracefully

---

## Consensus

All three agents agree: **File-based JSON ingestion is the right choice for Milestone 1.**

- **PM Agent:** Simplest MVP approach ✅
- **Backend Agent:** Simpler API implementation ✅
- **Streaming Agent:** Easier to build and debug ✅

**Next Step:** Update MILESTONES.md to reflect file-based approach.

