document.addEventListener('DOMContentLoaded', function () {
  const form = document.getElementById('decodeForm');
  const output = document.getElementById('decodedArt');
  const statusMessage = document.getElementById('statusMessage');

  form.addEventListener('submit', async function (event) {
    event.preventDefault(); // Prevent default form submission

    const encodedText = document.getElementById('encodedText').value;
    statusMessage.textContent = 'Processing...';

    try {
      const response = await fetch('/decoder', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ encoded_text: encodedText }),
      });

      if (response.status === 202) {
        const data = await response.json();
        output.textContent = data.decoded_text;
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
});
