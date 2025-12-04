#!/bin/bash
# Script to run tests and stream results to backend

set -e

# Get script directory for absolute paths
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "=== Test Management System - Run Tests and Stream ==="
echo ""

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Backend URL configuration
# Default to ngrok URL for testing tunnel connectivity
# Can be overridden via BACKEND_URL environment variable
BACKEND_URL="${BACKEND_URL:-https://supermasculine-heteroecious-warner.ngrok-free.dev}"
echo -e "${YELLOW}Using backend URL: ${BACKEND_URL}${NC}"

# GitHub API configuration
# GITHUB_REPOSITORY: Repository in "owner/repo" format (required for issue metadata)
# GITHUB_TOKEN: GitHub Personal Access Token (optional but recommended for higher rate limits)
GITHUB_REPOSITORY="${GITHUB_REPOSITORY:-ankur22/test-management-poc}"
GITHUB_TOKEN="${GITHUB_TOKEN:-}"

# Export for docker-compose
export GITHUB_REPOSITORY
export GITHUB_TOKEN

echo -e "${YELLOW}GitHub Repository: ${GITHUB_REPOSITORY}${NC}"
if [ -n "$GITHUB_TOKEN" ]; then
    echo -e "${GREEN}✓ GitHub token is set${NC}"
else
    echo -e "${YELLOW}⚠ GitHub token not set (optional, but recommended for higher API rate limits)${NC}"
    echo "  Set GITHUB_TOKEN environment variable to increase GitHub API rate limits"
    echo "  Without token: 60 requests/hour"
    echo "  With token: 5,000 requests/hour"
    echo ""
fi

# Verify backend is accessible via tunnel
echo -e "${YELLOW}Verifying backend connectivity via tunnel...${NC}"
if curl -s -f "$BACKEND_URL/health" > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Backend is accessible via tunnel!${NC}"
else
    echo -e "${YELLOW}Warning: Backend not accessible via tunnel at $BACKEND_URL${NC}"
    echo "  Make sure:"
    echo "  1. Backend is running: docker compose up -d backend"
    echo "  2. ngrok tunnel is running: ngrok http 8081"
    echo "  3. ngrok URL matches: $BACKEND_URL"
    echo ""
    read -p "Continue anyway? (y/N) " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        exit 1
    fi
fi
echo ""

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
else
    # Backend is running, but we should restart it if GitHub env vars changed
    # Docker Compose will pick up the new environment variables
    echo "Backend service is running. Restarting to pick up GitHub API configuration..."
    $DOCKER_COMPOSE restart backend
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
    --backend-url "$BACKEND_URL" \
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
        --backend-url "$BACKEND_URL" \
        --project mock-project \
        --tool jest \
        --test-type unit
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ JavaScript test results successfully streamed to backend!${NC}"
    else
        echo "Warning: Failed to stream JavaScript test results (continuing anyway)"
    fi
fi

# Ensure mock-project server is running for k6 tests
echo -e "${YELLOW}Ensuring mock-project server is running for k6 tests...${NC}"
if ! curl -s http://localhost:8082/ > /dev/null 2>&1; then
    echo "Mock-project server is not running. Starting it..."
    $DOCKER_COMPOSE --profile manual up -d mock-server
    echo "Waiting for mock-project server to be ready..."
    sleep 3
    
    # Wait for mock-project server to be ready
    for i in {1..30}; do
        if curl -s http://localhost:8082/ > /dev/null 2>&1; then
            echo -e "${GREEN}Mock-project server is ready!${NC}"
            break
        fi
        if [ $i -eq 30 ]; then
            echo "Error: Mock-project server did not become ready"
            exit 1
        fi
        sleep 1
    done
else
    echo -e "${GREEN}Mock-project server is already running!${NC}"
fi

# Run k6 load tests and output JSON
echo -e "${YELLOW}Running k6 load tests...${NC}"
cd mock-project/tests/k6/load

