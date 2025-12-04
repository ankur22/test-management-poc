# GitHub Actions Implementation Plan

## Overview

This document outlines the plan for implementing GitHub Actions workflows to run mock-project tests and stream results to the local backend via ngrok tunnel.

**Backend URL:** `https://supermasculine-heteroecious-warner.ngrok-free.dev`

## Architecture Decision: Binary vs Docker

**Decision: Use Go binaries directly (no Docker in GitHub Actions)**

**Rationale:**
- ✅ Faster execution (no Docker image pulls/builds)
- ✅ Simpler setup (just build and run binaries)
- ✅ Streamer is a static Go binary (CGO_ENABLED=0) - perfect for GitHub Actions
- ✅ Mock server is also Go - can build as binary
- ✅ Less complexity, faster CI runs
- ✅ GitHub Actions runners already has Go, Node.js available
- ⚠️ **k6 must be built from master** (JSON summary feature not in releases yet)

**Alternative (Docker):** Would require building/pulling images, more overhead, slower runs.

---

## Test Execution Flow Analysis

Based on `run-tests-and-stream.sh`, we need to run:

### 1. Go Tests
- **Location:** `mock-project/backend/go`
- **Command:** `go test -count=1 -v -race -json ./... > test-results.json`
- **Output:** JSONL format (one JSON object per line)
- **Streamer:** `./streamer --file test-results.json --backend-url $BACKEND_URL --tool go --test-type unit`

### 2. JavaScript/Jest Tests
- **Location:** `mock-project/tests/javascript`
- **Setup:** `npm install` (if node_modules missing)
- **Command:** `npm run test:json`
- **Output:** `jest-results.json` (single JSON object)
- **Streamer:** `./streamer --file jest-results.json --backend-url $BACKEND_URL --tool jest --test-type unit`

### 3. k6 Load Tests
- **Location:** `mock-project/tests/k6/load`
- **Prerequisites:** Mock server running at `http://localhost:8082`
- **Command:** `BACKEND_URL=http://localhost:8082 k6 run --summary-export=summary.json --new-machine-readable-summary=true backend-load.js`
- **Output:** `summary.json`
- **Streamer:** `./streamer --file summary.json --backend-url $BACKEND_URL --tool k6 --test-type load`

### 4. k6 Browser Tests
- **Location:** `mock-project/tests/k6/browser`
- **Prerequisites:** Mock server running at `http://localhost:8082`, Chrome available
- **Command:** `BACKEND_URL=http://localhost:8082 k6 run --summary-export=summary.json --new-machine-readable-summary=true frontend-e2e.js`
- **Output:** `summary.json` + Chrome version from logs
- **Chrome Version:** Extract from k6 logs: `msg="chrome version: 143.0.7499.40"`
- **Streamer:** `CHROME_VERSION=... ./streamer --file summary.json --backend-url $BACKEND_URL --tool k6-browser --test-type browser`

---

## Implementation Plan

### Phase 1: Build Streamer Binary

**Workflow:** `.github/workflows/build-streamer.yml` (optional - can build inline)

**Approach:** Build streamer binary in each workflow (fast, simple)

```yaml
- name: Build streamer
  run: |
    cd streamer
    go build -o streamer .
    chmod +x streamer
```

**Output:** `streamer/streamer` binary (Linux amd64)

---

### Phase 1.5: Build k6 from Master (Required for k6 Tests)

**⚠️ CRITICAL:** k6 must be built from master branch for JSON summary feature.

**Reusable step for k6 workflows:**

```yaml
- name: Build k6 from master
  run: |
    # Install build dependencies
    sudo apt-get update
    sudo apt-get install -y git make gcc
    
    # Clone and build k6 from master
    git clone --depth 1 --branch master https://github.com/grafana/k6.git /tmp/k6-build
    cd /tmp/k6-build
    
    # Build k6 (takes ~2-3 minutes)
    make build
    
    # Install to PATH
    sudo cp k6 /usr/local/bin/k6
    sudo chmod +x /usr/local/bin/k6
    
    # Verify installation
    k6 version
    echo "k6 built successfully from master branch"
```

