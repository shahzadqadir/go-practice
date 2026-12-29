package main

import "fmt"

func main() {
	number := 42
	var numPointer *int = &number
	fmt.Println("Memory address for number is:",*numPointer)
}
