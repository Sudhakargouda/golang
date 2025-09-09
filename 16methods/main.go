package main

import "fmt"

func main() {
	//no inheritancce in golang: no super or parent
	fmt.Println("structs in golang")

	sudhakar := User{"Sudhakar", "sudhakar@go.dev", true, "20"}
	fmt.Println(sudhakar)
	//%+v is given i will get key and value
	fmt.Printf("The details of sudhakar is: %+v\n", sudhakar)
	//if i want single elements means
	fmt.Printf("The Name is %v and Email is %v\n", sudhakar.Name, sudhakar.Email)

	sudhakar.GetStatus()
	sudhakar.NewMail()
	fmt.Printf("The Name is %v and Email is %v\n", sudhakar.Name, sudhakar.Email)

}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    string
}

// methods
func (u User) GetStatus() {
	fmt.Println("Give me the status of user and it is: ", u.Status)
}

// in this we tried to manuplate the email but its copy got manupliated but it didnot
// manupliate the orignal and it is there
func (u User) NewMail() {
	u.Email = "test@go.dev"
	fmt.Println("Email of this user is: ", u.Email)
}
