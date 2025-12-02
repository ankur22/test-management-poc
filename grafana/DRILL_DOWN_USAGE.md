# Test Suite Drill-Down Dashboard Usage

## Overview

The drill-down feature allows you to navigate from the test suites overview to detailed views of individual test runs for a specific test suite.

## Dashboards

### 1. Test Management Dashboard (Overview)
**UID:** `test-management`  
**Path:** `/d/test-management/test-management-dashboard`

Shows a table of all test suites with aggregated metrics:
- Test suite name
- Total runs
- Passed/Failed/Skipped counts
- Pass rate percentage
- Last run timestamp
- Latest status

### 2. Test Suite Detail Dashboard (Drill-Down)
**UID:** `test-suite-detail`  
**Path:** `/d/test-suite-detail/test-suite-detail`

Shows detailed information for a selected test suite:
- **Panel 1:** Test Runs Table - All test runs for the selected suite
- **Panel 2:** Individual Test Cases - All individual test cases from those runs

## How to Use

### Method 1: Using Dashboard Link
1. Open the **Test Management Dashboard**
2. Click the **"Test Suite Detail"** link in the top-right corner
3. Select a test suite from the dropdown at the top
4. View detailed test runs and individual test cases

### Method 2: Direct Navigation
1. Navigate directly to: `http://localhost:3000/d/test-suite-detail/test-suite-detail`
2. Select a test suite from the dropdown
3. View detailed information

### Method 3: URL Parameters (Future Enhancement)
You can pass the test suite as a URL parameter:
```
http://localhost:3000/d/test-suite-detail/test-suite-detail?var-test_suite=go
```

## Detail Dashboard Features

### Test Runs Table
Shows all test runs for the selected test suite:
- Test Run ID
- Project
- Test Type (unit/integration/load/browser)
- Tool (go/java/jest/k6)
- Status (color-coded)
- Created timestamp
- Duration
- GitHub Issue ID (if linked)
- Pipeline Run ID (if available)

### Individual Test Cases Table
Shows all individual test cases from test runs:
- Test Run ID (links back to the run)
- Run Status
- Test Case Name
- Test Status (color-coded)
- Duration
- Error Message (if failed)

## Filtering

Both dashboards filter data to the **last 30 days** by default. You can:
- Adjust the time range using Grafana's time picker
- Change the time range in the dashboard JSON if needed

## Navigation

- **Back Link:** The detail dashboard includes a "Back to Test Suites Overview" link in the top-right
- **Breadcrumbs:** Use Grafana's breadcrumb navigation to move between dashboards

## Customization

To modify the drill-down behavior:

1. **Change Time Range:** Edit the `time.from` and `time.to` fields in the dashboard JSON
2. **Add More Panels:** Add additional panels to show trends, charts, or other metrics
3. **Modify Queries:** Update the SQL queries in the `targets` section of each panel
4. **Add Variables:** Add more template variables for filtering (project, tool, test type, etc.)

## Example SQL Queries

**Test Runs for Suite:**
```sql
SELECT 
  id,
  project,
  test_type,
  tool,
  status,
  datetime(created_at) as created_at,
  duration_ms,
  github_issue_id,
  pipeline_run_id
FROM test_runs
WHERE test_suite = '$test_suite'
  AND created_at >= datetime('now', '-30 days')
ORDER BY created_at DESC
```

**Individual Test Cases:**
```sql
SELECT 
  tr.id as test_run_id,
  tr.status as run_status,
  t.name,
  t.status,
  t.duration_ms,
  t.error
FROM test_results t
JOIN test_runs tr ON t.test_run_id = tr.id
WHERE tr.test_suite = '$test_suite'
  AND tr.created_at >= datetime('now', '-30 days')
ORDER BY tr.created_at DESC, t.name ASC
```

