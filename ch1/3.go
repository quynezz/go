package main

import "fmt"

func main() {
	// some of Go's most common variable types:
	// int, bool, string, float64, and 'byte'
	var health int
	health = 100

	var isAwesome bool
	isAwesome = false

	var greeting string
	greeting = "hello"

	var pi float64
	pi = 3.14159

	var data byte
	data = 0xFF

	fmt.Println("health is", health)
	fmt.Println("is Awesome", isAwesome)
	fmt.Println("greetings: ", greeting)
	fmt.Println("pi:", pi)
	fmt.Println("data:", data)
}
