console.log("LeetCode Notion extension loaded!");

//track changes to the span tag which contains 'accepted'
function checkSubmission() {

  const resultElement = document.querySelector(
      // exact tag and attribute as per inspection of code 
        'span[data-e2e-locator="submission-result"]'
    );

    const result = resultElement?.textContent.trim();

    if (result === "Accepted") {
        console.log("Accepted submission detected!");
    }

}

// check the page immediately when the script starts.
checkSubmission();

// look out for future changes
const observer = new MutationObserver(() => {
    checkSubmission();
});

observer.observe(document.body, {
    childList: true,
    subtree: true,
    characterData: true
});
