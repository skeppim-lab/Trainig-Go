package main

import "fmt"

func main() {
	var name string
	var year int
	fmt.Print("Enter your name: ")
	fmt.Scanln(&name)
	fmt.Print("Enter your birth year: ")
	fmt.Scanln(&year)
	fmt.Printf("Hello, %s! You are %d years old.\n", name, 2026-year)
	// notes: the paceholder %s is used for strings, and %d is used for integers.
	// The & operator is used to pass the address of the variable to fmt.Scanln,
	//  which allows it to modify the variable's value.
	// the , concatenates the string and the integer, and the \n adds a new line at the end of the output.
}