# Check if k6 is installed
if ! command -v k6 &> /dev/null; then
    echo "Warning: k6 is not installed. Skipping k6 load tests."
    echo "  Install k6: brew install k6"
    cd ../../..
else
    # Run k6 load test with summary export
    echo "k6 run --summary-export=summary.json --new-machine-readable-summary=true backend-load.js"
    BACKEND_URL=http://localhost:8082 k6 run --summary-export=summary.json --new-machine-readable-summary=true backend-load.js 2>&1 || true

    if [ ! -f "summary.json" ]; then
        echo "Warning: summary.json was not created for k6 load test"
        cd ../../..
    else
        echo "k6 load test completed, summary.json created"
        # Get absolute path BEFORE changing directories
        K6_LOAD_DIR="$(pwd)"
        cd ../../..

        # Stream k6 load test results to backend
        echo -e "${YELLOW}Streaming k6 load test results to backend...${NC}"
        
        if [ ! -f "$K6_LOAD_DIR/summary.json" ]; then
            echo "Error: summary.json not found at $K6_LOAD_DIR/summary.json"
            echo "Current directory: $(pwd)"
            echo "Listing $K6_LOAD_DIR:"
            ls -la "$K6_LOAD_DIR" || true
        else
            echo "Found summary.json at $K6_LOAD_DIR/summary.json"
            # Run streamer container for k6 load tests
            $DOCKER_COMPOSE run --rm -v "$K6_LOAD_DIR:/k6-load-tests:ro" streamer \
                --file /k6-load-tests/summary.json \
                --backend-url "$BACKEND_URL" \
                --project mock-project \
                --tool k6 \
                --test-type load
            
            if [ $? -eq 0 ]; then
                echo -e "${GREEN}✓ k6 load test results successfully streamed to backend!${NC}"
            else
                echo "Warning: Failed to stream k6 load test results (continuing anyway)"
            fi
        fi
    fi
fi

# Run k6 browser tests and output JSON
echo -e "${YELLOW}Running k6 browser tests...${NC}"
# Ensure we're in the project root directory
cd "$SCRIPT_DIR"
cd mock-project/tests/k6/browser

# Check if k6 is installed
if ! command -v k6 &> /dev/null; then
    echo "Warning: k6 is not installed. Skipping k6 browser tests."
    echo "  Install k6: brew install k6"
    cd ../../..
