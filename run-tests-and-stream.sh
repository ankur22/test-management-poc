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

# Stream Go test results to backend
echo -e "${YELLOW}Streaming Go test results to backend...${NC}"

# Run streamer container for Go tests
$DOCKER_COMPOSE run --rm streamer \
    --file /tests/test-results.json \
    --backend-url http://backend:8080 \
    --project mock-project \
    --tool go \
    --test-type unit

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Go test results successfully streamed to backend!${NC}"
else
    echo "Error: Failed to stream Go test results"
    exit 1
fi

# Run JavaScript tests and output JSON
echo -e "${YELLOW}Running JavaScript tests in mock-project...${NC}"
cd mock-project/tests/javascript

# Check if node_modules exists, if not install dependencies
if [ ! -d "node_modules" ]; then
    echo "Installing JavaScript test dependencies..."
    npm install
fi

# Run tests with JSON output
echo "npm run test:json"
npm run test:json 2>&1 || true

if [ ! -f "jest-results.json" ]; then
    echo "Warning: jest-results.json was not created"
    cd ../../..
else
    echo "JavaScript tests completed, jest-results.json created"
    cd ../../..
fi

# Stream JavaScript test results to backend
if [ -f "mock-project/tests/javascript/jest-results.json" ]; then
    echo -e "${YELLOW}Streaming JavaScript test results to backend...${NC}"
    
    # Run streamer container for Jest tests
    $DOCKER_COMPOSE run --rm -v "$(pwd)/mock-project/tests/javascript:/jest-tests" streamer \
        --file /jest-tests/jest-results.json \
        --backend-url http://backend:8080 \
        --project mock-project \
        --tool jest \
        --test-type unit
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ JavaScript test results successfully streamed to backend!${NC}"
    else
        echo "Warning: Failed to stream JavaScript test results (continuing anyway)"
    fi
fi

echo ""
echo -e "${GREEN}✓ All test results successfully streamed to backend!${NC}"
echo ""
echo "View results in Grafana: http://localhost:3000"
echo "Login: admin / admin"

