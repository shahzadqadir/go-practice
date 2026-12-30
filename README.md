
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
#### Map
#### Struct
