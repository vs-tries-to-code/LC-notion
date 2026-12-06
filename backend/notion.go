package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func createClient() *http.Client{
	client := &http.Client{
		Timeout: 15 * time.Second,
	}
	return client
}

func sendProblem(client *http.Client, p Problem, APIkey string) {
	data, err := json.Marshal(p)
	if(err != nil){
		fmt.Println("Error converting to json")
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
		fmt.Println("Error sending request")
		return
	}

	defer resp.Body.Close()
	
	fmt.Println("Response status : ", resp.Status)
	fmt.Println("Response code : ", resp.StatusCode)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
    fmt.Println("Notion API returned an error:", resp.Status)
    return
	}
}
