package main

import "fmt"

func main() {
	fmt.Println("Welocme to loops in goLnag ")

	days := []string{"Sunday", "Tuesday", "Wednesday", "Friday", "Saturday"}

	fmt.Println(days)

	// for d := 0; d < len(days); d++ {
	// 	fmt.Println(days[d])
	// }

	// for i := range days {
	// 	fmt.Println(days[i])
	// }

	//it is like foreach like
	// for index, day := range days {
	// 	fmt.Printf("the index is %v and the day is %v\n", index, day)
	// }

	//if u want to ignore means
	// for _, day := range days {
	// 	fmt.Printf("index is and the value is %v\n", day)
	// }

	//it is like while loop
	roughValue := 1

	for roughValue < 10 {

		if roughValue == 2 {
			goto lco
		}

		// if roughValue == 5 {
		// 	break
		// }

		if roughValue == 5 {
			roughValue++
			continue
		}
		fmt.Println("the value is: ", roughValue)
		roughValue++
	}

lco:
	fmt.Println("welcome to example.com")

}
