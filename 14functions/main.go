package main

import "fmt"

func main() {
	fmt.Println("Welcome to functuon in golang")
	gretter()

	//in this funciton we shd nt decalre another function means like this func saa(){}
	//any other func means we can call here

	result := adder(3, 5)

	fmt.Println("the value of sum is: ", result)

	proRes, myMessage := proAdder(2, 3, 4, 5, 6)
	fmt.Println("The result of proAdder is: ", proRes)
	fmt.Println("THe msg of proadder is: ", myMessage)
}

func adder(valone int, valTwo int) int {
	return valone + valTwo
}

func proAdder(values ...int) (int, string) {
	total := 0

	for _, val := range values {
		total += val
	}

	//if we return another thing means above mark it
	return total, "Hello how are u"
}

func gretter() {
	fmt.Println("Namesty akshay sani")
}
