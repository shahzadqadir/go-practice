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

	// Variable type conversion
	l := 42	// declare i of type int
	var j uint8
	j = uint8(l)

	fmt.Println("Now j is: ", j)

	// Pointers in Go
	// declared using *pointer_name. the pointer type must match the type of variable it is pointing to.

	value := 1024
	var pointer *int
	pointer = &value

	fmt.Println("Value is:", value)
	fmt.Println("Memory location is:", pointer)
	// If I want to print value stored at memory location I can use re-direction operator
	fmt.Println("Vaule stored at pointer location is:", *pointer)

	// I can use same direct allocation too
	value2 := 2048
	pointer2 := &value2

	fmt.Println("Pointer 2 memory location:", pointer2)
	fmt.Println("Value Pointer 2 is pointing to: ", *pointer2)
}