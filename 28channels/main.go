package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("Welcome to channels")

	myCh := make(chan int, 2) //here in buffer we added the 2 means how many values u wnat to send we add here
	wg := &sync.WaitGroup{}

	// myCh <- 5
	// fmt.Println(<-myCh)

	wg.Add(2)

	//<-chan means receiving inside the box and the keyword is
	//Receive ONLY (R ONLY)
	go func(ch <-chan int, wg *sync.WaitGroup) {
		val, isChannelOpen := <-myCh

		fmt.Println(isChannelOpen)
		fmt.Println(val)
		fmt.Println(<-myCh)
		// fmt.Println(<-myCh) //here this print i did because i vaue but we have to a number above in channel
		wg.Done()
	}(myCh, wg)

	//chan<- inside the box it is going something and the keyword for this
	//Send ONLY
	go func(ch chan<- int, wg *sync.WaitGroup) {
		myCh <- 5
		myCh <- 6
		close(myCh)
		wg.Done()
	}(myCh, wg)

	wg.Wait()
}
