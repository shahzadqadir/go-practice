package main

import "fmt"

func main() {
	tasks := [3]string {
		"write outline",
		"review code",
		"publish course",
	}
	fmt.Println("All tasks:", tasks)
	fmt.Println("Task 1:", tasks[0])
	fmt.Println("Total number of tasks:", len(tasks))
}