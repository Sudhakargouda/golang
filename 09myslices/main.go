package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("welcome to slices")

	var fruitList = []string{"Apple", "mango", "bannana"}
	fmt.Printf("Type of fruitlist is %T \n", fruitList)

	// fruitList = append(fruitList, "orange", "pickle")
	// fmt.Println(fruitList)

	// fruitList = fruitList[1:3]
	// fmt.Println(fruitList)

	highScores := make([]int, 4)

	highScores[0] = 23
	highScores[1] = 34
	highScores[2] = 45
	highScores[3] = 88
	// highScores[4] = 23 // her if i add one number extra means it will err because i defined
	//4 upp that why

	//as in memory it store the 4 value but when we use append it will reloacate the memory
	// add the number thats it wont give me the error correct

	highScores = append(highScores, 40, 86, 93) //here it will append
	fmt.Println(highScores)

	//sorting
	fmt.Println(sort.IntsAreSorted(highScores))
	sort.Ints(highScores)
	fmt.Println(highScores)

	//remove an index element
	var courses = []string{"ruby", "go", "python", "C", "swift"}
	fmt.Println(courses)
	var index int = 2

	courses = append(courses[:index], courses[index+1:]...)
	fmt.Println(courses)

}
