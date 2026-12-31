
> If you're starting your network automation journey, visit my website for more practical articles, my LinkedIn posts and sample content from my book, Full Stack Network Automation. 
  <a href="https://shahzadqadir.com" target="_blank">
    <img src="https://img.shields.io/badge/🌐%20Website-shahzadqadir.com-lightgrey?style=for-the-badge"
         alt="Website">
  </a>


<hr>


# Go Programming Notes

```go

package main

import "fmt"

func main() {
    fmt.Println("Hello, World")
}
```

> 💡 ```gofmt file_name.go``` can be used to format a go file according to community standard.

> 💡 A Go program can be built using ```go build filename_name.go``` and then run like a normal executable file or you can also run it directly using ```go run filename.go```

> 💡 If not using custom package, then package name will be main.

#### Common Data Types

##### Numbers

* int
* uint (unsigned ints)
* float32
* float64
* complex64
* complex128
** complex numbers comprise 2 float point numbers hence there size is double the size of float type you need.

##### Boolean
* true / false

##### String
* interpreted strings
"this is an example of interpreted string"
* raw strings 

```go
`special characters like \n are printed as is not interpreted as new line`
```

##### Error
This is not a concrete type, it is an interface. Any type of error can be an implementation of Error type.

#### Variable Delcaration

There are different ways to declare a variable

```go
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
```

> Every variable delcared will have a default value, so we can declare a variable and use it without initializing it.

> numbers initialize to 0, boolean to false, string to empty string, and null capable types to null.

#### Constant Delcaration

Cosntants can be declared in following ways

```go
	const i = 42
	const i2 int = 43
```

> 💡 #### Go don't allow variables to be delcared and not used. Any unused LOCAL variables cause compile time error.

#### Grouping Variable/Constant Declaration

```go
	// Grouping multiple declarations
	var (
		hostname string
		ip_address string = "192.168.10.1"
	)
	const (
		dns_server = "4.4.4.4"
		location = "LDN"
	)
	hostname = "edgeldn01"
	fmt.Println("Hostname: " + hostname)
	fmt.Println("IP Address: " + ip_address)
	fmt.Println("DNS Server: " +  dns_server)
	fmt.Println("Location code: " + location)
```

#### Variable type conversions
There is implicit conversion even between different types of numbers. Conversion Syntax

```go
	// Variable type conversion
	l := 42	// declare i of type int
	var j uint8
	j = uint8(l)

	fmt.Println("Now j is: ", j)
```

#### Declaring Pointers in Go

Pointers can be declared in using redirection operator (*). Example declaration

```go
	value := 1024
	var pointer *int
	pointer = &value
```

In this example, we delcared a int pointer and then assigned it memory location of variable value. Pointer type must match the variable type which's location it is assigned.

To print value stored at memory location of pointer we can use redirection operator

```go
	fmt.Println("Vaule stored at memory location pointer is referring to:", *pointer)
```

## Collection Types in Go

#### Array
An array is a fixe sized, numbered sequence of same data types. You can have an array of ints, booleans, etc. Data types can be built-in or user defined.

Arrays don't have builtin methods, like to do get size of an array. We need to do len(array) there is nothing like array.size() 

##### Declaration Examples
```go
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
```
> unlike something languages arrays are copied by Value not reference

##### Array copy example

```go
	arr1 := [3]int{10, 11, 12}
	arr2 := arr1
	arr2[1] = 21

	fmt.Println("Array 1:", arr1)
	fmt.Println("Array 2:", arr2)
```
>> notice changing arr2 didn't change arr1 as it was not copied by reference.

#### Slice
A slice is like an array but single length.
Offical definition: A slice is a descriptor for a variable-length view over an underlying array.
Slices have update and delete methods that allow update of a slice.
> Slices are copied by reference, if you need to pass by value the use clone method on slice

##### Create a Slice

```go
	var numSlice = []int{}
	fmt.Println("Printing empty slice", numSlice)
	fmt.Println("Initial length", len((numSlice)))	// prints 0

	// Creating a slice with values
	var numSliceWithValues = []int{10,20,30}
	fmt.Println(numSliceWithValues)				// [10 20 30]
	fmt.Println(len(numSliceWithValues))	// 3
```

##### Adding to a slice

```go
	// Adding to an existing slice
	numSlice = append(numSlice, 40, 50, 60)	
	fmt.Println(numSlice)		// [40 50 60]
```

##### Removing from Slice

```go
	// Removing from slice, original slices never change a new slice is created
	// and values copied to it. It is same when extending a slice
	numSliceWithValues = slices.Delete(numSliceWithValues, 0, 1)
	fmt.Println(numSliceWithValues)		// should remove first element as last index is not included. output: [20 30]
```

> slices are not comparable so numSliceWithValues == numSlice is a compiler error

##### Copying Slices

> Slices are copied ny reference

```go
	var newSlice = numSlice

	fmt.Println("numSlice", numSlice)
	fmt.Println("NEW Slice", newSlice)

	// Changing one will change other
	newSlice[0] = 99
	fmt.Println("numSlice now", numSlice)
```

#### Map
Map are quite like Slices but indexed by key instead of a numerical index. A key can be any data type. 
- Maps are mutable - can add and remove key/value pairs from a map
- additions is like mapName[newKey] = newValue
- deletion is like delete(mapName[keyToDelete])
- When copying maps, they are copied by reference
- No matter what sequence elements of map were added they are stored randomly
- Equality operator don't work with Maps as they are mutable and passed by reference
- Maps do have a clone method to allow copy by value

##### Declaring a map

```go
	// Declare an empty map with string keys and numberic values
	var map1 = map [string]int{}
	fmt.Println(map1)

	// delcaring using short notation and also with some default values
	map2 := map [string]int{"age": 11}
	fmt.Println(map2)
```

##### Adding to a map

```go
	// Adding to a map
	map1["vulnerabilities"] = 10
	map2["age2"] = 13
	
	fmt.Println(map1)
	fmt.Println(map2)
```

##### Extracting a key/value from map

```go
	// If a key doesn't exist a map in Go will return 0 instead of error
	fmt.Println(map1["vulnerabilities"])	// output: 10
	fmt.Println((map1["ios"]))				// output: 0

	result, ok := map1["ios"]
	fmt.Print(result, ok)				// output: 0 false that is key was not found

	result, ok = map1["vulnerabilities"]
	fmt.Println(result, ok)				// output: 10 true
```

##### Deleting a key from map

```go
	// Deletion from map, NO Error/Exception in case it couldn't find the key.
	delete(map2, "age")
	fmt.Println(map2)
```

#### Struct
