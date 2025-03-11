document.addEventListener('DOMContentLoaded', function () {
  const form = document.getElementById('decodeForm');
  const radioButtons = document.querySelectorAll('input[name="operation"]');
  const outputDiv = document.getElementById('output');
  const clearButton = document.getElementById('clearButton');
  const encodedTextArea = document.getElementById('encodedText');
  const statusMessage = document.getElementById('statusMessage');

  // Change form action based on selected radio button
  function updateFormAction() {
    const selectedOperation = document.querySelector(
      'input[name="operation"]:checked'
    ).value;
    form.action = selectedOperation === 'decode' ? '/decoder' : '/encoder';
  }

  // Hide output when changing operation
  radioButtons.forEach((button) => {
    button.addEventListener('change', function () {
      updateFormAction();
      outputDiv.classList.add('hidden');
      statusMessage.textContent = '';
    });
  });

  // Clear button functionality to reset everything
  clearButton.addEventListener('click', function () {
    // Clear the input field
    encodedTextArea.value = '';

    // Hide the output section
    outputDiv.classList.add('hidden');

    // Reset the radio buttons to the default value (Decode)
    document.querySelector(
      'input[name="operation"][value="decode"]'
    ).checked = true;

    // Reset the form action
    updateFormAction();

    // Clear the status message
    statusMessage.textContent = '';

    // Change URL to homepage
    window.location.href = '/'; // Redirect to the homepage
  });

  updateFormAction(); // Set initial action
});
