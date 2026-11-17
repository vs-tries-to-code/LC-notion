console.log("LeetCode Notion extension loaded!");

let lastProcessedSubmissionId = null;

//track changes to the span tag which contains 'accepted'
function checkSubmission() {

  const resultElement = document.querySelector(
      // exact tag and attribute as per inspection of code
        'span[data-e2e-locator="submission-result"]'
    );

    const result = resultElement?.textContent.trim();

    if (result !== "Accepted") {
      return;
    }

    // complete URL of the page
      const problemUrl = window.location.href;

      // pathname gives the path
      // split, similar to that in python, returns a list
      // filter removes empty strings, if any
      const pathParts = window.location.pathname.split("/").filter(Boolean);
      const problemSlug = pathParts[1];
      const submissionId = pathParts[3];

  if (submissionId === lastProcessedSubmissionId) {
    return;
      }

  // guard so that other components of path are not treated as submissionid
  if (!submissionId || !/^\d+$/.test(submissionId)) {
      return;
  }
  console.log("Accepted submission detected!");
  console.log("Problem URL:", problemUrl);
  console.log("Problem slug:", problemSlug);
  console.log("Submission id:", submissionId);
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
