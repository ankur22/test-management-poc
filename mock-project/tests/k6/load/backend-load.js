// mock-project/tests/k6/load/backend-load.js
// k6 load test for backend server endpoints
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Gauge } from 'k6/metrics';

// Custom metrics to track test suite name, test name, test type, start/end times, and pass/fail status
const testSuiteName = new Gauge('testsuite_name_backend_load');
const testName = new Gauge('testname_backend_load_test');
const testType = new Gauge('testtype_load');
const startTime = new Gauge('start_time');
const endTime = new Gauge('end_time');
const pass = new Gauge('pass');
const fail = new Gauge('fail');

// Mock-project server URL - defaults to localhost:8082
// Note: This is the mock-project server, not the test management backend server
const BASE_URL = __ENV.BACKEND_URL || 'http://localhost:8082';

export const options = {
  // discardResponseBodies: true,
  scenarios: {
    contacts: {
      executor: 'constant-vus',
      vus: 5, // 5 virtual users (POC level - minimal load)
      duration: '10s', // 10 seconds (POC level - minimal load)
    },
  },
};

export function setup() {
  // Record test suite name, test name, test type, and start time
  testSuiteName.add(true);
  testName.add(true);
  testType.add(true); // Metric name encodes test type: 'testtype_load'
  startTime.add(Date.now());
}

export default function () {
  try {
    // Test GET / (HTML page)
    const homeRes = http.get(`${BASE_URL}/`);
    const homeChecks = check(homeRes, {
      'homepage status is 200': (r) => r.status === 200,
      'homepage response time < 500ms': (r) => r.timings.duration < 500,
      'homepage contains Hello World': (r) => r.body.includes('Hello World'),
    });

    // Test POST /api/hello
    const apiRes = http.post(
      `${BASE_URL}/api/hello`,
      JSON.stringify({ value: 'k6-test' }),
      { headers: { 'Content-Type': 'application/json' } }
    );
    const apiChecks = check(apiRes, {
      'api status is 200': (r) => r.status === 200,
      'api response time < 500ms': (r) => r.timings.duration < 500,
      'api returns correct value': (r) => {
        try {
          const body = JSON.parse(r.body);
          return body.value === 'k6-test';
        } catch (e) {
          return false;
        }
      },
    });

    // Record pass status if all checks passed
    if (homeChecks && apiChecks) {
      pass.add(true);
    } else {
      fail.add(true);
    }

    sleep(0.5);
  } catch (error) {
    // Record fail status on error
    fail.add(true);
  }
}

export function teardown() {
  // Record end time
  endTime.add(Date.now());
}

