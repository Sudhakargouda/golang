package main

import "fmt"

func main() {
	fmt.Println("Pointer")

	// var ptr *int
	// fmt.Println("Value of pointer is ", ptr)

	myNumber := 23

	//her down i am referenceing the number of above number
	var ptr = &myNumber

	fmt.Println("Value of actual pointer is ", ptr)
	fmt.Println("Value of actual pointer is ", *ptr)

	*ptr = *ptr * 2
	fmt.Println("New value is: ", myNumber)
}
