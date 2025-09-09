package main

import "fmt"

func main() {
	fmt.Println("if else in golang")

	loginCount := 25

	var result string

	if loginCount < 10 {
		result = "Regular user"
	} else if loginCount > 10 {
		result = "Not a  regular user"
	} else {
		result = "login count is exactly 10"
	}

	fmt.Println(result)

	if 10%2 == 0 {
		fmt.Println("Number is even")
	} else {
		fmt.Println("Number is not even")
	}

	if num := 3; num < 10 {
		fmt.Println("number is less then 10")
	} else {
		fmt.Println("number is not less than 10")
	}

}
