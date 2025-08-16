package main

import (
	"fmt"
	"time"
)

// CHANNEL BLOCKING

func processData(ch chan string, data string) {
	// Simulate slow processing
	time.Sleep(3 * time.Second)
	ch <- "Processed: " + data
}

func block() {
	fmt.Println("\n\nSimulate channel blocking")
	ch := make(chan string)

	// Start processing
	go processData(ch, "important data")

	// This will block indefinitely waiting for the channel
	result := <-ch
	fmt.Println(result)

	// More problematic example with sender blocking
	unbuffered := make(chan int)

	go func() {
		fmt.Println("Sending to unbufferd channel")
		unbuffered <- 42 // This will block forever if no receiver
		fmt.Println("This will never print")
	}()

	// Main goroutine continues without receiving
	time.Sleep(time.Second)
	fmt.Println("Main exiting, leaving goroutine blocked")
}

/*
Problem Explanation:

1. The first receive operation result := <-ch blocks main goroutine for 3 seconds
2. The unbuffered channel example shows a goroutine blocked forever waiting for a receiver
3. No timeout handling means the program can hang indefinitely
4. No way to proceed if the channel operation takes too long or never completes
*/

// Solution - with select and timeout
func processDataSelect(ch chan string, data string) {
	// Simulate slow process
	time.Sleep(3 * time.Second)
	select {
	case ch <- "Processed: " + data:
		fmt.Println("Data processed successfully")
	default:
		fmt.Println("Receiver not ready, dropping data")
	}
}

func useSelect() {
	fmt.Println("\n\nSolution With Select & Timeout")
	ch := make(chan string, 1) // Buffered channel helps prevent blocking

	// Receive with timeout
	select {
	case result := <-ch:
		fmt.Println("Received:", result)
	case <-time.After(1 * time.Second):
		fmt.Println("Timeout: Processing took to long")
	}

	// Safe sending to unbefferd channel with timeout
	unbuffered := make(chan int)

	go func() {
		fmt.Println("Attemping to send unbuffered channel")
		select {
		case unbuffered <- 42:
			fmt.Println("Send successful")
		case <-time.After(500 * time.Millisecond):
			fmt.Println("Timeout: no receiver available, giving up")
		}
	}()
	// Attemping to receive with timeout
	select {
	case val := <-unbuffered:
		fmt.Println("Received value:", val)
	case <-time.After(time.Second):
		fmt.Println(("No value received in time"))
	}
	time.Sleep(2 * time.Second) // Allow goroutines to finish
}

/*
Solution Explanation:

1. Select with Timeout: Each channel operation has a maximum wait time
2. Buffered Channel: Helps prevent sender blocking when appropriate
3. Non-blocking Options: Default cases or timeouts ensure progress
4. Graceful Failure: Timeouts provide clear feedback instead of hanging
5. Resource Cleanup: Prevents goroutine leaks from blocked operations

Key improvements:

1. Receive Timeout: case <-time.After(1 * time.Second) prevents indefinite waits
2. Send Timeout: Same pattern works for sending operations
3. Buffered Channels: Where appropriate, buffers prevent temporary blocking
4. Default Cases: Alternative path when channel operations would block
5. Explicit Timeouts: Clear deadlines for all blocking operations
*/

/* Common pattern

// Receive with timeout
select {
case x := <-ch:
	// use x
case <-time.After(timeout):
	// timeout logic
}

// Send with timeout
select {
case ch <- data:
	// send succeeded
case <-time.After(timeout):
	// timeout logic
}

// Non-blocking check
select {
case x := <-ch:
	// use x
default:
	// no data available
}

*/

// Problem - goroutines getting stuck on channel operation
func problematicBlocking() {
	fmt.Println("\n\nSimulating channel blocking")

	ch := make(chan string) // Unbuffered channel
	go func() {
		ch <- "Hello" // This will block if no receiver
		ch <- "World" // This may never executed
	}()

	time.Sleep(time.Second)
	fmt.Println(<-ch) // Only reads one value
	// Second value remains in channel, goroutine blocked
}

// Solution - use select
func fixedNonBlocking() {
	fmt.Println("\n\nSimulating blocking with select")
	ch := make(chan string)
	done := make(chan string)

	go func() {
		message := []string{"Hello", "World", "Go"}
		for _, msg := range message {
			select {
			case ch <- msg:
				fmt.Printf("Sent: %s\n", msg)
			case <-time.After(500 * time.Millisecond):
				fmt.Printf("Timeout sending: %s\n", msg)
			case <-done:
				return
			}
		}
		close(ch)
	}()

	// Read with tmeout
	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				fmt.Println("Channel closed")
				return
			}
			fmt.Printf("Received: %s\n", msg)
		case <-time.After(2 * time.Second):
			fmt.Println("No more message, closing")
			close(done)
			return
		}
	}
}
