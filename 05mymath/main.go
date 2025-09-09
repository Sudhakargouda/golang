package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("Welcome to maths")

	rand.Seed(time.Now().UnixNano())
	fmt.Println(rand.Intn(5) + 1)
}
