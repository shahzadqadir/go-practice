package main

import (
	"fmt"
	"slices"
)

func main() {
	// Declare an empty slice
	var numSlice = []int{}
	fmt.Println("Printing empty slice", numSlice)
	fmt.Println("Initial length", len((numSlice)))	// prints 0

	// Creating a slice with values
	var numSliceWithValues = []int{10,20,30}
	fmt.Println("Print numSliceWithValues", numSliceWithValues)				// [10 20 30]
	fmt.Println("Length of numSliceWithValues", len(numSliceWithValues))	// 3

	// Adding to an existing slice
	numSlice = append(numSlice, 40, 50, 60)	
	fmt.Println(numSlice)		// [40 50 60]

	// Removing from slice, original slices never change a new slice is created
	// and values copied to it. It is same when extending a slice
	numSliceWithValues = slices.Delete(numSliceWithValues, 0, 1)
	fmt.Println(numSliceWithValues)		// should remove first element as last index is not included. output: [20 30]

	// slices are not comparable so numSliceWithValues == numSlice is a compiler error

	var newSlice = numSlice

	fmt.Println("numSlice", numSlice)
	fmt.Println("NEW Slice", newSlice)

	// Changing one will change other
	newSlice[0] = 99
	fmt.Println("numSlice now", numSlice)
}