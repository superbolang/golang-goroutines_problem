package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

// RESOURCE EXHAUSTION

func fetchURL(url string, wg *sync.WaitGroup) {
	defer wg.Done()

	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error fetching %s: %v\n", url, err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("Fetched %s, status: %s\n", url, resp.Status)
}

func useFetch() {
	fmt.Println("\n\nSimulate resource exhaustion")
	var wg sync.WaitGroup
	urls := []string{
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.x.com",
		"https://www.instagram.com",
		"https://www.thread.com",
		"https://www.stackoverflow.com",
		"https://www.tokopedie.com",
		// Imagine hundreds or thousands more URLs...
	}

	for _, url := range urls {
		wg.Add(1)
		go fetchURL(url, &wg)
	}

	wg.Wait()
	fmt.Println("All requests completed")
}

/*
Problem Explanation:

1. Uncontrolled Goroutine Creation: A new goroutine is spawned for each URL without any limit
2. Resource Exhaustion: With thousands of URLs, this would create thousands of goroutines simultaneously
3. System Limitations: This can exhaust memory, file descriptors, or network connections
4. Performance Degradation: Excessive context switching between goroutines can slow down the program
5. Potential Crashes: The program might crash or be killed by the OS when resources are exhausted
*/

// Solution - use worker pool pattern
func myWorker(id int, jobs <-chan string, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for url := range jobs {
		resp, err := http.Get(url)
		if err != nil {
			results <- fmt.Sprintf("Error fetching %s: %v\n", url, err)
			continue
		}
		defer resp.Body.Close()
		results <- fmt.Sprintf("Worker %d fetched %s, status: %s\n", id, url, resp.Status)
	}
}

func useMyWorker() {
	fmt.Println("\n\nSolution with worker pool pattern")

	const numWorkers = 10 // Limit concurrent goroutines
	var wg sync.WaitGroup

	urls := []string{
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.x.com",
		"https://www.instagram.com",
		"https://www.thread.com",
		"https://www.stackoverflow.com",
		"https://www.tokopedie.com",
		// Can safely handle hunfreds or thousands more URLs
	}

	jobs := make(chan string, len(urls))
	results := make(chan string, len(urls))

	// Start worker pool
	for i := range numWorkers {
		wg.Add(1)
		go myWorker(i, jobs, results, &wg)
	}

	// Send jobs to worker
	for _, url := range urls {
		jobs <- url
	}
	close(jobs) // Clos echannel to signal workers to exit when done

	// Start goroutine to wait for workers to finish
	go func() {
		wg.Wait()
		close(results) // Close results channel when all workers are done
	}()

	// Process results
	for result := range results {
		fmt.Println(result)
	}
	fmt.Println("All request completed")
}

/*
Solution Explanation:

1. Controlled Concurrency: Fixed number of worker goroutines (10 in this case)
2. Job Queue: URLs are sent to workers via a buffered channel
3. Result Collection: Workers send results through a separate channel
4. Graceful Shutdown: Proper channel closing and WaitGroup usage ensure clean completion
5. Resource Management: Prevents exhaustion by limiting concurrent operations

Key improvements:

1. Predictable Resource Usage: Never creates more than numWorkers goroutines
2. Better Performance: Optimal balance between concurrency and overhead
3. Scalability: Can handle large numbers of tasks without resource exhaustion
4. Clean Shutdown: Properly waits for all work to complete before exiting
5. Error Handling: Maintains visibility into failures while continuing other work

The worker pool pattern is particularly useful for:

1. Network requests (as shown)
2. Database operations
3. CPU-intensive tasks
4. Any I/O-bound work where you want to limit concurrent operations
*/

// Problem - resource exhaustion
func problematicMassCreation() {
	fmt.Println("\n\nSimulate resource exhaustion: create 100000 goroutines at once")
	for i := range 100000 {
		go func(id int) {
			// Simulate work
			time.Sleep(time.Second)
		}(i)
	}
	time.Sleep(2 * time.Second)
	// 100000 goroutines created at once
	fmt.Println("100000 goroutines created")
}

// Solution - use worker pool patter
func fixedWorkerPool() {
	fmt.Println("\n\nSimulate worker pool pattern")
	time.Sleep(2 * time.Second)

	const numWorkers = 10
	const numTasks = 100000

	tasks := make(chan int, 100)
	var wg sync.WaitGroup

	// Start worker goroutines
	for i := range numWorkers {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for taskID := range tasks {
				// Simulate work
				time.Sleep(10 * time.Millisecond)
				fmt.Printf("WOrker %d completed task %d\n", workerID, taskID)
			}
		}(i)
	}

	// Send tasks
	go func() {
		defer close(tasks)
		for i := range numTasks {
			tasks <- i
		}
	}()

	wg.Wait()
	fmt.Println("All tasks completed with controlled resources")
}
