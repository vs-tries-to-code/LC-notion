chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
  if (message.type == "SAVE_PROBLEM") {
    console.log("Received problem:", message.problem);
  }
})
