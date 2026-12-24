package main

import "fmt"

func main() {
	// Declare without initialization using variable type
	var name string
	// name = "Shahzad"
	fmt.Println(name)

	// Declare and initialize using explicit variable type
	var name2 string = "Hamza"
	fmt.Println(name2)

	// Declare and initialize with implicit variable type
	var name3 = "Bilal"
	fmt.Println(name3)

	// shorthand variable declaration and initialization
	name4 := "Hamayal"
	fmt.Println(name4)

	// Declaring constants
	const i = 42
	const i2 int = 43

	fmt.Println(i)
	fmt.Println(i2)
}