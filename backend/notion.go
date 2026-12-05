package main 

import(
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