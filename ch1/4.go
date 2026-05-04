package main

import "fmt"

func main() {
	// short variable declaration (one-liner)

	// instead of
	// var mySkillIssues int
	// mySkillIssues = 16

	// Go can infer variable 'mySkillIssues' as an integer
	mySkillIssues := 16

	/// SUBMISSION
	messageStart := "Happy birthday! You are now"
	age := 21
	messageEnd := "years old!"
	fmt.Println(messageStart, age, messageEnd)
}
