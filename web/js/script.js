document.addEventListener('DOMContentLoaded', function () {
  const form = document.getElementById('decodeForm');
  const clearButton = document.getElementById('clearButton');
  const outputDiv = document.getElementById('output');
  const output = document.getElementById('decodedArt');
  const statusMessage = document.getElementById('statusMessage');

  form.addEventListener('submit', async function (event) {
    event.preventDefault(); // Prevent default form submission

    const encodedText = document.getElementById('encodedText').value;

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

    try {
      const response = await fetch('/decoder', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ encoded_text: encodedText }),
      });

      if (response.status === 202) {
        const data = await response.json();
        console.log(response);
        output.textContent = data.decoded_text;
        outputDiv.classList.remove('hidden'); // Show output
        statusMessage.textContent = 'Success!';
        statusMessage.style.color = 'green';
        // if (
        //   output.textContent.includes('error:') ||
        //   output.textContent.includes('invalid format: []')
        // ) {
        //   statusMessage.textContent = 'Malformed input!';
        //   statusMessage.style.color = 'red';
        // }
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
