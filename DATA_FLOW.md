# Data Flow Documentation

## Where Data is Stored

### Database Location

**Docker Volume**: `backend-data` (shared between backend and Grafana)

**Backend Container**:
- Database path: `/app/data/test_results.db`
- Environment variable: `DB_PATH=/app/data/test_results.db`
- Volume mount: `backend-data:/app/data`

**Grafana Container**:
- Database path: `/var/lib/grafana/db/test_results.db`
- Volume mount: `backend-data:/var/lib/grafana/db:ro` (read-only)
- Datasource config: Points to `/var/lib/grafana/db/test_results.db`

### Data Flow

```
1. Tests Run (mock-project/backend/go)
   ↓
   go test -json > test-results.json
   
2. Streamer Container
   ↓
   Reads: /tests/test-results.json (mounted from mock-project/backend/go)
   Normalizes: Go test JSON → NormalizedTestRun
   Sends: POST http://backend:8080/test-results
   
3. Backend Container
   ↓
   Receives: NormalizedTestRun JSON
   Stores: SQLite database at /app/data/test_results.db
   (Volume: backend-data)
   
4. Grafana Container
   ↓
   Reads: /var/lib/grafana/db/test_results.db
   (Same volume: backend-data, mounted read-only)
   Visualizes: Dashboard queries SQLite via frser-sqlite-datasource plugin
```

## Verifying Data

### Check Backend Database

```bash
# Access backend container
docker compose exec backend sh

# Install sqlite3 (one-time)
apk add sqlite

# Query database
sqlite3 /app/data/test_results.db "SELECT COUNT(*) FROM test_runs;"
sqlite3 /app/data/test_results.db "SELECT * FROM test_runs ORDER BY created_at DESC LIMIT 5;"
```

### Check Grafana Database Access

```bash
# Access Grafana container
docker compose exec grafana sh

# Verify file exists and is readable
ls -lh /var/lib/grafana/db/test_results.db
test -r /var/lib/grafana/db/test_results.db && echo "Readable"
```

### Check via Grafana UI

1. Go to http://localhost:3000
2. Login: admin / admin
3. Go to **Explore** → Select **SQLite** datasource
4. Run query:
```sql
SELECT COUNT(*) as total FROM test_runs;
```

## Troubleshooting

### No Data in Grafana

1. **Check if data exists in backend**:
   ```bash
   docker compose exec backend sh -c 'apk add sqlite && sqlite3 /app/data/test_results.db "SELECT COUNT(*) FROM test_runs;"'
   ```

2. **Check Grafana can access database**:
   ```bash
   docker compose exec grafana ls -lh /var/lib/grafana/db/test_results.db
   ```

3. **Check Grafana datasource**:
   - Configuration → Data Sources → SQLite
   - Click "Save & Test"
   - Should show "Data source is working"

4. **Check dashboard queries**:
   - Open dashboard
   - Click panel → Inspect → Query
   - Verify SQL queries are correct

5. **Check time range**:
   - Dashboard defaults to "Last 7 days"
   - If data is older, adjust time range

### Common Issues

**Issue**: Dashboard shows "No data"
- **Cause**: Time range filter excludes data
- **Fix**: Change time range to "Last 30 days" or "All time"

**Issue**: Datasource test fails
- **Cause**: Database path incorrect or file not readable
- **Fix**: Verify path in datasource config matches volume mount

**Issue**: Data not appearing after streaming
- **Cause**: Dashboard not refreshed
- **Fix**: Click refresh button or wait for auto-refresh (30s)

## Database Schema

Tables:
- `test_runs` - Test run metadata
- `test_results` - Individual test case results

See `backend/SCHEMA.md` for full schema details.

