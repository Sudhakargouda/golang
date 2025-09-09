package main

import "fmt"

// her we write as capital letter first see and it is treated as Public
// as in other languages we Public write and do.
const LoginToken string = "sffrffs" //public

func main() {
	var username string = "sudhakar"
	fmt.Println(username)
	fmt.Printf("Variable of type: %T \n", username)

	var isLoggedIn bool = false
	fmt.Println(isLoggedIn)
	fmt.Printf("Variable of type: %T \n", isLoggedIn)

	var smallVal uint8 = 252
	fmt.Println(smallVal)
	fmt.Printf("Variable of type: %T \n", smallVal)

	var smallFloat float64 = 256.3223222232232232
	fmt.Println(smallFloat)
	fmt.Printf("Variable of type: %T \n", smallFloat)

	//default values and some aliases
	var anotherVaraible int
	fmt.Println(anotherVaraible)
	fmt.Printf("Variable of type: %T \n", anotherVaraible)

	var anotherVar string
	fmt.Println(anotherVar)
	fmt.Printf("Variable of type: %T \n", anotherVar)

	var anotherV bool
	fmt.Println(anotherV)
	fmt.Printf("Variable of type: %T \n", anotherV)

	//implicit type variable declaration
	//her lexer defines it

	var website = "example.com"
	fmt.Println(website)

	//short hand variable decalartion
	//inside any method this shorthand is used. but outside the main it is not used
	numberofUser := 30000.0
	fmt.Println(numberofUser)

	fmt.Println(LoginToken)
	fmt.Printf("Variable of type: %T \n", LoginToken)

}
