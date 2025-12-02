# Decision: Normalization Logic in Client (Reverted)

**Date:** 2024  
**Status:** Implemented  
**Agents Involved:** @test-streaming-agent, @backend-agent, @test-management-pm-agent

---

## Decision

**Normalization logic belongs in the client (streamer), not the backend.**

### Rationale: Extensibility

**Why normalization in client is better:**
- ✅ **Extensibility** - Different clients can implement different normalization strategies
- ✅ **Framework support** - Easy to add support for new test frameworks (Java, JavaScript, k6) without backend changes
- ✅ **Custom transformations** - Clients can add custom fields or transformations as needed
- ✅ **Independent evolution** - Clients can evolve normalization independently
- ✅ **Testing flexibility** - Easier to test normalization logic independently

**PM Agent Perspective:**
- Extensibility is more important than centralized normalization
- System should support multiple frameworks and customizations
- Backend should focus on storage, clients handle transformation

---

## Architecture

### Current Design (Normalization in Client)

```
Go Tests → JSON File → Streamer (normalizes) → Backend (stores)
```

**Benefits:**
- Client controls normalization strategy
- Easy to add new frameworks (create new client)
- Backend stays simple and focused
- Maximum extensibility

### Why Not Backend?

Moving normalization to backend would:
- ❌ Require backend changes for new frameworks
- ❌ Limit customization options
- ❌ Make system less extensible
- ❌ Couple backend to specific test formats

---

## Implementation

### Streamer (Client)
- **Location:** `streamer/normalizer.go`
- **Responsibility:** Normalize Go test JSON to unified schema
- **Extensibility:** Can be extended or replaced for other frameworks

### Backend
- **Location:** `backend/handlers.go`
- **Responsibility:** Accept normalized data and store in database
- **Simplicity:** Focused on storage, not transformation

---

## Files Structure

### Streamer
- ✅ `streamer/normalizer.go` - Normalization logic
- ✅ `streamer/normalizer_test.go` - Normalization tests
- ✅ `streamer/models.go` - Normalized schema models
- ✅ `streamer/reader.go` - JSON file reader
- ✅ `streamer/client.go` - HTTP client to backend
- ✅ `streamer/main.go` - CLI interface

### Backend
- ✅ `backend/handlers.go` - Accepts normalized data
- ✅ `backend/models.go` - Normalized schema models
- ✅ `backend/database.go` - Storage logic
- ✅ `backend/main.go` - Server entry point
- ❌ No normalization logic (removed)

---

## Extensibility Example

To add support for Java tests:

1. **Create new client** (or extend streamer):
   ```go
   // java-streamer/main.go
   func NormalizeJUnitXML(xmlFile string) (*NormalizedTestRun, error) {
       // Custom normalization for JUnit
   }
   ```

2. **Backend unchanged:**
   - Same endpoint: `POST /test-results`
   - Same schema: `NormalizedTestRun`
   - No backend changes needed

This demonstrates extensibility - new frameworks can be added without backend changes.

---

## Verification

- ✅ All streamer tests pass (4 tests)
- ✅ All backend tests pass (6 tests)
- ✅ Normalization logic works correctly
- ✅ Backend accepts normalized data
- ✅ Documentation updated

---

## Key Principle

**Extensibility > Centralization**

The system is designed for extensibility. Normalization in clients allows:
- Multiple normalization strategies
- Framework-specific handling
- Custom transformations
- Independent client evolution

Backend focuses on what it does best: storage and querying.

---

## References

- See `EXTENSIBILITY.md` for detailed extensibility principles
- See `streamer/normalizer.go` for normalization implementation
- See `backend/handlers.go` for API endpoint

