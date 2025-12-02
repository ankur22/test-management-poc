#!/bin/bash
# Script to run tests and stream results to backend

set -e

echo "=== Test Management System - Run Tests and Stream ==="
echo ""

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if docker-compose is available
if command -v docker-compose &> /dev/null; then
    DOCKER_COMPOSE="docker-compose"
elif command -v docker &> /dev/null && docker compose version &> /dev/null; then
    DOCKER_COMPOSE="docker compose"
else
    echo "Error: docker-compose or 'docker compose' not found"
    exit 1
fi

# Check if services are running
echo -e "${YELLOW}Checking services...${NC}"
if ! $DOCKER_COMPOSE ps backend | grep -q "Up"; then
    echo "Backend service is not running. Starting services..."
    $DOCKER_COMPOSE up -d backend grafana
    echo "Waiting for backend to be healthy..."
    sleep 5
fi

# Ensure backend is healthy
echo -e "${YELLOW}Waiting for backend to be ready...${NC}"
for i in {1..30}; do
    if curl -s http://localhost:8081/test-results > /dev/null 2>&1; then
        echo -e "${GREEN}Backend is ready!${NC}"
        break
    fi
    if [ $i -eq 30 ]; then
        echo "Error: Backend did not become ready"
        exit 1
    fi
    sleep 1
done

# Run Go tests and output JSON
echo -e "${YELLOW}Running Go tests in mock-project...${NC}"
cd mock-project/backend/go

# Run tests with JSON output
echo "go test -count=1 -v -race -json ./..."
go test -count=1 -v -race -json ./... > test-results.json 2>&1 || true

if [ ! -s test-results.json ]; then
    echo "Warning: test-results.json is empty"
fi

# Count test events
EVENT_COUNT=$(grep -c '"Action"' test-results.json 2>/dev/null || echo "0")
echo "Found $EVENT_COUNT test events"

cd ../../..

# Stream results to backend
echo -e "${YELLOW}Streaming test results to backend...${NC}"

# Run streamer container
$DOCKER_COMPOSE run --rm streamer \
    --file /tests/test-results.json \
    --backend-url http://backend:8080 \
    --project mock-project \
    --test-type unit

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Test results successfully streamed to backend!${NC}"
    echo ""
    echo "View results in Grafana: http://localhost:3000"
    echo "Login: admin / admin"
else
    echo "Error: Failed to stream test results"
    exit 1
fi

