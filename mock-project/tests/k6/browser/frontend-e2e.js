// mock-project/tests/k6/browser/frontend-e2e.js
// k6 browser test for frontend webpage functionality
import { browser } from 'k6/browser';
import { expect } from 'https://jslib.k6.io/k6-testing/0.6.1/index.js';
import { Gauge } from 'k6/metrics';

// Custom metrics to track test suite name, test name, test type, start/end times, and pass/fail status
const testSuiteName = new Gauge('testsuite_name_frontend_e2e');
const testName = new Gauge('testname_frontend_e2e_test');
const testType = new Gauge('testtype_browser');
const startTime = new Gauge('start_time');
const endTime = new Gauge('end_time');
const pass = new Gauge('pass');
const fail = new Gauge('fail');

// Mock-project server URL - defaults to localhost:8082
// Note: This is the mock-project server, not the test management backend server
const BASE_URL = __ENV.BACKEND_URL || 'http://localhost:8082';

export const options = {
  scenarios: {
    ui: {
      executor: 'shared-iterations',
      options: {
        browser: {
          type: 'chromium',
        },
      },
    },
  },
};

export function setup() {
  // Record test suite name, test name, test type, and start time
  testSuiteName.add(true);
  testName.add(true);
  testType.add(true); // Metric name encodes test type: 'testtype_browser'
  startTime.add(Date.now());
}

export default async function () {
  // Log Chrome version for capture by test runner
  console.log('chrome version:', browser.version());

  try {
    const page = await browser.newPage();

    // Load page
    await page.goto(`${BASE_URL}/`);

    // Verify page loads successfully
    const heading = page.locator('h1#greeting');
    await expect(heading).toBeVisible();

    // Verify initial state using locators
    const textbox = page.locator('input#textbox');
    const submit = page.locator('button#submit');
    const greeting = page.locator('#greeting');

    // Verify initial greeting shows "Hello World"
    await expect(greeting).toHaveText('Hello World');

    // Verify submit button is disabled initially
    await expect(submit).toBeDisabled();

    // Enter text in textbox
    await textbox.fill('TestUser');
    
    // Verify submit button becomes enabled when text is entered
    await expect(submit).toBeEnabled();

    // Click submit button
    await submit.click();
    
    // Wait for async update (give time for fetch to complete)
    await page.waitForTimeout(1000);
    
    // Verify greeting updates to "Hello TestUser"
    await expect(greeting).toHaveText('Hello TestUser');

    await page.close();

    // Record pass status
    pass.add(true);
  } catch (error) {
    // Record fail status on error
    fail.add(true);
  }
}

export function teardown() {
  // Record end time
  endTime.add(Date.now());
}

