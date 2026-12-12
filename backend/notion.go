package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"io"
)

type NotionParent struct{
	Type string `json:"type"`
	DataSourceID string `json:"data_source_id"`
}

type NotionPagePayload struct{
	Parent NotionParent `json:"parent"`
	Properties map[string]any `json:"properties"`
}


func createPayload(p Problem, dataSourceID string) NotionPagePayload {
    payload := NotionPagePayload{
        Parent: NotionParent{
            Type:         "data_source_id",
            DataSourceID: dataSourceID,
        },

        Properties: map[string]any{
            "Problem": map[string]any{
                "title": []any{
                    map[string]any{
                        "text": map[string]any{
                            "content": p.Title,
                        },
                    },
                },
            },

            "Status": map[string]any{
                "status": map[string]any{
                    "name": "Need revision",
                },
            },

            "Difficulty": map[string]any{
                "select": map[string]any{
                    "name": p.Difficulty,
                },
            },

            "LeetCode Link": map[string]any{
                "url": p.URL,
            },

            "Last Solved": map[string]any{
                "date": map[string]any{
                    "start": time.Now().Format("2006-01-02"),
                },
            },

            "LeetCode Problem Number": map[string]any{
                "number": p.Number,
            },
        },
    }

    return payload
}

func createClient() *http.Client{
	client := &http.Client{
		Timeout: 15 * time.Second,
	}
	return client
}

func sendProblem(client *http.Client, p NotionPagePayload, APIkey string) {
	data, err := json.Marshal(p)
	if(err != nil){
		fmt.Println("Error converting to json", err)
		return
	
	}
	
	req, err := http.NewRequest(
		http.MethodPost,
		"https://api.notion.com/v1/pages",
		bytes.NewReader(data),
	)
	
	if(err != nil){
		fmt.Println("Error creating post request")
		return
	}

	req.Header.Set("Authorization", "Bearer "+APIkey) // expected Bearer <APIkey>
	req.Header.Set("Notion-version", "2026-03-11")
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if(err != nil){
		fmt.Println("Error sending request", err)
		return
	}

	defer resp.Body.Close()
	
	fmt.Println("Response status : ", resp.Status)
	fmt.Println("Response code : ", resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if(err != nil){
		fmt.Println("Error reading response", err)
		return
	}
	
	fmt.Println("Response body: ", string(body))
	
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
    fmt.Println("Notion API returned an error:", resp.Status)
    return
	}
}
