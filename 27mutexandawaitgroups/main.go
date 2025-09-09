package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("welcome mutex and wait groups")

	wg := &sync.WaitGroup{}
	mut := &sync.RWMutex{}
	var score = []int{0}

	wg.Add(4)

	go func(wg *sync.WaitGroup, mut *sync.RWMutex) {
		fmt.Println("One R")
		mut.Lock()
		score = append(score, 1)
		mut.Unlock()
		wg.Done()
	}(wg, mut)

	go func(wg *sync.WaitGroup, mut *sync.RWMutex) {
		fmt.Println("Two R")
		mut.Lock()
		score = append(score, 2)
		mut.Unlock()
		wg.Done()
	}(wg, mut)

	go func(wg *sync.WaitGroup, mut *sync.RWMutex) {
		fmt.Println("Three R")
		mut.Lock() // FIXED: was using RLock incorrectly
		score = append(score, 3)
		mut.Unlock()
		wg.Done()
	}(wg, mut)

	go func(wg *sync.WaitGroup, mut *sync.RWMutex) {
		fmt.Println("Four R")
		mut.RLock()
		fmt.Println("Score:", score)
		mut.RUnlock()
		wg.Done()
	}(wg, mut)

	wg.Wait()

	mut.RLock()
	fmt.Println("Final Score:", score)
	mut.RUnlock()
}

// Concepts Explained
// Mutex vs RWMutex

// | Type      | Used For              | Allows Multiple Goroutines?       | Purpose                                        |
// | --------- | --------------------- | --------------------------------- | ---------------------------------------------- |
// | `Mutex`   | `Lock()`/`Unlock()`   | ❌ Only one goroutine at a time    | **Full exclusive lock** for reading or writing |
// | `RWMutex` | `RLock()`/`RUnlock()` | ✅ Multiple readers (only readers) | Allows many reads, **but blocks writes**       |
// |           | `Lock()`/`Unlock()`   | ❌ Only one writer at a time       | Writers block everything                       |

// You must not write while using RLock() — it's for read-only access.

// What does mut.Lock() do?
// It locks the critical section. This means:

// Only one goroutine can enter that section at a time.

// Other goroutines (readers or writers) must wait.

// What does mut.RLock() do?
// It allows multiple readers to access the data at the same time, as long as no writer is holding a lock.

// But: ❌ RLock() does not protect you if you write to the variable. It's only for safe reading

// What does WaitGroup do?
// It waits for a number of goroutines to finish. These steps matter:

// wg.Add(n) — Set how many goroutines you're waiting for.

// Each goroutine calls wg.Done() when finished.

// wg.Wait() blocks until all Done() calls are received.

// Summary:
// ✔ Use Lock() for writes.

// ✔ Use RLock() only for reads.

// ✔ Always wg.Add(n) before spawning n goroutines.

// ✔ Each goroutine must call wg.Done() once.
