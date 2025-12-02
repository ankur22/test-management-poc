# Test Management System Agents

This directory contains agent definitions for building a test management system that aggregates, normalizes, and reports on test results from multiple tools and frameworks.

## Available Agents

### 1. `test-management-pm-agent.md`
**Role:** Product Manager  
**Focus:** MVP definition, requirement clarification, scope management  
**Key Responsibilities:**
- Ask "why" to identify essential features
- Define MVP boundaries and prioritize features
- Work with stakeholders to clarify requirements
- Ensure minimal implementation for maximum value

### 2. `fullstack-agent.md`
**Role:** Full Stack Developer  
**Focus:** Mock website creation with comprehensive test coverage  
**Key Responsibilities:**
- Create mock website (Go, Java, JavaScript backends + frontend)
- Write tests across multiple frameworks (Go tests, Java JUnit, Jest, k6 load, k6 browser)
- Ensure tests can be run in CI/CD pipelines
- Output test results in parseable formats

### 3. `test-streaming-agent.md`
**Role:** Test Result Streaming & Normalization Expert  
**Focus:** Collecting and normalizing test results from diverse sources  
**Key Responsibilities:**
- Stream test results from CI/CD pipelines
- Normalize results from Go, Java, JavaScript, k6, k6-browser into unified schema
- Work with backend agent on data schema
- Link test results to GitHub issues

### 4. `backend-agent.md`
**Role:** Backend Engineer  
**Focus:** Go server and database for test result storage  
**Key Responsibilities:**
- Build Go-based backend service
- Design and implement database schema
- Provide APIs for test result ingestion and querying
- Ensure efficient querying for Grafana dashboards

### 5. `github-actions-agent.md`
**Role:** GitHub Actions CI/CD Expert  
**Focus:** Test execution pipelines and result streaming  
**Key Responsibilities:**
- Create GitHub Actions workflows for all test types
- Integrate streaming tool to send results to backend
- Link test results to GitHub issues and pipeline runs
- Ensure proper error handling and reporting

### 6. `github-api-agent.md`
**Role:** GitHub API Integration Expert  
**Focus:** Linking GitHub issues to test results  
**Key Responsibilities:**
- Integrate with GitHub API to read issues
- Identify test-related issues (via labels)
- Link issues to test runs bidirectionally
- Enable navigation from Grafana → GitHub issues → pipelines

### 7. `grafana-agent.md`
**Role:** Grafana Dashboard Expert  
**Focus:** Test result visualization and reporting  
**Key Responsibilities:**
- Create Grafana dashboards for test metrics
- Visualize test trends, pass/fail rates, and failures
- Include links to GitHub issues, pipelines, and actions
- Design actionable dashboards for QA teams

## Usage

Each agent file follows the structure recommended in the [GitHub article on writing great agents.md files](https://github.blog/ai-and-ml/github-copilot/how-to-write-a-great-agents-md-lessons-from-over-2500-repositories/):

- **Persona:** Clear role definition and expertise
- **Project Knowledge:** Tech stack, file structure, and project context
- **Tools:** Available commands and utilities
- **Standards:** Naming conventions, code style examples
- **Boundaries:** What to always do, ask first, and never do

## Workflow

The agents work together in this order:

1. **PM Agent** → Clarifies requirements and defines MVP
2. **Fullstack Agent** → Creates mock project with tests
3. **Backend Agent** → Builds storage and API layer
4. **Streaming Agent** → Creates normalization and streaming tools
5. **GitHub Actions Agent** → Sets up CI/CD pipelines
6. **GitHub API Agent** → Links issues to test results
7. **Grafana Agent** → Creates visualization dashboards

## Project Context

See `normalization_test_runs_reporting.md` for the full project requirements and goals.

