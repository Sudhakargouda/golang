package main

import "fmt"

func changeMap(m map[string]int) {
	m["age"] = 18
}

func main() {
	// fmt.Println("maps in golang")

	// languages := make(map[string]string)

	// languages["JS"] = "javascript"
	// languages["PY"] = "Python"
	// languages["RB"] = "Ruby"

	// fmt.Println("List all languages: ", languages)
	// fmt.Println("JS short for: ", languages["JS"])

	// //to delete we have to use delete keyword
	// delete(languages, "RB")
	// fmt.Println("List all languages: ", languages)

	// for key, value := range languages {
	// 	fmt.Printf("For key %v, value is %v\n", key, value)
	// }

	student := map[string]int{
		"age": 15,
	}

	changeMap(student)
	fmt.Println(student["age"]) // Output: ???

}
