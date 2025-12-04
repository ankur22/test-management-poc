# Issue-to-Test Mapping: Problem Analysis & Solutions

## Problem Statement

**Current Behavior:**
- When a PR "Fixes #123" runs tests, ALL tests in the test run get linked to issue #123
- This includes both NEW tests (added for issue #123) and EXISTING tests (that existed before)
- Historical context is lost: can't tell which tests validate which features

**Example Scenario:**
```
Issue #123: "Add authentication endpoint"
PR: "Fixes #123"

Test Run includes:
- TestLoginEndpoint (NEW - added for issue #123) ✅ Should be linked
- TestHandleIndex (EXISTING - from issue #50) ❌ Shouldn't be linked
- TestHandleHello (EXISTING - from issue #30) ❌ Shouldn't be linked
```

**Current Result:** All 3 tests get `github_issue_id = "123"`  
**Desired Result:** Only `TestLoginEndpoint` should be linked to issue #123

---

## Value Analysis

### ✅ **YES, There IS Value in Tracking Issue → Specific Test Mapping**

**Benefits:**

1. **Feature Traceability**
   - Know which tests validate which features
   - Understand test coverage per feature
   - Track test evolution over time

2. **Test Maintenance**
   - When removing a feature, know which tests to remove
   - When refactoring, understand test dependencies
   - Identify orphaned tests (tests without linked issues)

3. **Code Review**
   - Reviewers know which tests to focus on
   - Easier to verify feature is properly tested
   - Understand test changes in context of feature

4. **Debugging & Analysis**
   - When feature fails, see only relevant tests
   - Filter test results by feature/issue
   - Analyze test flakiness per feature

5. **Historical Context**
   - Understand why tests were added
   - Track test coverage growth over time
   - See test changes per feature

**Value Score: HIGH** ⭐⭐⭐⭐⭐

---

## Solution Approaches

### Approach 1: Track Test First-Seen Date (Automatic Detection)

**How It Works:**
- Track when each test name first appears in database
- Link test to issue only if test appears for first time in that test run
- Automatic detection - no manual intervention needed

**Implementation:**
```sql
-- New table to track test history
CREATE TABLE test_history (
  test_name TEXT NOT NULL,
  test_suite TEXT NOT NULL,
  tool TEXT NOT NULL,
  first_seen_at TIMESTAMP NOT NULL,
  first_seen_issue_id TEXT,  -- Issue when test first appeared
  PRIMARY KEY (test_name, test_suite, tool)
);

-- Logic in backend:
-- When saving test run:
-- 1. For each test, check if it exists in test_history
-- 2. If NEW (not in history), insert into test_history with current issue_id
-- 3. Link test to issue only if it's new
```

**Pros:**
- ✅ Automatic - no manual work
- ✅ Accurate for new tests
- ✅ Preserves historical context
- ✅ Works retroactively (as tests are added)

**Cons:**
- ❌ Doesn't handle test renames
- ❌ Doesn't handle tests moved between suites
- ❌ May miss tests if first run didn't have issue ID
- ❌ Complex logic for edge cases

**Complexity:** Medium  
**Accuracy:** High (for new tests)

---

### Approach 2: Explicit Test-to-Issue Mapping (Manual/Convention)

**How It Works:**
- Developers explicitly tag tests with issue number
- Use test naming convention: `TestLoginEndpoint_Issue123`
- Or use test metadata/tags: `@issue(123)`
- Or manual mapping file: `test-issue-mapping.json`

**Implementation Options:**

**Option 2a: Test Naming Convention**
```go
// Go test
func TestLoginEndpoint_Issue123(t *testing.T) {
    // Test implementation
}

// JavaScript test
describe('Login Endpoint #123', () => {
  test('should authenticate user', () => {
    // Test implementation
  });
});
```

**Option 2b: Test Metadata/Tags**
```go
// Go test with build tag
//go:build issue123
func TestLoginEndpoint(t *testing.T) {
    // Test implementation
}

// JavaScript test with JSDoc
/**
 * @issue 123
 */
test('login endpoint works', () => {
  // Test implementation
});
```

**Option 2c: Mapping File**
```json
// test-issue-mapping.json
{
  "TestLoginEndpoint": "123",
  "TestLoginInvalidCredentials": "123",
  "TestLoginMissingFields": "123"
}
```

**Pros:**
- ✅ Explicit and clear
- ✅ Works for any scenario
- ✅ Developer has full control
- ✅ Can handle test renames/moves

**Cons:**
- ❌ Requires discipline from developers
- ❌ Manual work required
- ❌ Easy to forget/omit
- ❌ Doesn't work retroactively

**Complexity:** Low-Medium  
**Accuracy:** High (if followed)

---

### Approach 3: Git-Based Detection (Analyze Git History)

**How It Works:**
- Analyze git history to find when test was added
- Match test addition commit to PR/issue
- Link test to issue based on git history

**Implementation:**
```bash
# Find when test was added
git log --all --full-history -- "**/auth_test.go" | grep "TestLoginEndpoint"

# Match commit to PR/issue
git log --grep="#123" --oneline

# Link test to issue based on commit history
```

**Pros:**
- ✅ Automatic detection
- ✅ Works retroactively
- ✅ Accurate historical data
- ✅ No manual work

**Cons:**
- ❌ Complex implementation
- ❌ Requires git access in CI/CD
- ❌ May be slow for large repos
- ❌ Doesn't work if git history is rewritten

**Complexity:** High  
**Accuracy:** High (if git history is clean)

---

### Approach 4: Hybrid Approach (Recommended for MVP)

**How It Works:**
- **Primary:** Track test first-seen date (Approach 1)
- **Fallback:** Support explicit mapping (Approach 2a - naming convention)
- **Future:** Add git-based detection (Approach 3) for retroactive linking

**Implementation:**
1. **Automatic Detection (Primary):**
   - Track when test first appears
   - Link to issue if test is new

2. **Naming Convention (Fallback):**
   - Support `TestName_Issue123` pattern
   - Extract issue number from test name
   - Override automatic detection if explicit

3. **Database Schema:**
   ```sql
   -- Track test history
   CREATE TABLE test_history (
     test_name TEXT NOT NULL,
     test_suite TEXT NOT NULL,
     tool TEXT NOT NULL,
     first_seen_at TIMESTAMP NOT NULL,
     first_seen_issue_id TEXT,
     PRIMARY KEY (test_name, test_suite, tool)
   );

   -- Add issue_id to test_results (optional, for explicit mapping)
   ALTER TABLE test_results ADD COLUMN github_issue_id TEXT;
   ```

**Pros:**
- ✅ Best of both worlds
- ✅ Automatic for new tests
- ✅ Explicit override available
- ✅ Can evolve to git-based later

**Cons:**
- ❌ More complex than single approach
- ❌ Requires careful implementation

**Complexity:** Medium-High  
**Accuracy:** Very High

---

## Recommendation: MVP vs Future

### **For Milestone 4 (MVP):** 
**Use Test Run Level Linking (Current Approach) - Keep It Simple**

**Rationale:**
- ✅ Simplest possible implementation
- ✅ No additional database tables needed
- ✅ No complex logic required
- ✅ Provides immediate value (link test runs to issues)
- ✅ Matches current architecture (test_run level linking)
- ⚠️ Accept that all tests in a run get linked to issue (even existing ones)

**MVP Implementation:**
- Use existing `test_runs.github_issue_id` column
- Link entire test run to issue (current behavior)
- No changes needed to database schema
- No test history tracking required

**MVP Behavior:**
- When PR "Fixes #123" runs tests, entire test run gets `github_issue_id = "123"`
- All tests in that run are associated with issue #123
- Simple, straightforward, works immediately

**MVP Limitation:**
- Test run level linking (all tests in run linked to issue)
- Cannot distinguish between new tests and existing tests
- Individual test-level linking deferred to future enhancement

### **For Future Enhancement:**
**Add Approach 2 (Explicit Mapping) + Approach 3 (Git-Based)**

**Future Enhancements:**
1. Add `github_issue_id` column to `test_results` table
2. Support test naming convention: `TestName_Issue123`
3. Add git-based detection for retroactive linking
4. Dashboard filter: "Show only tests added for this issue"

---

## Database Schema Changes

### MVP (Milestone 4) - Test History Tracking

```sql
-- Track when tests first appeared
CREATE TABLE test_history (
  test_name TEXT NOT NULL,
  test_suite TEXT NOT NULL,
  tool TEXT NOT NULL,
  first_seen_at TIMESTAMP NOT NULL,
  first_seen_issue_id TEXT,  -- Issue when test first appeared
  first_seen_test_run_id TEXT,  -- Test run when test first appeared
  PRIMARY KEY (test_name, test_suite, tool)
);

CREATE INDEX idx_test_history_issue ON test_history(first_seen_issue_id);
CREATE INDEX idx_test_history_test_name ON test_history(test_name, test_suite, tool);
```

### Future Enhancement - Individual Test Linking

```sql
-- Add issue_id to individual test results
ALTER TABLE test_results ADD COLUMN github_issue_id TEXT;

CREATE INDEX idx_test_results_issue ON test_results(github_issue_id);
```

---

## Dashboard Queries

### Current (Test Run Level)
```sql
-- Show all tests for issue #123
SELECT tr.*, t.name, t.status
FROM test_runs tr
JOIN test_results t ON t.test_run_id = tr.id
WHERE tr.github_issue_id = '123'
```

### Future (Individual Test Level)
```sql
-- Show only tests added for issue #123
SELECT tr.*, t.name, t.status, t.github_issue_id
FROM test_runs tr
JOIN test_results t ON t.test_run_id = tr.id
WHERE t.github_issue_id = '123'  -- Individual test level

-- Or show tests first seen for issue #123
SELECT tr.*, t.name, t.status, th.first_seen_issue_id
FROM test_runs tr
JOIN test_results t ON t.test_run_id = tr.id
JOIN test_history th ON th.test_name = t.name 
  AND th.test_suite = tr.test_suite 
  AND th.tool = tr.tool
WHERE th.first_seen_issue_id = '123'
```

---

## Implementation Plan

### Phase 1: MVP (Milestone 4) - **CURRENT APPROACH**
- [x] Use existing `test_runs.github_issue_id` column
- [x] Link entire test run to issue (current behavior)
- [x] No additional database tables needed
- [x] No complex logic required
- [x] Simple test run level linking

**MVP Behavior:**
- PR "Fixes #123" → entire test run linked to issue #123
- All tests in run associated with issue
- Dashboard shows test runs filtered by issue

### Phase 2: Enhancement (Post-MVP) - **DEFERRED**
- [ ] Add `test_history` table to track test first-seen date
- [ ] Track which tests were added for which issues
- [ ] Add dashboard query to show "tests first seen for issue"
- [ ] Support filtering: "Show only tests added for this issue"

### Phase 3: Advanced (Future) - **DEFERRED**
- [ ] Add `github_issue_id` to `test_results` table for individual test linking
- [ ] Support test naming convention: `TestName_Issue123`
- [ ] Git-based detection for retroactive linking
- [ ] Test rename/move detection
- [ ] Advanced dashboard filters

---

## Conclusion

**Answer to Question:** 
**YES, there IS value in tracking issue → specific test mapping.**

**Recommendation:**
- **MVP (Milestone 4):** Keep it simple - test run level linking only
  - Use existing `test_runs.github_issue_id` column
  - Link entire test run to issue (current behavior)
  - No additional complexity
  - Provides immediate value: link test runs to issues

- **Future Enhancement:** Add test history tracking (Approach 1)
  - Track when tests first appear
  - Link to issue when test is new
  - Add dashboard query for "tests first seen for issue"
  - Individual test-level linking

**Trade-off:**
- MVP provides core value (test run → issue linking) with minimal complexity
- Future enhancements can add test-level granularity
- Accept that MVP links all tests in run to issue (even existing ones)
- This is acceptable for MVP - provides traceability at test run level

