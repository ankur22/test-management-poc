# Quick Data Verification Guide

## Current Status
✅ Database file exists: `backend/test_results.db`  
⚠️ Database is empty (0 bytes) - needs initialization

## Quick Verification Methods

### Method 1: Using Grafana Explore (Recommended)

1. **Open Grafana**: http://localhost:3000
2. **Login**: admin / admin
3. **Go to Explore** (compass icon in left menu)
4. **Select SQLite** datasource
5. **Run this query**:

```sql
SELECT name FROM sqlite_master WHERE type='table';
```

**Expected Result:**
- If empty: No rows returned
- If initialized: Should show `test_runs` and `test_results` tables

### Method 2: Command Line (if sqlite3 installed)

```bash
# Check tables
sqlite3 backend/test_results.db ".tables"

# Count records
sqlite3 backend/test_results.db "SELECT COUNT(*) FROM test_runs;"
sqlite3 backend/test_results.db "SELECT COUNT(*) FROM test_results;"

# View data
sqlite3 backend/test_results.db "SELECT * FROM test_runs LIMIT 5;"
```

### Method 3: Install sqlite3 in Grafana Container

```bash
# Install sqlite3 in container (one-time)
docker exec -u root test-management-grafana apk add sqlite3

# Then query
docker exec test-management-grafana sqlite3 /var/lib/grafana/data/test_results.db ".tables"
```

### Method 4: Test Queries in Grafana

Once you have data, use these queries in Grafana Explore:

**Check if data exists:**
```sql
SELECT COUNT(*) as total FROM test_runs;
```

**View recent runs:**
```sql
SELECT * FROM test_runs ORDER BY created_at DESC LIMIT 10;
```

**Pass rate:**
```sql
SELECT 
  COUNT(*) as total,
  SUM(CASE WHEN status = 'passed' THEN 1 ELSE 0 END) as passed,
  ROUND(100.0 * SUM(CASE WHEN status = 'passed' THEN 1 ELSE 0 END) / COUNT(*), 2) as pass_rate
FROM test_runs;
```

## Initialize Database

The database will be initialized when:
1. Backend server starts and connects to the database
2. First test result is sent to the backend

To initialize manually, start the backend:
```bash
cd backend
go run .
```

Then send a test request (see `backend/README.md` for examples).
