import "dotenv/config"

const TOKEN = process.env.NOTION_API_KEY;
const DATABASE_ID = process.env.NOTION_DATABASE_ID;
const VERSION = "2026-03-11";

if (!TOKEN || !DATABASE_ID) {
  throw new Error("Missing NOTION_API_KEY or NOTION_DATABASE_ID in .env")
}

async function notionRequest(endpoint, options = {}) {
  const response = await fetch(`https://api.notion.com/v1/${endpoint}`,
    {
    method: options.method ?? "GET",
    headers: {  
      Authorization: `Bearer ${TOKEN}`,
      "Notion-version": VERSION,
      "Content-Type": "application/json"
      },
    body: options.body  
  });

  const data = await response.json();
  
  if (!response.ok) {
    throw new Error(
      `Notion API error (${response.status}): ${data.message}`
    );
  }

  return data;
}

async function main() {
  console.log("Connecting to notion");
  const db = await notionRequest(`databases/${DATABASE_ID}`);

  // Extract the data source
  const dataSourceId = db.data_sources[0].id;

  const pageData = {
    parent: {
      data_source_id: dataSourceId
    },

    properties: {
      "Problem": {
        title: [
          {
            text: {
              content: "Two Sum"
            }
          }
        ]
      }
    }
  };

  console.log(JSON.stringify(pageData, null, 2));
  
  // Retrieve the data source and its properties
  const schema = await notionRequest(`data_sources/${dataSourceId}`);

  console.log("\nDatabase properties:\n");
  
      for (const [name, property] of Object.entries(schema.properties)) {
          console.log(`${name}: ${property.type}`);
  
          if (property.type === "select" || property.type === "status") {
              console.log(
                  "  Options:",
                  property[property.type].options?.map(o => o.name).join(", ")
              );
          }
  
          if (property.type === "multi_select") {
              console.log(
                  "  Options:",
                  property.multi_select.options?.map(o => o.name).join(", ")
              );
          }
      }
  
      console.log("\nNotion connection test passed!");

  const createdPage = await notionRequest("pages",
    {
      method: "POST",
      body: JSON.stringify(pageData)
    });

  console.log("Notion page URL:", createdPage.url);

}
  
  main().catch(error => {
      console.error("\nTest failed:", error.message);
      process.exit(1);
  });
