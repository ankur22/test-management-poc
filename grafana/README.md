# Grafana Dashboards

Grafana dashboard JSON files for visualizing test results from the backend database.

## Quick Start with Docker

### Option 1: Docker Compose (Recommended)

```bash
# From project root
cd grafana

# Using Makefile (auto-detects docker compose vs docker-compose)
make start

# Or manually:
docker compose up -d
# (or: docker-compose up -d if using v1)

# Access Grafana at http://localhost:3000
# Login: admin / admin
```

The dashboard will be automatically provisioned and ready to use.

### Option 2: Docker Build

```bash
# Build image
docker build -t test-management-grafana .

# Run container
docker run -d \
  --name test-management-grafana \
  -p 3000:3000 \
  -v $(pwd)/../backend/test_results.db:/var/lib/grafana/data/test_results.db:ro \
  test-management-grafana
```

## Dashboard: Test Management Dashboard

**File:** `dashboards/test-management-dashboard.json`

### Panels

1. **Total Test Runs** - Stat panel showing count of test runs in the last 7 days
2. **Pass Rate** - Stat panel showing percentage of passed tests (with color thresholds)
3. **Recent Test Runs** - Table panel showing the last 10 test runs with:
   - Test run ID
   - Project
   - Test suite
   - Test type
   - Tool
   - Status (color-coded: green=passed, red=failed, yellow=skipped)
   - Created timestamp
   - GitHub issue ID (if linked)
   - Pipeline run ID (if available)

## Container Configuration

### Docker Compose Setup

The `docker-compose.yml` file:
- Builds Grafana image with SQLite plugin pre-installed
- Mounts backend database as read-only volume
- Provisions dashboards and datasources automatically
- Exposes Grafana on port 3000
- Persists Grafana configuration in named volume

### Environment Variables

- `GF_SECURITY_ADMIN_USER` - Admin username (default: admin)
- `GF_SECURITY_ADMIN_PASSWORD` - Admin password (default: admin)
- `GF_INSTALL_PLUGINS` - Plugins to install

### Volumes

- **Database:** Backend's `test_results.db` mounted read-only at `/var/lib/grafana/data/test_results.db`
- **Grafana Storage:** Persistent volume for Grafana data (dashboards, users, etc.)

## Data Source Configuration

The SQLite data source is automatically configured via provisioning:
- **Type:** SQLite (marcusolsson-sqlite-datasource plugin)
- **Path:** `/var/lib/grafana/data/test_results.db` (mounted from backend)
- **UID:** `sqlite` (used in dashboard JSON)

## SQL Queries Used

**Total Test Runs:**
```sql
SELECT COUNT(*) as total 
FROM test_runs 
WHERE created_at >= datetime('now', '-7 days')
```

**Pass Rate:**
```sql
SELECT 
  CASE 
    WHEN COUNT(*) = 0 THEN 0 
    ELSE ROUND(100.0 * SUM(CASE WHEN status = 'passed' THEN 1 ELSE 0 END) / COUNT(*), 2) 
  END as pass_rate
FROM test_runs 
WHERE created_at >= datetime('now', '-7 days')
```

**Recent Test Runs:**
```sql
SELECT 
  id,
  project,
  test_suite,
  test_type,
  tool,
  status,
  datetime(created_at) as created_at,
  github_issue_id,
  pipeline_run_id
FROM test_runs
ORDER BY created_at DESC
LIMIT 10
```

## Importing Dashboard (Manual)

If not using Docker:

1. **Via Grafana UI:**
   - Go to Dashboards → Import
   - Upload `dashboards/test-management-dashboard.json`
   - Select SQLite data source (UID: `sqlite`)
   - Click Import

2. **Via Provisioning:**
   - Copy dashboard JSON to Grafana provisioning directory
   - Configure in `provisioning/dashboards/dashboards.yml`
   - Restart Grafana

## Customization

- **Time Range:** Adjust `timeFrom` and `$To` variables or use time picker
- **Refresh Interval:** Change `refresh` field in dashboard JSON (default: 30s)
- **Panel Sizes:** Adjust `gridPos` values (h=height, w=width, x/y=position)
- **Query Time Range:** Modify `datetime('now', '-7 days')` in SQL queries

## Troubleshooting

### Container won't start
- Check database file exists: `../backend/test_results.db`
- Verify file permissions (readable by Grafana user)
- Check Docker logs: `docker logs test-management-grafana`

### Dashboard shows "No data"
- Verify database is mounted correctly
- Check database path in datasource config matches volume mount
- Verify database contains test_runs table
- Ensure backend has created the database first

### SQL queries fail
- Check SQLite plugin is installed (included in Dockerfile)
- Verify table names match (test_runs, test_results)
- Check column names match schema

## Integration with Backend

The Grafana container mounts the backend's SQLite database:
- Database path: `../backend/test_results.db`
- Mount point: `/var/lib/grafana/data/test_results.db`
- Access: Read-only (Grafana only reads, backend writes)

**Important:** Ensure the backend has created the database before starting Grafana, or create it manually:
```bash
touch backend/test_results.db
```

## Production Considerations

For production:
- Change default admin password via environment variables
- Use Docker secrets for credentials
- Configure proper volume mounts
- Set up SSL certificates
- Use Docker networks for service isolation
