package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"github.com/joho/godotenv"
)

type Problem struct {
	Number int //type name after variable name!
	Title string
	Difficulty string
	URL string
	SubmissionId string
}

func problemsHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprintln(w, "only POST requests allowed")
		return
	}

	var p Problem

	err := json.NewDecoder(r.Body).Decode(&p) //r.Body is a stream from which the decoder reads the json data 

	if (err != nil){
		http.Error(w, "invalid json", http.StatusBadRequest)
		return 
	}

	fmt.Println("Received problem:", p.Title)
	
    fmt.Fprintln(w, "Problem received:", p.Title)
}

func handlerConstructor(APIkey string, dataSourceID string, client *http.Client) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request){
		if r.Method != http.MethodPost{
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprintln(w, "only POST requests allowed")
		return
	}

	var p Problem

	err := json.NewDecoder(r.Body).Decode(&p) //r.Body is a stream from which the decoder reads the json data 

	if (err != nil){
		http.Error(w, "invalid json", http.StatusBadRequest)
		return 
	}

	fmt.Println("Received problem:", p.Title)
	
    fmt.Fprintln(w, "Problem received:", p.Title)

    payload := createPayload(p, dataSourceID)

    sendProblem(client, payload, APIkey)
    
	}
	
}
func main(){
	err := godotenv.Load()
	if (err != nil){
		log.Fatal("Failed to load .env")
	}

	APIkey := os.Getenv("NOTION_API_KEY")
	dbID := os.Getenv("NOTION_DATABASE_ID")
	dataSourceID := os.Getenv("NOTION_DATA_SOURCE_ID")

	fmt.Println("api key loaded: ", APIkey != "")
	fmt.Println("db id loaded: ", dbID != "")
	fmt.Println("data source id loaded:", dataSourceID  != "")
	
	http.HandleFunc("/", func( w http.ResponseWriter, r *http.Request){
		switch r.Method {
			case "GET":
				fmt.Fprint(w, "Backend running")
			case "POST":
				fmt.Fprint(w, "post request received")
			default:
				w.WriteHeader(http.StatusMethodNotAllowed)
				fmt.Fprint(w, "method not allowed")
		}
	})
	
    client := createClient()

    handler := handlerConstructor(APIkey, dataSourceID, client)

    http.HandleFunc("/problems", handler)
     
	log.Fatal(http.ListenAndServe(":5000", nil)); // nil asks Go to use its default multiplexer
}