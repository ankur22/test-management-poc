# How to Engage Multiple Agents for Milestone 1

This guide walks you through using the agent.md files to coordinate multiple agents in building Milestone 1.

---

## How Agent References Work

In GitHub Copilot (or similar AI coding assistants), you can reference agents using the `@agent-name` syntax:

```
@agent-name Please do [task]
```

The AI will read the corresponding `agents/agent-name.md` file to understand the agent's role, boundaries, and capabilities.

---

## Milestone 1 Agent Workflow (Sequential)

Here's the sequential order for engaging agents - complete each step and verify before moving to the next:

### Step 1: Create Mock Go Application
**Agent:** `@fullstack-agent`  
**Command:**
```
@fullstack-agent Create a simple Go REST API application in mock-project/backend/go/ with 2-3 endpoints and 5-10 unit tests. The tests should output JSON format using `go test -json`. Follow the structure outlined in MILESTONES.md section 1.1.
```

**What happens:**
- Agent reads `agents/fullstack-agent.md` to understand its role
- Creates Go application with tests
- Ensures tests output JSON format
- Writes to `mock-project/` directory only

**Verification:**
- Run `go test -json ./mock-project/backend/go/...` to verify output
- Confirm JSON format is parseable

**✅ Complete this step before moving to Step 2**

---

### Step 2: Create Backend Service
**Agent:** `@backend-agent`  
**Command:**
```
@backend-agent Create a Go HTTP server in backend/ with a POST /test-results endpoint and SQLite database. Use the schema from MILESTONES.md section 1.2. The server should accept normalized test results and store them.
```

**What happens:**
- Agent reads `agents/backend-agent.md` to understand its role
- Creates Go server with SQLite database
- Implements POST endpoint for test results
- Sets up database schema

**Verification:**
- Start server: `go run ./backend/cmd/server`
- Test endpoint: `curl -X POST http://localhost:8081/test-results -d @test-data.json`
- Verify data is stored in database

**✅ Complete this step before moving to Step 3**

---

### Step 3: Create Streaming Tool
**Agent:** `@test-streaming-agent`  
**Command:**
```
@test-streaming-agent Create a command-line tool in streamer/ that reads Go test JSON output from stdin, normalizes it according to the schema in MILESTONES.md section 1.4, and sends it to the backend API. The tool should be usable like: `go test -json ./... | ./streamer --backend-url http://localhost:8081`
```

**What happens:**
- Agent reads `agents/test-streaming-agent.md` to understand its role
- Creates streaming tool that reads from stdin
- Implements normalization logic for Go test format
- Sends normalized data to backend API

**Dependencies:**
- Needs backend API to be ready (Step 1.2)
- Needs to understand Go test JSON format (can reference Step 1.1 output)

**Verification:**
- Test: `go test -json ./mock-project/... | ./streamer --backend-url http://localhost:8081`
- Verify data appears in backend database

**✅ Complete this step before moving to Step 4**

---

### Step 4: Create Grafana Dashboard
**Agent:** `@grafana-agent`  
**Command:**
```
@grafana-agent Create a Grafana dashboard JSON file in grafana/dashboards/ that displays test results from the backend database. Include panels for: total test runs, pass rate, and recent test runs table. Reference MILESTONES.md section 1.5 for requirements.
```

**What happens:**
- Agent reads `agents/grafana-agent.md` to understand its role
- Creates Grafana dashboard JSON
- Configures data source connection
- Creates basic visualization panels

**Dependencies:**
- Needs backend database to exist (Step 1.2)
- Needs test data to visualize (Steps 1.1 + 1.3)

**Verification:**
- Import dashboard into Grafana
- Verify it displays data from database
- Confirm all panels show correct data

**✅ Milestone 1 Complete!**

---

## Recommended Approach: Sequential Execution

**For Milestone 1, we'll use sequential execution** - one agent at a time, verifying each step before moving to the next. This ensures:
- Clear dependencies are met
- Each component works before integration
- Easier debugging when issues arise
- Better understanding of the system as it's built

### Sequential Workflow

```
1. @fullstack-agent → Create mock app
   ↓ [Verify: go test -json works]
   
2. @backend-agent → Create backend
   ↓ [Verify: server runs, accepts POST]
   
3. @test-streaming-agent → Create streamer
   ↓ [Verify: end-to-end flow works]
   
4. @grafana-agent → Create dashboard
   ↓ [Verify: dashboard shows data]
```

**Why Sequential?**
- ✅ Clear dependencies: Each step builds on the previous
- ✅ Easier debugging: Issues are isolated to one component
- ✅ Better verification: Test each piece before moving on
- ✅ Simpler coordination: No need to sync between agents
- ✅ Learning: Understand each component as it's built

