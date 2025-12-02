# Docker Setup Guide

## Docker Compose Versions

There are two versions of Docker Compose:
- **v2 (newer):** `docker compose` (as a Docker plugin)
- **v1 (legacy):** `docker-compose` (standalone binary)

## Check Your Version

```bash
# Check if you have Docker Compose v2
docker compose version

# Check if you have Docker Compose v1
docker-compose --version
```

## Installation

### Docker Compose v2 (Recommended)

Docker Compose v2 comes bundled with Docker Desktop. If you have Docker Desktop, you already have it.

**macOS (Docker Desktop):**
- Download from: https://www.docker.com/products/docker-desktop
- Docker Compose v2 is included

**Linux:**
```bash
# Install Docker Compose v2 plugin
sudo apt-get update
sudo apt-get install docker-compose-plugin

# Verify
docker compose version
```

### Docker Compose v1 (Legacy)

If you need the standalone version:

```bash
# macOS
brew install docker-compose

# Linux
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# Verify
docker-compose --version
```

## Using the Makefile

The Makefile automatically detects which version you have:

```bash
make start    # Works with both v1 and v2
make build    # Works with both v1 and v2
make down     # Works with both v1 and v2
```

## Manual Commands

### Docker Compose v2
```bash
docker compose up -d
docker compose down
docker compose logs -f grafana
docker compose build
```

### Docker Compose v1
```bash
docker-compose up -d
docker-compose down
docker-compose logs -f grafana
docker-compose build
```

## Troubleshooting

**"command not found: docker-compose"**
- You likely have Docker Compose v2
- Use `docker compose` (with space) instead
- Or use the Makefile which auto-detects

**"command not found: docker compose"**
- Install Docker Compose v2 plugin
- Or install Docker Desktop (includes v2)
- Or use Docker Compose v1 (`docker-compose`)

**Makefile works but manual commands don't**
- The Makefile auto-detects your version
- Check what it's using: `make start` (will show the command it uses)

