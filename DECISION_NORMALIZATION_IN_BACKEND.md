# Decision: Normalization Logic in Backend

**Date:** 2024  
**Status:** Implemented  
**Agents Involved:** @test-streaming-agent, @backend-agent, @test-management-pm-agent

---

## Decision

**Move normalization logic from streaming client to backend server.**

### Rationale

**Why normalization in backend is better:**
- ✅ **Easier updates** - Update normalization rules by deploying new backend version (no client redistribution)
- ✅ **Centralized logic** - All normalization rules in one place
- ✅ **Simpler client** - Client just reads and forwards JSON (less code, fewer bugs)
- ✅ **Flexibility** - Can modify normalization without changing client
- ✅ **Deployment** - Backend updates are easier than distributing new client binaries

**PM Agent Perspective:**
- Makes sense for MVP and future - easier to maintain and update
- Client becomes a simple forwarder, backend handles complexity
- Better separation of concerns

---

## Architecture Change

### Before (Normalization in Client)

```
Go Tests → JSON File → Streamer (normalizes) → Backend (stores)
```

**Issues:**
- Client needs to be updated for normalization changes
- Normalization logic duplicated if multiple clients exist
- Harder to update normalization rules

### After (Normalization in Backend)

```
Go Tests → JSON File → Streamer (forwards) → Backend (normalizes + stores)
```

**Benefits:**
- Client is simple forwarder
- Normalization centralized in backend
- Easy to update normalization rules

---

## Implementation

### Backend Changes

1. **New Endpoint:** `POST /go-test-results`
   - Accepts raw Go test JSON events
   - Normalizes using `normalizer.go`
   - Stores in database

2. **New Files:**
   - `backend/go_test_models.go` - Go test event models
   - `backend/normalizer.go` - Normalization logic (moved from client)
   - `backend/normalizer_test.go` - Tests for normalization

3. **Existing Endpoint:** `POST /test-results`
   - Still accepts pre-normalized data (backward compatibility)
   - Useful for direct API calls or other clients

### Streamer Changes

1. **Simplified:** Removed normalization logic
2. **New File:** `reader.go` - Just reads JSON file
3. **Updated:** `client.go` - Sends to `/go-test-results` endpoint
4. **Removed:** `normalizer.go` and `normalizer_test.go` (moved to backend)

---

## API Contract

### POST /go-test-results

**Request:**
```json
{
  "events": [
    {"Time":"2024-01-01T10:00:00Z","Action":"start","Package":"github.com/example/package"},
    {"Time":"2024-01-01T10:00:01Z","Action":"run","Package":"github.com/example/package","Test":"TestExample"},
    {"Time":"2024-01-01T10:00:02Z","Action":"pass","Package":"github.com/example/package","Test":"TestExample","Elapsed":1.0}
  ],
  "project": "test-project",
  "test_type": "unit",
  "github_issue_id": "optional",
  "pipeline_run_id": "optional"
}
```

**Response:** Normalized test run (same as before)

---

## Migration Path

- ✅ Backend accepts both raw Go test JSON (`/go-test-results`) and normalized data (`/test-results`)
- ✅ Streamer updated to send raw events
- ✅ All tests pass
- ✅ Documentation updated

---

## Files Changed

### Backend
- ✅ `backend/go_test_models.go` - New
- ✅ `backend/normalizer.go` - New (moved from streamer)
- ✅ `backend/normalizer_test.go` - New
- ✅ `backend/handlers.go` - Updated (new endpoint)
- ✅ `backend/handlers_test.go` - New tests
- ✅ `backend/main.go` - Updated (new route)
- ✅ `backend/README.md` - Updated

### Streamer
- ✅ `streamer/models.go` - Simplified
- ✅ `streamer/reader.go` - New (simple JSON reader)
- ✅ `streamer/client.go` - Updated (sends to new endpoint)
- ✅ `streamer/main.go` - Updated (removed normalization)
- ✅ `streamer/normalizer.go` - Deleted (moved to backend)
- ✅ `streamer/normalizer_test.go` - Deleted (moved to backend)
- ✅ `streamer/README.md` - Updated

---

## Verification

- ✅ All backend tests pass (11 tests)
- ✅ Streamer builds successfully
- ✅ Normalization logic works correctly
- ✅ Both endpoints functional
- ✅ Documentation updated

---

## Next Steps

- Normalization logic is now centralized in backend
- Easy to update normalization rules by modifying `backend/normalizer.go`
- Client remains simple and doesn't need updates for normalization changes

