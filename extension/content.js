console.log("Content script initialised\n");

let lastProcessedSubmissionId = null;

//querying according to graphQL schema provided by LeetCode
async function getProblemDetails(problemSlug) {

    const response = await fetch("https://leetcode.com/graphql", {
        method: "POST",
        headers: {
            "Content-Type": "application/json"
        },
        body: JSON.stringify({
            query: `
                query questionData($titleSlug: String!) {
                    question(titleSlug: $titleSlug) {
                        questionFrontendId
                        title
                        titleSlug
                        difficulty
                    }
                }
            `, //graphQL query. $titleSlug is a variable, the properties are as per the schema
            variables: {
                titleSlug: problemSlug
            }
        })
    });

    const data = await response.json();

    if (!data.data?.question) {
        throw new Error("Could not retrieve problem details");
    }

    return data.data.question;
}
//track changes to the span tag which contains 'accepted'
async function checkSubmission() {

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

      // guard so that other components of path are not treated as submissionid
      if (!submissionId || !/^\d+$/.test(submissionId)) {
          return;
      }
      if (submissionId === lastProcessedSubmissionId) {
        return;
      }

      // preventing duplicate callbacks
      lastProcessedSubmissionId = submissionId;

  console.log("Accepted submission detected!");
  try {

    const problemDetails = await getProblemDetails(problemSlug);
    const problem = {
      number: Number(problemDetails.questionFrontendId),
      title: problemDetails.title,
      difficulty: problemDetails.difficulty,
      url: problemUrl,
      submissionId: submissionId
    };

    console.log("Problem object : ", problem);

    chrome.runtime.sendMessage({
      type: "SAVE_PROBLEM",
      problem: problem
    });

  }

  catch (error) {
    console.error("Failed to retrieve problem details:", error);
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
