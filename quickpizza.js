import { browser } from 'k6/browser'
import { Gauge } from 'k6/metrics';

const testSuiteName = new Gauge('testsuite_name_quickpizza');
const testName = new Gauge('testname_click_pizza_please');
const testType = new Gauge('testtype_frontend');
const startTime = new Gauge('start_time');
const endTime = new Gauge('end_time');
const pass = new Gauge('pass');
const fail = new Gauge('fail');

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
}

export function setup() {
  testSuiteName.add(true);
  testName.add(true);
  testType.add(true);
  startTime.add(Date.now());
}

export default async function () {
  console.log('chrome version:', browser.version());

  try {
    const page = await browser.newPage()

    await page.goto('https://quickpizza.grafana.com/')

    await page.locator('button[name="pizza-please"]').click();

    await page.waitForTimeout(2000);

    await page.close();

    pass.add(true);
  } catch (error) {
    fail.add(true);
  }
}

export function teardown() {
  endTime.add(Date.now());
}
