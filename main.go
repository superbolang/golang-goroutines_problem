package main

import "fmt"

func main() {
	fmt.Println("=== GOROUTINE LEAK")
	// useWorker()
	// useWorkerWithContext()
	// useWorkerWithDone()

	fmt.Println("=== RACE CONDITION")
	// race()
	// useMutex()
	// useAtomic()

	fmt.Println("=== DEADLOCK")
	// deadLocks()
	// useBuffered()
	// problematicDeadlock()
	// fixedDeadlock()

	fmt.Println("=== RESOURCE EXHAUSTION")
	// useFetch()
	// useMyWorker()
	// problematicMassCreation()
	// fixedWorkerPool()

	fmt.Println("=== CHANNEL BLOCKING")
	// block()
	// useSelect()
	// problematicBlocking()
	// fixedNonBlocking()

	fmt.Println("=== PANIC RECOVERY")
	// testPanic() // Run once to see the result, panic will crsh the entire program
	// useRecover()
	// problematicPanic() // Run once to see the result, panic will crsh the entire program
	// fixedPanicRecovery()

}
