# LeetCode to Notion

A browser extension that automatically saves accepted LeetCode submissions to a Notion database.

The project uses a JavaScript browser extension to detect accepted submissions and a Go backend to communicate with the Notion API.

## Overview

Whenever a LeetCode submission is accepted, the extension:

1. Detects the accepted submission.
2. Retrieves the problem details from LeetCode.
3. Sends the problem information to a locally running Go backend.
4. The backend constructs a Notion page payload.
5. The backend sends a request to the Notion API to create an entry in the configured database.

This eliminates the need to manually record every solved problem.

## Architecture

```text
              LeetCode
                  |
                  v
             content.js
       Detects accepted submissions
       Retrieves problem details
                  |
                  v
          chrome.runtime.sendMessage
                  |
                  v
            background.js
        Receives problem information
                  |
                  v
          POST /problems
          localhost:5000
                  |
                  v
             Go Backend
                  |
          +-------+-------+
          |               |
          v               v
     createPayload()  Notion API client
          |               |
          +-------+-------+
                  |
                  v
             Notion API
                  |
                  v
           Notion Database
```

## Project Structure

```text
LC-notion/
│
├── extension/
│   ├── manifest.json
│   ├── content.js
│   └── background.js
│
├── backend/
│   ├── main.go
│   ├── notion.go
│   ├── go.mod
│   ├── go.sum
│   └── .env
│
├── .gitignore
└── README.md
```

*Note: Adjust the directory structure above if your local repository uses a different arrangement.*

## How It Works

### 1. Detecting accepted submissions — `content.js`

The content script runs on LeetCode problem pages.

It uses the following DOM selector to identify the submission result:

```javascript
document.querySelector(
    'span[data-e2e-locator="submission-result"]'
);
```

When the result is `Accepted`, the script:

- Extracts the problem slug from the page URL.
- Extracts the submission ID.
- Checks whether the submission has already been processed.
- Retrieves problem information using LeetCode's GraphQL interface.
- Constructs a problem object.

Example:

```javascript
const problem = {
    number: Number(problemDetails.questionFrontendId),
    title: problemDetails.title,
    difficulty: problemDetails.difficulty,
    url: problemUrl,
    submissionId: submissionId
};
```

The problem object is then sent to the background script:

```javascript
chrome.runtime.sendMessage({
    type: "SAVE_PROBLEM",
    problem: problem
});
```

A `MutationObserver` monitors changes to the page so that dynamically updated submission results can also be detected.

### 2. Communicating with the backend — `background.js`

The background script listens for messages from the content script.

When it receives a message with the type `SAVE_PROBLEM`, it extracts the problem object and sends it to the Go backend.

```javascript
chrome.runtime.onMessage.addListener((message) => {
    if (message.type === "SAVE_PROBLEM") {
        sendToBackend(message.problem);
    }
});
```

The `sendToBackend()` function makes an HTTP POST request:

```javascript
fetch("http://localhost:5000/problems", {
    method: "POST",
    headers: {
        "Content-Type": "application/json"
    },
    body: JSON.stringify(problem)
});
```

The request body contains the problem information in JSON format.

### 3. Processing requests — Go backend

The Go backend runs an HTTP server on port `5000`.

The `/problems` endpoint accepts POST requests from the browser extension.

When a request arrives:

1. The handler checks the HTTP method.
2. The JSON request body is decoded into a Go `Problem` struct.
3. The problem information is passed to `createPayload()`.
4. The resulting payload is passed to `sendProblem()`.

The backend uses a configured HTTP client to communicate with the Notion API.

### 4. Creating Notion entries

The `createPayload()` function converts the incoming problem information into the JSON structure expected by the Notion API.

The payload contains:

- Problem title
- LeetCode problem number
- Difficulty
- LeetCode link
- Last Solved date
- Status

New entries are assigned the default status `Need revision`.

The `sendProblem()` function sends the payload to:

```text
POST https://api.notion.com/v1/pages
```

The request includes the Notion integration token and the configured data source ID.

## Notion Database Properties

The extension currently populates the following properties:

| Property | Description |
|---|---|
| Problem | LeetCode problem title |
| LeetCode Problem Number | Problem's frontend ID |
| Difficulty | Easy, Medium, or Hard |
| LeetCode Link | Link to the problem |
| Last Solved | Date of the accepted submission |
| Status | Defaults to Need revision |

The following properties are intended for manual updates:

- Topics
- Approach / Key idea
- Mistakes / gotchas
- Time Complexity
- Space Complexity
- Specific Algorithm

## Prerequisites

- Brave or another Chromium-based browser.
- Go installed on your system.
- A Notion account.
- A Notion integration with access to the target database.
- A configured Notion data source.

## Setup

### 1. Clone the repository

```bash
git clone <repository-url>
cd LC-notion
```

### 2. Configure the backend

Navigate to the backend directory:

```bash
cd backend
```

Install the Go dependencies:

```bash
go mod download
```

Create a `.env` file:

```env
NOTION_API_KEY=your_notion_integration_token
NOTION_DATABASE_ID=your_database_id
NOTION_DATA_SOURCE_ID=your_data_source_id
```

Make sure the Notion integration has been granted access to the target database.

**Important:** Never commit your `.env` file or expose your Notion integration token publicly.

### 3. Start the backend

From the backend directory, run:

```bash
go run .
```

The server should now be listening on:

```text
http://localhost:5000
```

### 4. Load the browser extension

1. Open `brave://extensions` in Brave.
2. Enable Developer mode.
3. Select **Load unpacked**.
4. Choose the extension directory containing `manifest.json`.
5. Ensure the extension is enabled.

### 5. Test the extension

1. Keep the Go backend running.
2. Open a LeetCode problem.
3. Submit a solution.
4. Once the submission is accepted, the extension should detect it and send the problem information to the backend.
5. Check your Notion database for the newly created entry.

## Current Limitations and Future Improvements

- **Duplicate detection:** Prevent multiple database entries for the same LeetCode problem. If an entry already exists, update its Last Solved date instead of creating another page.
- **Error handling:** Improve communication of backend and Notion API errors to the extension.
- **Backend deployment:** Host the Go backend so that it can be accessed without running it locally.
- **Submission tracking:** Consider additional ways to track revisions and repeated attempts.

## Technologies Used

- JavaScript
- Chrome Extension APIs (Manifest V3)
- Go
- Go `net/http`
- Notion API
- Notion database

## Motivation

This project was built to automate the process of maintaining a record of solved LeetCode problems while learning browser extension development, HTTP communication, Go backend development, and API integration.
