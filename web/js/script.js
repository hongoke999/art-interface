document.addEventListener('DOMContentLoaded', function () {
  const form = document.getElementById('decodeForm');
  const clearButton = document.getElementById('clearButton');
  const outputDiv = document.getElementById('output');
  const output = document.getElementById('decodedArt');
  const statusMessage = document.getElementById('statusMessage');
  const outputHeader = document.getElementById('output-header');
  const submitButton = form.querySelector('button[type="submit"]');

  form.addEventListener('submit', async function (event) {
    event.preventDefault(); // Prevent default form submission

    const encodedText = document.getElementById('encodedText').value;
    const operation = document.querySelector(
      'input[name="operation"]:checked'
    ).value;
    const endpoint = operation === 'encode' ? '/encoder' : '/decoder';

    // Clear previous messages
    statusMessage.textContent = '';
    output.textContent = '';
    outputDiv.classList.add('hidden'); // Hide output initially

    if (!encodedText) {
      statusMessage.textContent = 'Error: Input cannot be empty!';
      statusMessage.className = 'error';
      return;
    }

    // Show loading state
    submitButton.innerHTML = '<span class="spinner"></span> Processing...';
    submitButton.disabled = true;
    statusMessage.textContent = 'Processing...';
    statusMessage.className = 'loading';

    const Body = JSON.stringify(
      operation === 'decode'
        ? { encoded_text: encodedText }
        : { input: encodedText }
    );

    const startTime = Date.now(); // Capture request start time

    try {
      const response = await fetch(endpoint, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: Body,
      });

      const endTime = Date.now(); // Capture response time
      const elapsedTime = endTime - startTime;
      const minDelay = 500; // Set minimum delay for spinner visibility

      setTimeout(async () => {
        if (response.ok) {
          const data = await response.json();
          outputHeader.textContent =
            operation === 'decode' ? 'Decoded Art:' : 'Encoded Art:';
          output.textContent =
            operation === 'decode' ? data.decoded_text : data.result;

          // Show and animate the output smoothly
          outputDiv.classList.remove('hidden');
          outputDiv.classList.add('fade-in');

          statusMessage.textContent = 'Success!';
          statusMessage.className = 'success';
        } else {
          statusMessage.textContent = 'Error: Invalid input!';
          statusMessage.className = 'error';
        }

        // Reset button state
        submitButton.innerHTML = 'Generate';
        submitButton.disabled = false;
      }, Math.max(0, minDelay - elapsedTime)); // Ensure at least 500ms delay
    } catch (error) {
      statusMessage.textContent = 'Error: Could not connect to server.';
      statusMessage.className = 'error';

      // Reset button state
      submitButton.innerHTML = 'Generate';
      submitButton.disabled = false;
    }
  });

  clearButton.addEventListener('click', function () {
    document.getElementById('encodedText').value = '';
    document.getElementById('decodedArt').textContent = '';
    document.getElementById('output').classList.add('hidden');
    document.getElementById('statusMessage').textContent = '';
  });
});
