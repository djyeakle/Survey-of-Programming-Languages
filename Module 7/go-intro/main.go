package main

import "fmt"

func double(n int) int {
	return n * 2
}

func main() {
	var number int
	fmt.Print("Enter an integer: ")
	_, err := fmt.Scan(&number)
	if err != nil {
		fmt.Println("Invalid input")
		return
	}
	fmt.Println("Result:", double(number))
}
