// JavaScript functionality extracted from HTML page for testing
// This mirrors the inline script in the Go server's HTML page

function initializePage() {
  const textbox = document.getElementById('textbox');
  const submit = document.getElementById('submit');
  const greeting = document.getElementById('greeting');

  if (!textbox || !submit || !greeting) {
    throw new Error('Required DOM elements not found');
  }

  // Enable/disable submit button based on textbox value
  textbox.addEventListener('input', function() {
    submit.disabled = textbox.value.trim() === '';
  });

  // Handle submit button click
  submit.addEventListener('click', async function() {
    const value = textbox.value.trim();
    if (!value) return;

    try {
      const response = await fetch('/api/hello', {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({value: value})
      });

      if (!response.ok) {
        throw new Error('Request failed');
      }

      const data = await response.json();
      greeting.textContent = 'Hello ' + data.value;
    } catch (error) {
      greeting.textContent = 'Error: ' + error.message;
    }
  });
}

// Export for testing
if (typeof module !== 'undefined' && module.exports) {
  module.exports = { initializePage };
}