**Build Time:** ~2-3 minutes per workflow run

**Note:** We use `--depth 1` to minimize clone time, but full clone may be needed if k6's build system requires git history.

---

### Phase 2: Go Tests Workflow

**File:** `.github/workflows/go-tests.yml`

**Steps:**
1. Checkout code
2. Setup Go (actions/setup-go@v5)
3. Build streamer binary
4. Run Go tests: `go test -count=1 -v -race -json ./mock-project/backend/go/... > test-results.json`
5. Stream results: `./streamer/streamer --file test-results.json --backend-url ${{ secrets.BACKEND_URL }} --tool go --test-type unit --project mock-project --pipeline-run-id ${{ github.run_id }}`
6. Continue on error for streaming (don't fail workflow if backend unreachable)

**Environment Variables:**
- `BACKEND_URL`: From GitHub Secrets (`https://supermasculine-heteroecious-warner.ngrok-free.dev`)
- `GITHUB_RUN_ID`: Auto-provided by GitHub Actions
- `GITHUB_SHA`: Auto-provided (commit SHA)

---

### Phase 3: JavaScript Tests Workflow

**File:** `.github/workflows/javascript-tests.yml`

**Steps:**
1. Checkout code
2. Setup Node.js (actions/setup-node@v4)
3. Build streamer binary
4. Install dependencies: `cd mock-project/tests/javascript && npm install`
5. Run tests: `npm run test:json`
6. Stream results: `./streamer/streamer --file mock-project/tests/javascript/jest-results.json --backend-url ${{ secrets.BACKEND_URL }} --tool jest --test-type unit --project mock-project --pipeline-run-id ${{ github.run_id }}`

**Environment Variables:**
- Same as Go tests

---

### Phase 4: k6 Load Tests Workflow

**File:** `.github/workflows/k6-load-tests.yml`

**Steps:**
1. Checkout code
2. Setup Go (for building mock server and k6)
3. **Build k6 from master branch** (required for JSON summary feature)
4. Build streamer binary
5. **Build mock server binary:**
   ```bash
   cd mock-project/backend/go
   go build -o mock-server .
   ```
6. **Start mock server in background:**
   ```bash
   cd mock-project/backend/go
   PORT=8082 ./mock-server &
   # Wait for server to be ready
   for i in {1..30}; do
     curl -s http://localhost:8082/ > /dev/null && break || sleep 1
   done
   ```
7. Run k6 load test: `BACKEND_URL=http://localhost:8082 k6 run --summary-export=summary.json --new-machine-readable-summary=true mock-project/tests/k6/load/backend-load.js`
8. Stream results: `./streamer/streamer --file mock-project/tests/k6/load/summary.json --backend-url ${{ secrets.BACKEND_URL }} --tool k6 --test-type load --project mock-project --pipeline-run-id ${{ github.run_id }}`

**Environment Variables:**
- `BACKEND_URL` (for k6): `http://localhost:8082` (mock server)
- `BACKEND_URL` (for streamer): From secrets (ngrok URL)

**k6 Build Time:** ~2-3 minutes (one-time per workflow run)

---

### Phase 5: k6 Browser Tests Workflow

**File:** `.github/workflows/k6-browser-tests.yml`

**Steps:**
1. Checkout code
2. Setup Go (for building mock server and k6)
3. **Build k6 from master branch** (required for JSON summary feature + browser support - see Phase 1.5)
4. Build streamer binary
5. Build mock server binary (same as load tests)
6. Start mock server in background (same as load tests)
7. **Run k6 browser test and capture output:**
   ```bash
   K6_OUTPUT=$(BACKEND_URL=http://localhost:8082 k6 run --summary-export=summary.json --new-machine-readable-summary=true mock-project/tests/k6/browser/frontend-e2e.js 2>&1 || true)
   echo "$K6_OUTPUT"
   ```
8. **Extract Chrome version from logs:**
   ```bash
   CHROME_VERSION=$(echo "$K6_OUTPUT" | grep -i "chrome version:" | sed -E 's/.*msg="chrome version: ([0-9]+\.[0-9]+\.[0-9]+\.[0-9]+)".*/\1/' | head -1)
   ```
9. Stream results with Chrome version: `CHROME_VERSION=$CHROME_VERSION ./streamer/streamer --file mock-project/tests/k6/browser/summary.json --backend-url ${{ secrets.BACKEND_URL }} --tool k6-browser --test-type browser --project mock-project --pipeline-run-id ${{ github.run_id }}`

**Environment Variables:**
- `CHROME_VERSION`: Extracted from k6 logs
- `BACKEND_URL` (for k6): `http://localhost:8082`
- `BACKEND_URL` (for streamer): From secrets

**k6 Build Time:** ~2-3 minutes (one-time per workflow run)

**Note:** Chrome is already available in GitHub Actions runners (Ubuntu), so no additional setup needed for browser tests.

---

## Workflow Structure

### Common Pattern

```yaml
name: Test Type Name

on:
  push:
    branches: [main, master]
  pull_request:
    branches: [main, master]
  workflow_dispatch:

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.21'
      
      - name: Build streamer
        run: |
          cd streamer
          go build -o streamer .
          chmod +x streamer
      
      - name: Run tests
        # Test-specific steps
        run: |
          # Run tests, generate JSON output
      
      - name: Stream results to backend
        env:
          BACKEND_URL: ${{ secrets.BACKEND_URL }}
          PIPELINE_RUN_ID: ${{ github.run_id }}
        run: |
          ./streamer/streamer \
            --file <test-results.json> \
            --backend-url "$BACKEND_URL" \
            --tool <tool> \
            --test-type <type> \
            --project mock-project \
            --pipeline-run-id "$PIPELINE_RUN_ID" || echo "Warning: Failed to stream results"
        continue-on-error: true
```

---

## Mock Server Setup

### Option 1: Build and Run Binary (Recommended)

**Pros:**
- ✅ Fast (no Docker overhead)
- ✅ Simple (just build and run)
- ✅ Works well in GitHub Actions

**Implementation:**
```yaml
- name: Build mock server
  run: |
    cd mock-project/backend/go
    go build -o mock-server .
    
- name: Start mock server
  run: |
    cd mock-project/backend/go
    PORT=8082 ./mock-server &
    # Wait for server
    for i in {1..30}; do
      curl -s http://localhost:8082/ > /dev/null && break || sleep 1
    done
```

### Option 2: Use Docker Compose (Alternative)

**Pros:**
- ✅ Matches local setup exactly
- ✅ Easy to manage

**Cons:**
- ⚠️ Slower (Docker image build/pull)
- � More complex

**Implementation:**
```yaml
- name: Start mock server
  run: |
    docker compose --profile manual up -d mock-server
    # Wait for server...
```

**Recommendation:** Use Option 1 (binary) for speed and simplicity.

---

## k6 Setup

**⚠️ IMPORTANT: Must build k6 from master branch**

The `--summary-export` with `--new-machine-readable-summary=true` feature is only available in k6 master branch, not in released versions. Therefore, we must build k6 from source.

### Build k6 from Master Branch

**Required for:** k6 load tests and k6 browser tests workflows

**Implementation:**

```yaml
- name: Build k6 from master
  run: |
    # Install dependencies for building k6
    sudo apt-get update
    sudo apt-get install -y git make gcc
    
    # Clone k6 repository
    git clone https://github.com/grafana/k6.git /tmp/k6
    cd /tmp/k6
    
    # Checkout master branch
    git checkout master
    git pull origin master
    
    # Build k6 binary
    make build
    
    # Install k6 binary to PATH
    sudo cp k6 /usr/local/bin/k6
    sudo chmod +x /usr/local/bin/k6
    
    # Verify k6 version and features
    k6 version
    k6 run --help | grep -i "summary-export" || echo "Warning: summary-export flag not found"
```

**Alternative: Build and cache k6 binary**

To speed up subsequent runs, we can cache the k6 binary:

```yaml
- name: Cache k6 binary
  id: cache-k6
  uses: actions/cache@v4
  with:
    path: /tmp/k6-bin/k6
    key: k6-master-${{ hashFiles('.github/workflows/k6-load-tests.yml') }}
    restore-keys: |
      k6-master-

- name: Build k6 from master (if not cached)
  if: steps.cache-k6.outputs.cache-hit != 'true'
  run: |
    sudo apt-get update
    sudo apt-get install -y git make gcc
    git clone https://github.com/grafana/k6.git /tmp/k6-build
    cd /tmp/k6-build
    git checkout master
    git pull origin master
    make build
    mkdir -p /tmp/k6-bin
    cp k6 /tmp/k6-bin/k6
    
- name: Install k6 binary
  run: |
    sudo cp /tmp/k6-bin/k6 /usr/local/bin/k6
    sudo chmod +x /usr/local/bin/k6
    k6 version
```

**Note:** Building k6 from source takes ~2-3 minutes. Caching helps but adds complexity. For POC, building each time is acceptable.

**Dependencies:**
- Go (already available via setup-go action)
- Git, make, gcc (install in workflow)
- Chrome/Chromium (for browser tests - already available in GitHub Actions runners)

---

## GitHub Secrets Configuration

**Required Secret:**
- `BACKEND_URL`: `https://supermasculine-heteroecious-warner.ngrok-free.dev`

**Setup:**
1. Go to repository → Settings → Secrets and variables → Actions
2. New repository secret:
   - Name: `BACKEND_URL`
   - Value: `https://supermasculine-heteroecious-warner.ngrok-free.dev`

---

## Error Handling Strategy

### Test Execution
- **If tests fail:** Workflow fails (expected behavior)
- **If tests pass but streaming fails:** Workflow passes but logs warning (`continue-on-error: true`)

### Backend Connectivity
- **If backend unreachable:** Log warning, don't fail workflow
- **Rationale:** Don't block CI/CD if backend is temporarily unavailable

### Mock Server
- **If mock server fails to start:** Workflow fails (tests can't run)
- **If mock server not ready:** Workflow fails (timeout after 30 seconds)

---

## Workflow Files to Create

1. `.github/workflows/go-tests.yml` - Go unit tests
2. `.github/workflows/javascript-tests.yml` - Jest tests
3. `.github/workflows/k6-load-tests.yml` - k6 load tests
4. `.github/workflows/k6-browser-tests.yml` - k6 browser tests

**Optional:** `.github/workflows/all-tests.yml` - Run all tests in parallel (matrix strategy)

---

## Testing Strategy

### Local Testing
1. Test each workflow file syntax: `yamllint .github/workflows/*.yml`
2. Test locally using `act` (GitHub Actions local runner): `act -j test`

### GitHub Testing
1. Push to feature branch
2. Create PR to trigger workflows
3. Verify workflows run successfully
4. Check results appear in local Grafana dashboard

---

## Implementation Order

1. **Go Tests Workflow** (simplest, no dependencies)
2. **JavaScript Tests Workflow** (needs Node.js setup)
3. **k6 Load Tests Workflow** (needs mock server)
4. **k6 Browser Tests Workflow** (needs mock server + Chrome version extraction)

---

## Questions to Resolve

1. **Workflow triggers:** Push + PR to main/master only, or all branches?
   - **Recommendation:** Push + PR to main/master for now (can expand later)

2. **Parallel vs Sequential:** Run all tests in parallel or sequentially?
   - **Recommendation:** Parallel (faster CI runs)

3. **Artifact storage:** Should we store test result JSON files as artifacts?
   - **Recommendation:** Yes, for debugging (store for 7 days)

4. **Workflow status:** Should workflow fail if streaming fails?
   - **Recommendation:** No, log warning but pass (backend might be temporarily unavailable)

---

## Next Steps

1. Create `.github/workflows/` directory
2. Implement Go tests workflow first (simplest)
3. Test locally with `act` or push to GitHub
4. Verify results appear in Grafana
5. Implement remaining workflows one by one
6. Test end-to-end: Push → GitHub Actions → Results → Local Grafana

