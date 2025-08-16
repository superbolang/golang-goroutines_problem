package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

// GOROUTINE LEAK

// worker is a goroutine that is supposed to process jobs. However, it has no way of knowing when to stop
func worker(jobs <-chan int) {
	fmt.Println("Worker: waiting for a job...")
	// This worker will block here forever if the main function
	// exits without closing the channel or sending more jobs.
	// This is the leak. The goroutine will never be garbage collected
	for j := range jobs {
		fmt.Printf("Worker : Processing job %d\n", j)
		// Simulate some work
		time.Sleep(500 * time.Millisecond)
	}
	// This line will never be reached in this example
	fmt.Println("Worker: Finished")
}

func useWorker() {
	fmt.Println("\n\nSimulating goroutine leak")
	fmt.Println("Number of goroutine at start:", runtime.NumGoroutine())
	jobs := make(chan int, 5)

	// Start the worker goroutine
	go worker(jobs)

	// Send one job to worker
	fmt.Println("Main: Sending job 1")
	jobs <- 1

	// In a real application, the main function might decide to move on
	// for various reasons (e.g., an error occurred, a timeout was reached,
	// or the user canceled the operation).
	// Here, we'll just wait a bit and then exit.
	time.Sleep(2 * time.Second)

	fmt.Println("Number of goroutine at finish:", runtime.NumGoroutine())
	fmt.Println("Main: Exiting.")
	// When main exits, the worker goroutine is still alive and blocked,
	// waiting for more jobs on the 'jobs' channel. It has been leaked.
}

// Solution - user worker with context cancellation
func workerWithContext(ctx context.Context, jobs <-chan int) {
	for {
		select {
		// Case 1; The context was canceled.
		// The ctx.Done() channel is closed when the congtext is canceled.
		// This case will be selected, and goroutine can exit
		case <-ctx.Done():
			fmt.Println("Worker : Cancellation signal received. Shutting down")
			return // Exit function prevents leaking
		// Case 2: A new job was received
		case j, ok := <-jobs:
			// 'ok' will be false if the channel is closed and empty
			if !ok {
				fmt.Println("Worker: jobs channel closed. Shutting down")
				return
			}
			fmt.Printf("Worker: Processing job %d\n", j)
			// Simulate some work
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func useWorkerWithContext() {
	fmt.Println("\n\nHandling goroutine leak with context calcellation")
	fmt.Println("Number of goroutine at start:", runtime.NumGoroutine())
	jobs := make(chan int, 5)

	// Create a context that can be canceled.
	// `context.WithCancel` returns a copy of the parent context
	// along with `cancel` function
	ctx, cancel := context.WithCancel(context.Background())

	// Start the worker goroutine, passing the context to it
	go workerWithContext(ctx, jobs)

	// Send one job to the worker
	fmt.Println("Main: Sending job 1")
	jobs <- 1

	// Let the worker process the job
	time.Sleep(2 * time.Second)

	// Now exdplicitly cancel the context to signal the worker to stop
	fmt.Println("Main: signaling cancellation to the worker")
	cancel() // This closes the ctx.Done() channel

	// Give the worker a moment to shut down before the main function exist
	time.Sleep(100 * time.Millisecond)

	fmt.Println("Number of goroutine at finish:", runtime.NumGoroutine())
	fmt.Println("Main: Exiting")
}

// Solution - use worker with done channel
func workerWithDone(done <-chan struct{}, jobs <-chan int) {
	for {
		select {
		// Case 1: the done channel was closed
		// A receive from a closed channel returns the zero value for the type
		// immediately. This case will be selected, and the goroutine can exit
		case <-done:
			fmt.Println("Worker: Done signal receive. Shutting down")
			return // Exit the function prevents leaking
		case j, ok := <-jobs:
			if !ok {
				fmt.Println("Worker: Jobs channel closed. Shutting down")
				return
			}
			fmt.Printf("Worker: Processing job %d\n", j)
			// Simulate some work
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func useWorkerWithDone() {
	fmt.Println("\n\nHandling goroutine leak with done channel")
	fmt.Println("Number of goroutine at start:", runtime.NumGoroutine())

	jobs := make(chan int, 5)
	// Create a channel to signal completion
	// The empty struct is often used as it consumes no memory
	done := make(chan struct{})

	// Start the worker goroutine, passing the done channel to it
	go workerWithDone(done, jobs)

	// Send one job to the worker
	fmt.Println("Main: sending job 1")
	jobs <- 1

	// Let the worker process the job
	time.Sleep(2 * time.Second)

	// Signal the worker to stop by closing the done channel
	fmt.Println("Main : signaling done to the worker")
	close(done)

	// Give the worker a moment to shut down before the main function exist
	time.Sleep(100 * time.Millisecond)

	fmt.Println("Number of goroutine at finish:", runtime.NumGoroutine())
	fmt.Println("Main: Exiting")
}
