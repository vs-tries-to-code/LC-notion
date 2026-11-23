package main

import "fmt"

type Problem struct {
	Number int //type name after variable name!
	Title string
	Difficulty string
	URL string
	SubmissionId int
}

func printProblem(p Problem){
	fmt.Printf("Problem number : %d", p.Number) //Println doesn't need format specifiers fmt.Println("Problem number", p.Number)
	fmt.Printf("Title : %s", p.Title)
	fmt.Printf("Difficulty level : %s", p.Difficulty)
	fmt.Printf("Problem url : %s", p.URL)
	fmt.Printf("Submission Id : %d", p.SubmissionId)
}

func main(){
	p := Problem{1, "two sum", "easy", "leetcode.com/two-sum", 21213232423} //specify struct type Problem 
	printProblem(p)
}