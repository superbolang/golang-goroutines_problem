package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// RACE CONDITION

func race() {
	fmt.Println("\n\nSimulate race condition")
	// wg is used to wait for all goroutine to finish
	var wg sync.WaitGroup

	// The shared variable that will be accessed by multiple goroutine
	var counter int

	// Number of goroutine to start
	const numGoroutines = 1000

	// We are adding the number of goroutines to to the WaitGroup
	wg.Add(numGoroutines)

	// Start a large number of goroutines
	for range numGoroutines {
		go func() {
			// Defer wg.Done() to signal that this goroutine is finished
			// right before it exits
			defer wg.Done()

			// This is the critical section where the race condition occurs
			// Multiple goroutines will read the value of 'counter'
			// increment it, and write it back
			// The problem (the race)
			// 1. Goroutine A reads 'counter' (e.g.. value is 10)
			// 2. Goroutine B reads 'counter' (value is still 10)
			// 3. Goroutine A increments its local copy to 11 and writes it back
			// 4. Goroutine B increments its local copy to 11 and writes it back
			// We've lost an increment operation
			counter++
		}()
	}

	// Wait for all goroutines to complete their execution
	wg.Wait()

	// The final value is always be less than 1000
	fmt.Printf("Expected value: 1000, final value: %d\n", counter)
}

// Solution - use mutex
func useMutex() {
	fmt.Println("\n\nGoroutine with mutex")

	var wg sync.WaitGroup
	// mu is the mutex that will protect our variable
	var mu sync.Mutex
	var counter int
	const numGoroutines = 1000
	wg.Add(numGoroutines)
	for range numGoroutines {
		go func() {
			defer wg.Done()

			// Lock the mutex before accessig the shared resource
			// If another goroutine has the lock, this one will wait
			// until it released
			mu.Lock()

			// This is now a 'safe' critical section
			// Only one gorutine can execute this code at a time
			counter++

			// Unlck the mutex after we are done with the shared resource
			// allowing other waiting goroutine to procedd
			mu.Unlock()
		}()
	}

	wg.Wait()

	// With the mutex the final value is always be correct
	fmt.Printf("Expected value: 1000, final value: %d\n", counter)
}

// Solution - use atomic
func useAtomic() {
	fmt.Println("\n\nGoroutine with atomic")

	var wg sync.WaitGroup
	// The shared variable, we use int64 because the atomic package
	// provide functions specifically for this type
	var counter int64

	const numGoroutines = 1000
	wg.Add(numGoroutines)
	for range numGoroutines {
		go func() {
			defer wg.Done()

			// This is the safe atomic operation atomic.Addint64 take two arguments
			// 1. A pointer to the integer variable to modify
			// 2. The value to add (can be negative to substract)
			// This function guarantees that the read, modify, and write
			// cycle is completeed without interruption from other goroutines
			atomic.AddInt64(&counter, 1)
		}()

	}
	wg.Wait()
	// With atomic operatin the final value is always be correct
	fmt.Printf("Expected value: 1000, final value: %d\n", counter)
}
