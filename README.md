# GOLANG - COMMON GOROUTINES PROBLEM  

## Goroutine Overview

-   Lightweight threads (2KB initial stack)
-   Managed by Go runtime
-   Can run millions concurrently

## 6 Major Problems and Possible Solutions

### Problems Covered:

1.  **Goroutine Leaks** → Context cancellation
2.  **Race Conditions** → Mutex/Atomic operations
3.  **Deadlocks** → Buffered channels + timeouts
4.  **Resource Exhaustion** → Worker pool pattern
5.  **Channel Blocking** → Select with timeout
6.  **Unhandled Panics** → Recover mechanism

## Key Takeaways:

**Prevention Strategies:**

-   Always provide termination conditions
-   Use proper synchronization primitives
-   Implement timeouts and cancellation
-   Limit goroutine creation
-   Handle panics gracefully

**Testing:**

-   Use `go test -race` to detect race conditions
-   Monitor goroutine counts with `runtime.NumGoroutine()`
-   Test concurrent scenarios thoroughly

Go's philosophy: "Don't communicate by sharing memory; share memory by communicating" - emphasizing channels over shared variables where possible.

## Summary

1.  **Always provide termination conditions** for goroutines
2.  **Use sync primitives** (Mutex, WaitGroup, channels) for coordination
3.  **Implement timeouts** to prevent indefinite blocking
4.  **Limit goroutine creation** with worker pools
5.  **Handle panics** with recover() in goroutines
6.  **Use context** for cancellation and timeout management
7.  **Monitor goroutine counts** in production
8.  **Test concurrent code** thoroughly with race detector (`go test -race`)

## Quick Reference

| **Problem**         | **Solution**                          | **Pattern**                                        |
|---------------------|---------------------------------------|----------------------------------------------------|
| Goroutine leak      | Context/Done channel                  | select { case <-ctx.Done(): return }               |
| Race condition      | Mutex/Atomic                          | mu.Lock(); defer mu.Unlock()                       |
| Deadlock            | Buffered channels/Select with timeout | select { case <-ch: ... case <-time.After(...): }  |
| Resource exhaustion | Worker pools                          | Limited number of workers + task queue             |


