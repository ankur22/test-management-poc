/**
 * JavaScript Unit Tests for HTML Page Functionality
 * Tests the JavaScript behavior in the HTML page served by the Go server
 */

// Import the page initialization function
const { initializePage } = require('./html-page');

describe('HTML Page JavaScript', () => {
  let container;
  let textbox;
  let submit;
  let greeting;

  beforeEach(() => {
    // Set up DOM elements before each test
    container = document.createElement('div');
    container.innerHTML = `
      <h1 id="greeting">Hello World</h1>
      <input type="text" id="textbox" placeholder="Enter a value">
      <button id="submit" disabled>Submit</button>
    `;
    document.body.appendChild(container);

    // Get references to DOM elements
    textbox = document.getElementById('textbox');
    submit = document.getElementById('submit');
    greeting = document.getElementById('greeting');

    // Initialize page functionality
    initializePage();
  });

  afterEach(() => {
    // Clean up DOM after each test
    document.body.removeChild(container);
    container = null;
    textbox = null;
    submit = null;
    greeting = null;
  });

  describe('Submit button enable/disable logic', () => {
    test('submit button is disabled when textbox is empty', () => {
      // Initial state - textbox is empty
      expect(submit.disabled).toBe(true);

      // Clear textbox (if somehow it has value)
      textbox.value = '';
      textbox.dispatchEvent(new Event('input'));
      expect(submit.disabled).toBe(true);
    });

    test('submit button is disabled when textbox contains only whitespace', () => {
      textbox.value = '   ';
      textbox.dispatchEvent(new Event('input'));
      expect(submit.disabled).toBe(true);

      textbox.value = '\t\n';
      textbox.dispatchEvent(new Event('input'));
      expect(submit.disabled).toBe(true);
    });

    test('submit button is enabled when textbox has value', () => {
      textbox.value = 'TestUser';
      textbox.dispatchEvent(new Event('input'));
      expect(submit.disabled).toBe(false);
    });

    test('submit button becomes disabled when textbox value is cleared', () => {
      // Enable button
      textbox.value = 'TestUser';
      textbox.dispatchEvent(new Event('input'));
      expect(submit.disabled).toBe(false);

      // Clear and disable
      textbox.value = '';
      textbox.dispatchEvent(new Event('input'));
      expect(submit.disabled).toBe(true);
    });
  });

  describe('Async POST request to /api/hello', () => {
    let originalFetch;

    beforeEach(() => {
      // Mock fetch globally
      originalFetch = global.fetch;
    });

    afterEach(() => {
      // Restore original fetch
      global.fetch = originalFetch;
    });

    test('async POST request updates greeting on success', async () => {
      // Mock successful fetch response
      global.fetch = jest.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ value: 'TestUser' })
      });

      // Set textbox value and enable button
      textbox.value = 'TestUser';
      textbox.dispatchEvent(new Event('input'));

      // Click submit button
      submit.click();

      // Wait for async operation
      await new Promise(resolve => setTimeout(resolve, 10));

      // Verify fetch was called correctly
      expect(global.fetch).toHaveBeenCalledWith('/api/hello', {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({value: 'TestUser'})
      });

      // Verify greeting was updated
      expect(greeting.textContent).toBe('Hello TestUser');
    });

    test('greeting does not update if textbox is empty when submit is clicked', async () => {
      global.fetch = jest.fn();

      // Ensure textbox is empty and button is disabled
      textbox.value = '';
      textbox.dispatchEvent(new Event('input'));
      expect(submit.disabled).toBe(true);

      // Try to click (should not trigger fetch)
      submit.click();
      await new Promise(resolve => setTimeout(resolve, 10));

      // Fetch should not have been called
      expect(global.fetch).not.toHaveBeenCalled();
      expect(greeting.textContent).toBe('Hello World');
    });

    test('error handling works correctly on network error', async () => {
      // Mock fetch to throw network error
      global.fetch = jest.fn().mockRejectedValue(new Error('Network error'));

      textbox.value = 'TestUser';
      textbox.dispatchEvent(new Event('input'));
      submit.click();

      // Wait for async operation
      await new Promise(resolve => setTimeout(resolve, 10));

      // Verify error message is displayed
      expect(greeting.textContent).toBe('Error: Network error');
    });

    test('error handling works correctly on HTTP error response', async () => {
      // Mock fetch to return non-ok response
      global.fetch = jest.fn().mockResolvedValue({
        ok: false,
        status: 500
      });

      textbox.value = 'TestUser';
      textbox.dispatchEvent(new Event('input'));
      submit.click();

      // Wait for async operation
      await new Promise(resolve => setTimeout(resolve, 10));

      // Verify error message is displayed
      expect(greeting.textContent).toBe('Error: Request failed');
    });

    test('greeting updates correctly with different values', async () => {
      global.fetch = jest.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ value: 'Alice' })
      });

      textbox.value = 'Alice';
      textbox.dispatchEvent(new Event('input'));
      submit.click();
      await new Promise(resolve => setTimeout(resolve, 10));

      expect(greeting.textContent).toBe('Hello Alice');

      // Test with another value
      global.fetch.mockResolvedValue({
        ok: true,
        json: async () => ({ value: 'Bob' })
      });

      textbox.value = 'Bob';
      textbox.dispatchEvent(new Event('input'));
      submit.click();
      await new Promise(resolve => setTimeout(resolve, 10));

      expect(greeting.textContent).toBe('Hello Bob');
    });
  });

  describe('Initial state', () => {
    test('greeting shows Hello World initially', () => {
      expect(greeting.textContent).toBe('Hello World');
    });

    test('submit button is disabled initially', () => {
      expect(submit.disabled).toBe(true);
    });

    test('textbox is empty initially', () => {
      expect(textbox.value).toBe('');
    });
  });
});

