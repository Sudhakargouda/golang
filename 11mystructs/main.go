package main

import "fmt"

func main() {
	//no inheritancce in golang: no super or parent
	fmt.Println("structs in golang")

	sudhakar := User{"Sudhakar", "sudhakar@go.dev", true, "20"}
	fmt.Println(sudhakar)
	//her %+v is given i will get key and value
	fmt.Printf("The details of sudhakar is: %+v\n", sudhakar)
	//if i want single elements means
	fmt.Printf("The Name is %v and Email is %v", sudhakar.Name, sudhakar.Email)
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    string
}
