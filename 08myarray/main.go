package main

import "fmt"

func main() {
	fmt.Println("Welcome to array in golang")

	var fruitList [4]string

	fruitList[0] = "Apple"
	fruitList[1] = "chiku"
	fruitList[2] = "orange"
	fruitList[3] = "bannana"

	fmt.Println("Fruit lists is : ", fruitList)
	fmt.Println("Fruit lists length is : ", len(fruitList))

	var veglist = [3]string{"potato", "beans", "mushroom"}
	fmt.Println("Veg list is: ", veglist)
	fmt.Println("Veg list is: ", len(veglist))

	//in arrays what u declare in box[] like this that len only it will give
}
