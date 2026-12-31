package main

import "fmt"

func main() {
	// declare an array of integers, by default they will get all 0 assigned to each element
	var numbers [3]int
	fmt.Println(numbers)
	// aray of strings, default is empty string for each element
	var fruits [3]string
	fmt.Println(fruits)
	// access first element of array
	numbers[0] = 99
	fmt.Println(numbers[0])
	// Declare and initialize array
	var ages [3]int = {11, 13, 16}
	fmt.Println(ages)

	arr1 := [3]int{10, 11, 12}
	arr2 := arr1

	arr2[1] = 21

	fmt.Println("Array 1:", arr1)
	fmt.Println("Array 2:", arr2)

	
}