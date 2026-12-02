package main;

import (
	"encoding/json"
	"fmt"
)

type Problem struct{
	Number int `json:"number"` 
	Title string `json:"title"`
	Difficulty string `json:"difficulty"`
	URL string `json:"url"`
	SubmissionID int64 `json:"submissionid"`
}

func main(){
	p := Problem{
		Number : 1, Title : "Two sum", Difficulty: "Easy", URL: "leetcode.com/two-sum", SubmissionID: 2923241231,
		
	}

	data, err := json.Marshal(p) //returns json data as byte slice []byte 

	if(err != nil){
		fmt.Println("Error")
		return
	}

	fmt.Println(string(data))

	jsonstring := `{"number":2,"title":"Three sum","difficulty":"Medium","url":"leetcode.com/three-sum","submissionid":2923241231}`

	err = json.Unmarshal([]byte(jsonstring), &p);
	if (err != nil){
		fmt.Println("malformed json error");
	}

	fmt.Println(p.Number, p.Difficulty, p.SubmissionID, p.Title)
}