else
    # Run k6 browser test with summary export and capture output
    echo "k6 run --summary-export=summary.json --new-machine-readable-summary=true frontend-e2e.js"
    
    # Capture k6 output to both display and parse for Chrome version
    K6_OUTPUT=$(BACKEND_URL=http://localhost:8082 k6 run --summary-export=summary.json --new-machine-readable-summary=true frontend-e2e.js 2>&1 || true)
    
    # Display the output
    echo "$K6_OUTPUT"
    
    # Extract Chrome version from k6 logs
    # Handle k6 structured log format: time="..." level=info msg="chrome version: 143.0.7499.40" source=console
    CHROME_VERSION=""
    if echo "$K6_OUTPUT" | grep -qi "chrome version:"; then
        # Extract version from k6 structured log format: msg="chrome version: 143.0.7499.40"
        # Pattern: look for msg="chrome version: X.X.X.X" and extract the version
        CHROME_VERSION=$(echo "$K6_OUTPUT" | grep -i "chrome version:" | sed -E 's/.*msg="chrome version: ([0-9]+\.[0-9]+\.[0-9]+\.[0-9]+)".*/\1/' | head -1)
        
        # If not found in structured format, try plain format: "chrome version: 120.0.6099.109"
        if [ -z "$CHROME_VERSION" ]; then
            CHROME_VERSION=$(echo "$K6_OUTPUT" | grep -i "chrome version:" | sed -E 's/.*[Cc]hrome [Vv]ersion:?\s*(Chromium\s+)?([0-9]+\.[0-9]+\.[0-9]+\.[0-9]+).*/\2/' | head -1)
        fi
        
        # If still empty, try extracting any version-like pattern on the same line as "chrome version"
        if [ -z "$CHROME_VERSION" ]; then
            CHROME_VERSION=$(echo "$K6_OUTPUT" | grep -i "chrome version" | grep -oE '[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+' | head -1)
        fi
        
        if [ -n "$CHROME_VERSION" ]; then
            echo "Extracted Chrome version from k6 logs: $CHROME_VERSION"
        else
            echo "Warning: Found 'chrome version:' in logs but could not extract version number"
            echo "Debug: k6 output line with 'chrome version':"
            echo "$K6_OUTPUT" | grep -i "chrome version" | head -1 || true
        fi
    else
        echo "Warning: 'chrome version:' not found in k6 output logs"
    fi
    
    # Fallback: Try to detect Chrome version on host if not found in logs
    if [ -z "$CHROME_VERSION" ]; then
        echo "Chrome version not found in k6 logs, trying to detect from host system..."
        if command -v google-chrome &> /dev/null; then
            CHROME_VERSION=$(google-chrome --version 2>&1 | grep -oE '[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+' | head -1)
        elif command -v chromium &> /dev/null; then
            CHROME_VERSION=$(chromium --version 2>&1 | grep -oE '[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+' | head -1)
        elif command -v chromium-browser &> /dev/null; then
            CHROME_VERSION=$(chromium-browser --version 2>&1 | grep -oE '[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+' | head -1)
        fi
        if [ -n "$CHROME_VERSION" ]; then
            echo "Detected Chrome version from host system: $CHROME_VERSION"
        fi
    fi

    if [ ! -f "summary.json" ]; then
        echo "Warning: summary.json was not created for k6 browser test"
        cd ../../..
    else
        echo "k6 browser test completed, summary.json created"
        # Get absolute path BEFORE changing directories
        K6_BROWSER_DIR="$(pwd)"
        cd ../../..

        # Stream k6 browser test results to backend
        echo -e "${YELLOW}Streaming k6 browser test results to backend...${NC}"
        
        if [ ! -f "$K6_BROWSER_DIR/summary.json" ]; then
            echo "Error: summary.json not found at $K6_BROWSER_DIR/summary.json"
            echo "Current directory: $(pwd)"
            echo "Listing $K6_BROWSER_DIR:"
            ls -la "$K6_BROWSER_DIR" || true
        else
            echo "Found summary.json at $K6_BROWSER_DIR/summary.json"
            # Run streamer container for k6 browser tests
            # Pass CHROME_VERSION as environment variable if detected
            if [ -n "$CHROME_VERSION" ]; then
                echo "Detected Chrome version: $CHROME_VERSION"
                $DOCKER_COMPOSE run --rm -v "$K6_BROWSER_DIR:/k6-browser-tests:ro" -e CHROME_VERSION="$CHROME_VERSION" streamer \
                    --file /k6-browser-tests/summary.json \
                    --backend-url "$BACKEND_URL" \
                    --project mock-project \
                    --tool k6-browser \
                    --test-type browser
            else
                echo "Warning: Chrome version not detected, Chrome version will not be captured"
                $DOCKER_COMPOSE run --rm -v "$K6_BROWSER_DIR:/k6-browser-tests:ro" streamer \
                    --file /k6-browser-tests/summary.json \
                    --backend-url "$BACKEND_URL" \
                    --project mock-project \
                    --tool k6-browser \
                    --test-type browser
            fi
            
            if [ $? -eq 0 ]; then
                echo -e "${GREEN}✓ k6 browser test results successfully streamed to backend!${NC}"
            else
                echo "Warning: Failed to stream k6 browser test results (continuing anyway)"
            fi
        fi
    fi
fi

echo ""
echo -e "${GREEN}✓ All test results successfully streamed to backend!${NC}"
echo ""
echo "View results in Grafana: http://localhost:3000"
echo "Login: admin / admin"

