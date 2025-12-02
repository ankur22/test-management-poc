# Extensibility Principle

**Principle:** Normalization logic should be in the client, not the backend.

## Why Extensibility Matters

**Extensibility** is a key architectural principle for this system. By keeping normalization in the client:

### Benefits

1. **Multiple Normalization Strategies**
   - Different clients can implement different normalization approaches
   - Some clients might want custom transformations
   - Others might need framework-specific handling

2. **Framework Support**
   - Easy to add support for new test frameworks (Java, JavaScript, k6, etc.)
   - Each framework can have its own normalization client
   - Backend doesn't need to know about framework-specific details

3. **Custom Transformations**
   - Clients can add custom fields or transformations
   - Business-specific logic can be in the client
   - Backend stays simple and focused on storage

4. **Independent Evolution**
   - Clients can evolve normalization independently
   - Backend API remains stable
   - No need to coordinate backend changes for normalization updates

5. **Testing Flexibility**
   - Clients can test normalization logic independently
   - Easier to mock and test
   - Backend tests focus on storage/on storage, not normalization

## Architecture

```
┌─────────────┐
│ Go Tests    │
└──────┬──────┘
       │
       ▼
┌─────────────┐      Normalize      ┌─────────────┐
│ Streamer    │ ──────────────────► │  Backend    │
│ (Client)    │                      │  (Storage)  │
└─────────────┘                      └─────────────┘
```

**Client Responsibilities:**
- Read test output (Go test JSON, JUnit XML, etc.)
- Normalize to unified schema
- Send normalized data to backend

**Backend Responsibilities:**
- Accept normalized data
- Store in database
- Provide query APIs
- Generate reports

## Example: Adding New Framework Support

To add support for Java tests:

1. **Create new client** (or extend existing one)
   - Reads JUnit XML output
   - Normalizes to same schema
   - Sends to same backend endpoint

2. **Backend unchanged**
   - No changes needed
   - Same storage schema
   - Same API endpoint

This demonstrates extensibility - new frameworks can be added without backend changes.

## Decision Record

**Date:** 2024  
**Decision:** Normalization in client, not backend  
**Rationale:** Extensibility is more important than centralized normalization  
**Status:** Implemented

---

**Remember:** Extensibility > Centralization for this system.

