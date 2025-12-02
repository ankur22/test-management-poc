.PHONY: build up down logs clean

# Detect docker compose command (v2: "docker compose", v1: "docker-compose")
DOCKER_COMPOSE := $(shell docker compose version >/dev/null 2>&1 && echo "docker compose" || echo "docker-compose")

# Build Grafana image
build:
	$(DOCKER_COMPOSE) build

# Start Grafana container
up:
	$(DOCKER_COMPOSE) up -d

# Stop Grafana container
down:
	$(DOCKER_COMPOSE) down

# View logs
logs:
	$(DOCKER_COMPOSE) logs -f grafana

# Clean up (removes containers and volumes)
clean:
	$(DOCKER_COMPOSE) down -v

# Rebuild and restart
restart: down build up

# Check if database exists
check-db:
	@if [ ! -f ../backend/test_results.db ]; then \
		echo "Warning: Database file not found at ../backend/test_results.db"; \
		echo "Creating empty database file..."; \
		touch ../backend/test_results.db; \
	fi

# Start with database check
start: check-db up
	@echo "Grafana started at http://localhost:3000"
	@echo "Login: admin / admin"

