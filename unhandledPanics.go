package main

import (
	"fmt"
	"log"
	"sync"
	"time"
)

// UNHANDLED PANICS

func riskyOperation(divisor int) {
	if divisor == 0 {
		panic("Division by zero") // This will crash the program
	}
	result := 10 / divisor
	fmt.Println("Result:", result)
}

func testPanic() {
	fmt.Println("\n\nSimulating panics")

	// This will cause an unhandled panic
	riskyOperation(0)

	// This will never be reached
	fmt.Println("Program completed successfully")
}

/*
Problem Explanation:

1. The riskyOperation function panics when divisor is zero
2. There's no recovery mechanism in place
3. The panic propagates up the call stack
4. The program crashes with a stack trace
5. Any cleanup or graceful shutdown code won't execute
*/

// Solution - use recover mechanism
func safeOperation(divisor int) {
	// Defered anonymous function handles panic recovery
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Recover from panic: %v\n", r)
		}
	}()
	if divisor == 0 {
		panic("Division by zero") // This will be recoverd
	}
	result := 10 / divisor
	fmt.Println("Result:", result)
}

func useRecover() {
	fmt.Println("\n\nSimulate recover mechanism")

	// This will panic bur be recovered
	safeOperation(0)

	// This will execute successfully
	safeOperation(2)

	fmt.Println("Program completed successfully")
}

/*
Solution Explanation:

1. Deferred Recovery: The defer statement ensures the recovery function runs
2. Panic Capture: recover() catches the panic and returns the panic value
3. Graceful Handling: The program continues execution instead of crashing
4. Logging: The panic is logged for debugging purposes
5. Clean Continuation: Subsequent operations execute normally

Key improvements:

1. Program Stability: Prevents unexpected crashes
2. Error Visibility: Panics are logged rather than disappearing
3. Resource Cleanup: Allows proper cleanup operations to execute
4. Selective Handling: Can choose which panics to recover from
5. Production Ready: Suitable for long-running services

Remember:

- Only use recover when you can meaningfully handle the failure
- Document which panics your code might recover from
- Don't overuse - sometimes letting a panic crash is the right approach
- Recover only works in the same goroutine where the panic occurred
*/

/* Advance pattern

// Recovery with context
defer func() {
	if r := recover(); r != nil {
		fmt.Printf("Recovered in function %s: %v\n", getFunctionName(), r)
	}
}()

// Recovery with error return
func safeCall() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered from panic: %v", r)
		}
	}()
	// risky operations here
	return nil
}

// Goroutine-specific recovery
go func() {
	defer func() {
		if r := recover(); r != nil {
			log.Println("Goroutine recovered:", r)
		}
	}()
	// risky goroutine code
}()
*/

// Problem - panics can crash the entire program
func problematicPanic() {
	fmt.Println("\n\nSimulating panics")
	for i := range 5 {
		go func(id int) {
			if id == 3 {
				panic("Something went wrong") // Crash the entire program
			}
			fmt.Printf("Goroutine %d completed\n", id)
		}(i)
	}
	time.Sleep(2 * time.Second)
}

// Solution - panic recover
func fixedPanicRecovery() {
	fmt.Println("\n\nSimulating panic recovery")
	var wg sync.WaitGroup
	for i := range 5 {
		wg.Add(1)
		go func(id int) {
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("Goroutine %d panicked: %v\n", id, r)
				}
				wg.Done()
			}()

			if id == 3 {
				panic("Something went wrong") // Handled gracefully
			}
			fmt.Printf("Goroutine %d completed\n", id)
		}(i)
	}

	wg.Wait()
	fmt.Println("All goroutines finished, program continues")
}
