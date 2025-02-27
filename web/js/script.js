document.addEventListener('DOMContentLoaded', function () {
  const form = document.getElementById('decodeForm');
  const clearButton = document.getElementById('clearButton');
  const outputDiv = document.getElementById('output');
  const output = document.getElementById('decodedArt');
  const statusMessage = document.getElementById('statusMessage');
  const outputHeader = document.getElementById('output-header');
  const formLabel = document.querySelector('#decodeForm > label');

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
      statusMessage.style.color = 'red';
      return;
    }

    statusMessage.textContent = 'Processing...';
    statusMessage.style.color = 'blue';

    const Body =
      endpoint === '/decoder'
        ? JSON.stringify({ encoded_text: encodedText })
        : JSON.stringify({ input: encodedText });

    try {
      const response = await fetch(endpoint, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: Body,
      });

      if (response.ok) {
        const data = await response.json();
        console.log(response);
        formLabel.textContent =
          operation === 'decode' ? 'Enter Encoded Text' : 'Enter Decoded Text:';
        outputHeader.textContent =
          operation === 'decode' ? 'Decoded Art:' : 'Encoded Art:';
        output.textContent =
          operation === 'decode' ? data.decoded_text : data.result;
        outputDiv.classList.remove('hidden'); // Show output
        statusMessage.textContent = 'Success!';
        statusMessage.style.color = 'green';
      } else {
        statusMessage.textContent = 'Error: Invalid input!';
        statusMessage.style.color = 'red';
      }
    } catch (error) {
      statusMessage.textContent = 'Error: Could not connect to server.';
      statusMessage.style.color = 'red';
    }
  });

  clearButton.addEventListener('click', function () {
    document.getElementById('encodedText').value = '';
    document.getElementById('decodedArt').textContent = '';
    document.getElementById('output').classList.add('hidden');
    document.getElementById('statusMessage').textContent = '';
  });
});
