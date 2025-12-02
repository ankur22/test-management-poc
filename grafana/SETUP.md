# Grafana Dashboard Setup Guide

## Prerequisites

1. **Grafana installed** (version 8.0+)
2. **SQLite data source plugin** (optional, for direct DB access)
   - Plugin: `marcusolsson-sqlite-datasource`
   - Install via: `grafana-cli plugins install marcusolsson-sqlite-datasource`

## Option 1: Direct SQLite Connection (Recommended for MVP)

### Step 1: Install SQLite Plugin

```bash
grafana-cli plugins install marcusolsson-sqlite-datasource
# Restart Grafana
sudo systemctl restart grafana-server  # or your restart command
```

### Step 2: Configure Data Source

1. Go to Grafana UI → Configuration → Data Sources → Add data source
2. Select "SQLite"
3. Configure:
   - **Path:** `/absolute/path/to/test_results.db` (from backend)
   - **Name:** `SQLite` (or your preferred name)
   - **UID:** `sqlite` (update dashboard JSON if different)

### Step 3: Import Dashboard

1. Go to Dashboards → Import
2. Upload `grafana/dashboards/test-management-dashboard.json`
3. Select the SQLite data source
4. Click Import

## Option 2: Backend API Endpoint (Future Enhancement)

If direct SQLite access isn't available, the backend can expose query endpoints:

```go
// backend/api/grafana.go
GET /api/grafana/test-runs/count
GET /api/grafana/test-runs/pass-rate
GET /api/grafana/test-runs/recent
```

Then use Grafana's JSON API data source instead.

## Dashboard Panels

### Panel 1: Total Test Runs
- **Type:** Stat
- **Query:** Count of test runs in last 7 days
- **Display:** Number with green color

### Panel 2: Pass Rate
- **Type:** Stat  
- **Query:** Percentage of passed tests
- **Display:** Percentage with color thresholds:
  - Red: < 70%
  - Yellow: 70-90%
  - Green: > 90%

### Panel 3: Recent Test Runs
- **Type:** Table
- **Query:** Last 10 test runs
- **Columns:** ID, Project, Test Suite, Type, Tool, Status, Created At, GitHub Issue ID, Pipeline Run ID
- **Status Column:** Color-coded (green=passed, red=failed, yellow=skipped)

## SQL Queries Reference

All queries use SQLite datetime functions:

```sql
-- Total runs (last 7 days)
SELECT COUNT(*) as total 
FROM test_runs 
WHERE created_at >= datetime('now', '-7 days')

-- Pass rate (last 7 days)
SELECT 
  CASE 
    WHEN COUNT(*) = 0 THEN 0 
    ELSE ROUND(100.0 * SUM(CASE WHEN status = 'passed' THEN 1 ELSE 0 END) / COUNT(*), 2) 
  END as pass_rate
FROM test_runs 
WHERE created_at >= datetime('now', '-7 days')

-- Recent runs (last 10)
SELECT 
  id, project, test_suite, test_type, tool, status,
  datetime(created_at) as created_at,
  github_issue_id, pipeline_run_id
FROM test_runs
ORDER BY created_at DESC
LIMIT 10
```

## Troubleshooting

### Dashboard shows "No data"
- Verify database path is correct and accessible
- Check Grafana has read permissions on database file
- Verify database contains test_runs table

### SQL queries fail
- Check SQLite plugin is installed and enabled
- Verify table names match (test_runs, test_results)
- Check column names match schema

### Status colors not showing
- Verify field overrides are applied to "status" column
- Check value mappings are configured correctly

## Customization

- **Time Range:** Adjust `timeFrom` and `$To` variables or use time picker
- **Refresh Interval:** Change `refresh` field in dashboard JSON (default: 30s)
- **Panel Sizes:** Adjust `gridPos` values (h=height, w=width, x/y=position)
- **Query Time Range:** Modify `datetime('now', '-7 days')` in SQL queries

