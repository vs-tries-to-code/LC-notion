package main

import (
	"fmt"
	"net/http"
	"log"
	)

type Problem struct {
	Number int //type name after variable name!
	Title string
	Difficulty string
	URL string
	SubmissionId int
}

func printProblem(problems []Problem){
	for _, problem := range problems { 		//for i:=0; i<len(problems); i++ alternatively. Here _ can be replaced with i to access index. problem receives the element at each index
		fmt.Printf("Problem number : %d\n", problem.Number) //Println doesn't need format specifiers fmt.Println("Problem number", p.Number)
		fmt.Printf("Title : %s\n", problem.Title) //problem is a struct type, . can be used to access the element 
		fmt.Printf("Difficulty level : %s\n", problem.Difficulty)
		fmt.Printf("Problem url : %s\n", problem.URL)
		fmt.Printf("Submission Id : %d\n", problem.SubmissionId)
	}
}


func main(){
	problems := []Problem{{1, "two sum", "easy", "leetcode.com/two-sum", 21213232423},{2, "binary search", "easy", "leetcode.com/binary-search", 21213532423},{3, "merge k sorted", "hard", "leetcode.com/merge", 27713232423} }//specify struct type Problem 
	printProblem(problems)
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

	log.Fatal(http.ListenAndServe(":5000", nil)); // nil asks Go to use its default multiplexer
}