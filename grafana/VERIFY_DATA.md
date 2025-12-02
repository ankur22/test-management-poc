# Verifying SQLite Data Source

This guide shows multiple ways to verify data in the SQLite database used by Grafana.

## Method 1: Direct SQLite Query (Command Line)

### From Host Machine

```bash
# Check if database exists and its size
ls -lh backend/test_results.db

# Query database directly using sqlite3
sqlite3 backend/test_results.db

# Once in sqlite3 prompt:
.tables                    # List all tables
.schema                    # Show schema
SELECT COUNT(*) FROM test_runs;
SELECT COUNT(*) FROM test_results;
SELECT * FROM test_runs LIMIT 5;
SELECT * FROM test_results LIMIT 5;
.exit                      # Exit sqlite3
```

### From Docker Container

```bash
# Access database inside Grafana container
docker exec -it test-management-grafana sqlite3 /var/lib/grafana/data/test_results.db

# Or run queries directly
docker exec test-management-grafana sqlite3 /var/lib/grafana/data/test_results.db "SELECT COUNT(*) FROM test_runs;"
docker exec test-management-grafana sqlite3 /var/lib/grafana/data/test_results.db "SELECT * FROM test_runs LIMIT 5;"
```

## Method 2: Through Grafana UI

### Step 1: Access Grafana
- Navigate to http://localhost:3000
- Login: admin / admin

### Step 2: Explore Data Source
1. Go to **Configuration** → **Data Sources**
2. Click on **SQLite** datasource
3. Click **Explore** button (or go to **Explore** from left menu)
4. Select **SQLite** as data source

### Step 3: Run Test Queries

**Check if tables exist:**
```sql
SELECT name FROM sqlite_master WHERE type='table';
```

**Count test runs:**
```sql
SELECT COUNT(*) as total_runs FROM test_runs;
```

**View recent test runs:**
```sql
SELECT 
  id,
  project,
  test_suite,
  tool,
  status,
  created_at
FROM test_runs
ORDER BY created_at DESC
LIMIT 10;
```

**View test results:**
```sql
SELECT 
  tr.id as run_id,
  tr.test_suite,
  tr.status as run_status,
  t.name as test_name,
  t.status as test_status,
  t.duration_ms
FROM test_runs tr
LEFT JOIN test_results t ON tr.id = t.test_run_id
ORDER BY tr.created_at DESC
LIMIT 20;
```

**Pass rate:**
```sql
SELECT 
  COUNT(*) as total_runs,
  SUM(CASE WHEN status = 'passed' THEN 1 ELSE 0 END) as passed,
  SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END) as failed,
  ROUND(100.0 * SUM(CASE WHEN status = 'passed' THEN 1 ELSE 0 END) / COUNT(*), 2) as pass_rate
FROM test_runs;
```

## Method 3: Check Database Schema

Verify tables and structure exist:

```bash
# From host
sqlite3 backend/test_results.db ".schema"

# From container
docker exec test-management-grafana sqlite3 /var/lib/grafana/data/test_results.db ".schema"
```

Expected output should show:
- `test_runs` table with columns: id, project, test_suite, test_type, tool, status, start_time, end_time, duration_ms, github_issue_id, pipeline_run_id, created_at
- `test_results` table with columns: id, test_run_id, name, status, duration_ms, error, created_at

## Method 4: Verify Data Source Connection in Grafana

1. Go to **Configuration** → **Data Sources** → **SQLite**
2. Scroll down and click **Save & Test**
3. Should show: "Data source is working"

If there's an error, check:
- Database file path: `/var/lib/grafana/data/test_results.db`
- File permissions (should be readable)
- Database file exists

## Method 5: Check Backend Server Logs

If you're sending data to the backend:

```bash
# Check backend server logs
# (assuming backend is running)
curl http://localhost:8081/test-results -X POST -H "Content-Type: application/json" -d @sample-test-run.json

# Verify data was saved
sqlite3 backend/test_results.db "SELECT * FROM test_runs ORDER BY created_at DESC LIMIT 1;"
```

## Troubleshooting

### Database is Empty (0 bytes)

If the database file is empty or 0 bytes:
1. The backend server needs to initialize the schema
2. Start the backend server: `cd backend && go run .`
3. Send a test request to create the schema
4. Or manually initialize: The schema is created on first connection

### Database Not Found

If Grafana can't find the database:
1. Check volume mount in `docker-compose.yml`
2. Verify path: `../backend/test_results.db:/var/lib/grafana/data/test_results.db:ro`
3. Ensure database file exists: `ls -lh backend/test_results.db`
4. Check container logs: `docker compose logs grafana`

### Permission Issues

If you get permission errors:
```bash
# Fix permissions on host
chmod 644 backend/test_results.db

# Or recreate with proper permissions
touch backend/test_results.db
chmod 644 backend/test_results.db
```

## Quick Verification Script

Create a script to quickly check data:

```bash
#!/bin/bash
# verify-db.sh

DB_PATH="backend/test_results.db"

echo "=== Database File Info ==="
ls -lh "$DB_PATH"

echo -e "\n=== Table Counts ==="
sqlite3 "$DB_PATH" <<EOF
SELECT 'test_runs' as table_name, COUNT(*) as count FROM test_runs
UNION ALL
SELECT 'test_results', COUNT(*) FROM test_results;
EOF

echo -e "\n=== Recent Test Runs ==="
sqlite3 "$DB_PATH" "SELECT id, test_suite, tool, status, created_at FROM test_runs ORDER BY created_at DESC LIMIT 5;"
```

Run it:
```bash
chmod +x verify-db.sh
./verify-db.sh
```

