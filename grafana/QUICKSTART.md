# Grafana Quick Start Guide

## Prerequisites

- Docker and Docker Compose installed
- Backend database created (or will be created automatically)

## Quick Start

### 1. Ensure Backend Database Exists

```bash
# From project root
# Option A: Backend will create it when it starts
# Option B: Create manually
touch backend/test_results.db
```

### 2. Start Grafana

```bash
cd grafana
make start
# Or: docker compose up -d
# (Note: Use "docker compose" for v2, or "docker-compose" for v1)
```

### 3. Access Grafana

- URL: http://localhost:3000
- Username: `admin`
- Password: `admin`

### 4. View Dashboard

The "Test Management Dashboard" should be automatically available:
- Go to Dashboards → Browse
- Click on "Test Management Dashboard"

## What's Included

✅ Grafana container with SQLite plugin  
✅ Dashboard automatically provisioned  
✅ Data source automatically configured  
✅ Database mounted from backend  

## Verify It Works

1. **Send test results to backend:**
   ```bash
   # From project root
   cd mock-project/backend/go
   go test -json ./... > /tmp/test-results.json
   cd ../../streamer
   ./streamer --file /tmp/test-results.json --backend-url http://localhost:8081
   ```

2. **Check Grafana dashboard:**
   - Refresh dashboard (F5 or refresh button)
   - Should see test run count increase
   - Recent test runs table should show new entries

## Troubleshooting

**Dashboard shows "No data":**
- Ensure backend has created database and stored test results
- Check database file exists: `ls -la ../backend/test_results.db`
- Verify database has data: `sqlite3 ../backend/test_results.db "SELECT COUNT(*) FROM test_runs;"`

**Container won't start:**
- Check logs: `docker logs test-management-grafana` or `make logs`
- Verify database path is correct in docker-compose.yml
- Ensure Docker has permissions to access database file
- If using Docker Compose v2, use `docker compose` instead of `docker-compose`

**Can't access Grafana:**
- Check port 3000 is not in use: `lsof -i :3000`
- Verify container is running: `docker ps | grep grafana`

## Stop Grafana

```bash
cd grafana
make down
# Or: docker compose down
```

## Clean Up

```bash
cd grafana
make clean
# Removes containers and volumes (dashboard configs will be lost)
```

