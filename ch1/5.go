package main

import "fmt"

func main() {
	numberMessageFromDoris := 72
	costPerMessage := .02

	totalCost := costPerMessage * float64(numberMessageFromDoris)

	fmt.Printf("Doris spent %.2f on text messages today \n", totalCost)
}
