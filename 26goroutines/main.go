package main

import (
	"fmt"
	"net/http"
	"sync"
)

var signals = []string{"test"}

var wg sync.WaitGroup //pointer
var mut sync.Mutex    //pointer

func main() {
	fmt.Println("Welcome to goLang goroutines")
	// go greeter("Hello")
	// greeter("world")

	websiteList := []string{
		"https://google.com",
		"https://fb.com",
		"https://go.dev",
		"https://github.com",
	}

	for _, web := range websiteList {
		go getStatusCode(web)
		wg.Add(1)
	}

	wg.Wait()
	fmt.Println(signals)
}

//concepts of goroutines where parallel and concurrency
//concurrency one after another task work
//parallel all task done once
//so when we add go infront of greeter above u see u will get output only world
//And the Hello stops beacause gorutine means it runs threads as by go keyword we stoped it and didnot say when to come or given the time
//And by adding time it will come as time is added that's why
//and the time we used in for loop is not correct method to wait the routine

// func greeter(s string) {
// 	for i := 0; i < 6; i++ {
// 		// time.Sleep(3 * time.Millisecond)
// 		fmt.Println(s)
// 	}
// }

func getStatusCode(endpoint string) {
	defer wg.Done()

	res, err := http.Get(endpoint)

	if err != nil {
		fmt.Println("OOPS in endpoint")
	} else {
		mut.Lock()
		signals = append(signals, endpoint)
		mut.Unlock()

		fmt.Printf("%d status code for %s\n", res.StatusCode, endpoint)
	}
}
