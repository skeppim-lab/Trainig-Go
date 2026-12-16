package main

import "fmt"

func main() {
	print("Enter your age: ")
	var age int
	fmt.Scanln(&age)
	if age < 18 {
		fmt.Println("You are a minor.")
	} else if age >= 18 && age < 65 {
		fmt.Println("You are an adult.")
	} else {
		fmt.Println("You are a senior citizen.")
	}
}
