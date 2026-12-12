# Test Management System (POC)

A containerized system for aggregating, normalizing, and reporting test results from multiple sources.

## Architecture

```
┌─────────────┐
│ Mock Project│
│   Tests     │
└──────┬──────┘
       │ (JSON output)
       ▼
┌─────────────┐      ┌─────────────┐      ┌─────────────┐
│   Streamer  │─────▶│   Backend   │─────▶│  Grafana    │
│  (Normalize)│      │  (Storage)  │      │ (Dashboard) │
└─────────────┘      └─────────────┘      └─────────────┘
```

## Quick Start

### 1. Start All Services

```bash
docker compose up -d
```

This starts:
- **Backend** (port 8081) - Stores normalized test results
- **Grafana** (port 3000) - Visualizes test results

### 2. Run Tests and Stream Results

```bash
./run-tests-and-stream.sh
```

This script:
1. Runs Go tests in `mock-project/backend/go`
2. Outputs JSON test results
3. Streams results to backend via streamer container
4. Data is automatically available in Grafana

### 3. View Results

- **Grafana Dashboard**: http://localhost:3000
  - Login: `admin` / `admin`
- **Backend API**: http://localhost:8081

## Manual Usage

### Run Tests Manually

```bash
cd mock-project/backend/go
go test -json ./... > test-results.json
```

### Stream Results Manually

```bash
docker compose run --rm streamer \
  --file /tests/test-results.json \
  --backend-url http://backend:8080 \
  --project mock-project \
  --test-type unit
```

## Services

### Backend (`backend/`)
- **Port**: 8081 (host) / 8080 (container)
- **Database**: SQLite (persisted in Docker volume)
- **Endpoint**: `POST /test-results` - Accepts normalized test results

### Streamer (`streamer/`)
- **Purpose**: Normalizes test results and sends to backend
- **Usage**: Run manually via `docker compose run`
- **Input**: Go test JSON file (`go test -json`)

### Grafana (`grafana/`)
- **Port**: 3000
- **Login**: admin / admin
- **Datasource**: SQLite (connected to backend database)
- **Dashboards**: Auto-provisioned from `grafana/dashboards/`

## Docker Compose Commands

```bash
# Start all services
docker compose up -d

# View logs
docker compose logs -f backend
docker compose logs -f grafana

# Stop all services
docker compose down

# Stop and remove volumes (clears database)
docker compose down -v

# Rebuild services
docker compose build

# Check service status
docker compose ps
```

## Project Structure

```
.
├── backend/              # Backend service (Go)
│   ├── Dockerfile
│   ├── main.go
│   └── ...
├── streamer/             # Test result streaming tool (Go)
│   ├── Dockerfile
│   ├── main.go
│   └── ...
├── grafana/             # Grafana dashboards and config
│   ├── Dockerfile
│   ├── dashboards/
│   └── provisioning/
├── mock-project/        # Test project with tests
│   └── backend/go/
├── docker-compose.yml   # Main orchestration file
└── run-tests-and-stream.sh  # Test runner script
```

## Environment Variables

### Backend
- `PORT` - Server port (default: 8080, exposed on host as 8081)
- `DB_PATH` - Database file path (default: `/app/data/test_results.db`)

### Grafana
- `GF_SECURITY_ADMIN_USER` - Admin username (default: admin)
- `GF_SECURITY_ADMIN_PASSWORD` - Admin password (default: admin)
- `GF_INSTALL_PLUGINS` - Plugins to install (frser-sqlite-datasource)

## Troubleshooting

### Backend not starting
```bash
docker compose logs backend
```

### Database not accessible in Grafana
- Check that backend has initialized the database
- Verify volume mount: `docker compose exec backend ls -la /app/data`

### Streamer can't connect to backend
- Ensure backend is running: `docker compose ps`
- Check network: `docker compose network ls`
- Use service name `backend` (not `localhost`) in container

## Development

### Rebuild Services
```bash
docker compose build --no-cache
docker compose up -d
```

### Access Container Shells
```bash
docker compose exec backend sh
docker compose exec grafana sh
```

## Next Steps

- Add more test types (Java, JavaScript, k6)
- Add GitHub Actions integration
- Enhance Grafana dashboards
- Add GitHub issue linking

