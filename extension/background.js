chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
  if (message.type == "SAVE_PROBLEM") {
    console.log("Received problem:", message.problem);
    sendToBackend(message.problem)
  }
})

async function sendToBackend(problem) {
  try {
    resp = await fetch("http://localhost:5000/problems", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },

      body: JSON.stringify(problem)
    });

    respBody = await resp.text();

    console.log("POST request response: ", respBody);
    
  } catch (error) {
    console.error("Error sending POST request:", error);
  }
}
