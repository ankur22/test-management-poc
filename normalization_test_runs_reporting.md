# Normalization of test runs, and reporting

QA departments in large enterprises typically involve complex workflows and management structures. The health of a test suite directly impacts project outcomes and release decisions, making it critical to understand how tests are performing. Reporting on test state helps validate that systems are behaving as designed and meets stakeholder expectations.

Enterprise teams use many different types of testing, from functional tests (e2e, integration, unit, frontend) to non-functional tests (load, performance). These are usually automated, but manual testing still plays a role when the right tooling isn't available. Different tools have different strengths, so teams often end up using multiple testing frameworks and tools across their pipelines.

The challenge is that all these tests from different tools, pipelines, and workflows need to be aggregated, organized, normalized, and easily reported on for visibility. This observability is essential for QA departments to understand the overall health of their testing efforts. Planning is also important in these organizations, which often have more formal planning processes and comprehensive test coverage requirements compared to startups.

The challenge of aggregating, normalizing, and reporting on test results from multiple tools and pipelines is a well-recognized problem in enterprise QA departments. Organizations struggle with test result fragmentation across different CI/CD tools, testing frameworks, and environments. This fragmentation complicates the normalization process and makes it difficult to maintain consistent test environments and achieve reliable, comparable results. Tools like Allure Report, Xray, and others address parts of this challenge, but comprehensive solutions that handle aggregation, normalization, and reporting across diverse tool ecosystems remain a gap in k6's offering.

What this means is that a general workflow might look something like:

1. A project is started  
2. Project infrastructure is set up (repositories, CI/CD pipelines, test environments, etc.)  
3. A test plan is created  
4. Tests are created  
5. Tests are uploaded to SCM or equivalent shared place  
6. Tests are run in an appropriate CI/CD pipeline  
7. Test results from various tests (types/tools/pipelines) are sent to a remote server for aggregation, where they are normalized
8. A report is created and reviewed
9. The report becomes part of the release checklist

Steps 6-9 repeat iteratively as issues are identified, resolved, and tests are re-run. Such a workflow might be seen as tedious for small feature work. For large projects, in regulated industries, spanning multiple teams or even external partners, this sort of management is key to a successful project.

# What are we building

To try and solve some of these issues I am proposing the following:

* Integrate with an issue tracker to allow stakeholders to add business driven tests to help the project
* Aggregate test results from various testing tools and frameworks (e.g., k6, Playwright, Go test frameworks, Python pytest, JavaScript Jest, etc.)  
* Normalize the aggregated test results into a consistent format so that results from different tools can be compared and analyzed together  
* Generate reports and dashboards per project that show:
  * Successful runs  
  * Failed runs  
  * Trends  
  * Any other metrics that could be useful  

# How

## Proposal 1

* Test management
  * Create a custom or off the shelf tool to read the **relevant** GitHub issues
  * Have AI (*stretch*)/someone create the test, which should link back to the GitHub issue
* Result streamer
  * A custom or off the shelf tool to stream test result data from the various tools from within a GitHub Actions to the aggregator
  * It should also link to a test issue in GitHub if there is one
* Aggregator and normalizer
  * A custom tool or off the shelf tool that ingests the raw data and normalizes it into a consistent format, storing the normalized results in an appropriate data store (e.g., Mimir)
* Reporter  
  * Create Grafana dashboards and reports from the normalized data source (normalizer data stores)
  * Display the latest up-to-date test data
  * Ensure that the test management issues are linked to the test runs and highlight them in the report
* *Stretch goal*: CI/CD Observer
  * Flakiness doesn't always occur due to the test itself, but the environment it is run in. This would be super useful for k6-core!

# Other tools on the market

* **Normalization and reporting:** Orangebeard/Allure Report  
* **Test management:** Inflectra/TestBench/Xray