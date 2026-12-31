package main

import "fmt"

func main() {
	// Declare an empty map with string keys and numberic values
	var map1 = map [string]int{}
	fmt.Println(map1)

	// delcaring using short notation and also with some default values
	map2 := map [string]int{"age": 11}
	fmt.Println(map2)

	// Adding to a map
	map1["vulnerabilities"] = 10
	map2["age2"] = 13
	
	fmt.Println(map1)
	fmt.Println(map2)

	// If a key doesn't exist a map in Go will return 0 instead of error
	fmt.Println(map1["vulnerabilities"])	// output: 10
	fmt.Println((map1["ios"]))				// output: 0

	result, ok := map1["ios"]
	fmt.Print(result, ok)				// output: 0 false that is key was not found

	result, ok = map1["vulnerabilities"]
	fmt.Println(result, ok)				// output: 10 true

	// Deletion from map, NO Error/Exception in case it couldn't find the key.
	delete(map2, "age")
	fmt.Println(map2)

}