**Note:** While steps 1.1 and 1.2 (mock app and backend) are technically independent, we'll still do them sequentially to keep things simple and ensure each works before moving forward.

---

## Best Practices

### 1. Always Reference Context
Include relevant context in your commands:

```
✅ Good:
@backend-agent Create a Go server following the schema in MILESTONES.md section 1.2

❌ Bad:
@backend-agent Create a server
```

### 2. Verify Each Step
Don't move to the next step until the current one works:

```
✅ Good:
@fullstack-agent Create mock app
[Run: go test -json ./mock-project/...]
[Verify output]
[Then proceed to next step]

❌ Bad:
@fullstack-agent Create mock app
@backend-agent Create backend
@test-streaming-agent Create streamer
[Try to run everything at once]
```

### 3. Use Checkboxes in MILESTONES.md
Update the milestone document as you progress:

```markdown
### 1.1 Mock Go Application
- [x] Simple Go application created
- [x] Tests output JSON format
- [ ] Verified end-to-end
```

### 4. Work Sequentially
Complete each step fully before moving to the next:

```
✅ Step 1: Create mock app → Verify → Move to Step 2
✅ Step 2: Create backend → Verify → Move to Step 3
✅ Step 3: Create streamer → Verify → Move to Step 4
✅ Step 4: Create dashboard → Verify → Done!
```

**Note:** Even if steps seem independent, doing them sequentially ensures each component works before integration.

### 5. Handle Conflicts Gracefully
If agents create conflicting code:

```
@backend-agent I see there's a conflict in the API schema. 
The streaming agent needs field X, but your schema doesn't include it. 
Can you update the schema to match what's in MILESTONES.md section 1.4?
```

---

## Example Full Workflow (Sequential)

Here's a complete example conversation flow following sequential execution:

### Step 1: Mock Go Application
```
You: @fullstack-agent Create a simple Go REST API in mock-project/backend/go/ with 2-3 endpoints and unit tests. Tests should output JSON using `go test -json`. See MILESTONES.md section 1.1.

[Agent creates files]

You: [Verify: Run `go test -json ./mock-project/backend/go/...` and confirm JSON output]
```

### Step 2: Backend Service
```
You: @backend-agent Create a Go HTTP server in backend/ with POST /test-results endpoint and SQLite database. Use the schema from MILESTONES.md section 1.2.

[Agent creates files]

You: [Verify: Start server, test POST endpoint with sample data]
```

### Step 3: Streaming Tool
```
You: @test-streaming-agent Create a command-line tool in streamer/ that reads Go test JSON from stdin, normalizes it per MILESTONES.md section 1.4, and sends to backend API.

[Agent creates tool]

You: [Verify: Test end-to-end: `go test -json ./mock-project/... | ./streamer --backend-url http://localhost:8081`]
```

### Step 4: Grafana Dashboard
```
You: @grafana-agent Create a Grafana dashboard in grafana/dashboards/ that displays test results. Include panels for total runs, pass rate, and recent runs table. See MILESTONES.md section 1.5.

[Agent creates dashboard]

You: [Verify: Import dashboard, verify it shows data from previous test runs]
```

---

## Troubleshooting

### Agent Doesn't Follow Instructions
```
@agent-name I asked you to create X, but you created Y. Please review agents/agent-name.md and MILESTONES.md section X.Y and follow those requirements exactly.
```

### Agents Create Conflicting Code
```
@agent-1 @agent-2 There's a conflict between your implementations. 
@agent-1 created schema A, but @agent-2 needs schema B. 
Please coordinate and align on the schema defined in MILESTONES.md section X.Y.
```

### Agent Modifies Wrong Files
```
@agent-name You modified files outside your allowed directory. 
According to agents/agent-name.md, you should only write to [directory]. 
Please revert changes outside that directory and redo your work.
```

---

## Quick Reference: Agent Responsibilities

| Agent | Directory | Key Deliverable |
|-------|-----------|----------------|
| `@fullstack-agent` | `mock-project/` | Go app + tests |
| `@backend-agent` | `backend/` | Go server + DB |
| `@test-streaming-agent` | `streamer/` | Streaming tool |
| `@grafana-agent` | `grafana/` | Dashboard JSON |

---

## Next Steps

1. **Start with Step 1.1**: Engage `@fullstack-agent` to create the mock app
2. **Verify**: Test that `go test -json` works
3. **Continue**: Move to Step 1.2 with `@backend-agent`
4. **Update MILESTONES.md**: Check off completed items as you go
5. **Iterate**: Fix issues before moving to next step

Ready to start? Begin with:
```
@fullstack-agent Create a simple Go REST API application in mock-project/backend/go/ with 2-3 endpoints and 5-10 unit tests. The tests should output JSON format using `go test -json`. Follow the structure outlined in MILESTONES.md section 1.1.
```

