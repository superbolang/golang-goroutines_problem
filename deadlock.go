package main

import (
	"fmt"
	"time"
)

// DEADLOCKS

func deadLocks() {
	fmt.Println("\n\nSimulate deadlocks")
	// Unbuffered channel
	ch := make(chan int)

	// This goroutine sends a value to the channel
	go func() {
		fmt.Println("Sending value to channel...")
		ch <- 42 // This will block until someone receives
		fmt.Println("Value sent")
	}()

	// Main goroutine is blocked waiting to receive
	// But we never get here because the send operation is blocking
	// and no other goroutine is available to receive

	// Deadlocks occurs here
	value := <-ch
	fmt.Println("Received:", value)
}

// Solution - use buffered channel and timeouts
func useBuffered() {
	fmt.Println("\n\nSolution with buffered channel and timeouts")

	// Buffered channel with capacity 1
	ch := make(chan int, 1)

	// This goroutine sends a value to the channel
	go func() {
		fmt.Println("Sending value to the channel...")

		// Use select with timeout for sending
		select {
		case ch <- 42:
			fmt.Println("Value sent successfully")
		case <-time.After(1 * time.Second):
			fmt.Println("Timeout while sending - no receiver ready")
		}
	}()

	// Simulate some works in main goroutine
	time.Sleep(500 * time.Millisecond)

	// Use select with timeout for receiving
	select {
	case value := <-ch:
		fmt.Println("Received:", value)
	case <-time.After(1 * time.Second):
		fmt.Println("Timeout while receiving - no value available")
	}

	// Allow time for goroutine to finish (not strictly needed here), use wg.Wait() in real app
	time.Sleep(time.Second)
}

// Example deadlock
func problematicDeadlock() {
	fmt.Println("\n\nSimulating deadlock")
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		ch1 <- 1
		<-ch2 // Waiting for ch2
	}()

	go func() {
		ch2 <- 2
		<-ch1 // Waiting for ch1
	}()

	time.Sleep(time.Second)
	fmt.Println("This might not print due to deadlock")
}

// Solution - fixed deadlock
func fixedDeadlock() {
	fmt.Println("\n\nSolution with fixed deadlock")
	ch1 := make(chan int, 1)
	ch2 := make(chan int, 1)

	go func() {
		ch1 <- 1
		select {
		case val := <-ch2:
			fmt.Printf("Received: %d\n", val)
		case <-time.After(time.Second):
			fmt.Println("Timeout on ch2")
		}
	}()

	go func() {
		ch2 <- 2
		select {
		case val := <-ch1:
			fmt.Printf("Received: %d\n", val)
		case <-time.After(1 * time.Second):
			fmt.Println("Timeout on ch1")
		}
	}()

	time.Sleep(2 * time.Second)
	fmt.Println("Program completed successfully")

}
