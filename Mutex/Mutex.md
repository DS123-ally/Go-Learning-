
# Mutex in Golang

## Introduction

Mutex (Mutual Exclusion) is a synchronization mechanism in Go that prevents multiple goroutines from accessing a shared resource simultaneously within a protected critical section.

It is available in the `sync` package and is commonly used to prevent race conditions.

## Mutex Methods

| Method | Description |
|--------|-------------|
| `Lock()` | Acquires the lock. |
| `Unlock()` | Releases the lock. |
| `TryLock()` | Attempts to acquire the lock without blocking. |

## Syntax

```go
var mu sync.Mutex

mu.Lock()
// Access shared resource
mu.Unlock()
```

## Example

```go
package main

import (
    "fmt"
    "sync"
)

var counter int
var mu sync.Mutex

func increment(wg *sync.WaitGroup) {
    defer wg.Done()

    mu.Lock()
    counter++
    mu.Unlock()
}

func main() {
    var wg sync.WaitGroup

    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go increment(&wg)
    }

    wg.Wait()

    fmt.Println("Counter:", counter)
}
```

### Output

```text
Counter: 1000
```

## How Mutex Works

1. A goroutine acquires the lock using `Lock()`.
2. Other goroutines attempting to acquire the same lock must wait.
3. The goroutine accesses or modifies the shared resource.
4. The goroutine releases the lock using `Unlock()`.
5. Another goroutine can acquire the lock.

## Working Diagram

```mermaid
flowchart TD
    A[Goroutine 1] --> B[Acquire Lock]
    C[Goroutine 2] --> D[Wait for Lock]
    B --> E[Access Shared Resource]
    E --> F[Release Lock]
    F --> D
    D --> G[Acquire Lock]
    G --> H[Access Shared Resource]
    H --> I[Release Lock]
```

## Mutex with Defer

Using `defer` ensures the lock is released when the function returns.

```go
func increment() {
    mu.Lock()
    defer mu.Unlock()

    counter++
}
```

## Mutex vs RWMutex

| Mutex | RWMutex |
|-------|---------|
| Allows one lock holder at a time | Allows multiple concurrent readers |
| Uses `Lock()` and `Unlock()` | Supports `RLock()` and `RUnlock()` |
| Suitable for general synchronization | Suitable for read-heavy operations |

## Mutex vs WaitGroup

| Mutex | WaitGroup |
|-------|-----------|
| Protects shared resources | Waits for goroutines to complete |
| Prevents race conditions when used correctly | Synchronizes task completion |
| Uses Lock and Unlock | Uses Add, Done and Wait |

## Detecting Race Conditions

Go provides a built-in race detector.

```bash
go run -race main.go
```

## Use Cases

- Protecting shared variables
- Concurrent map operations
- Thread-safe counters
- Managing shared resources
- Preventing race conditions

## Key Points

- Always release a mutex after acquiring it.
- Use `defer mu.Unlock()` when appropriate.
- Never copy a mutex after its first use.
- Incorrect locking can cause deadlocks.
- Keep critical sections as short as practical.

## References

- [Go Sync Package](https://pkg.go.dev/sync)
- [Go by Example - Mutexes](https://gobyexample.com/mutexes)
