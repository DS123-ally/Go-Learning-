# Goroutines - Concurrency in Golang

## Introduction

A Goroutine is a lightweight thread managed by the Go runtime. It allows multiple functions to execute concurrently within a Go program.

Goroutines are created using the `go` keyword.

## Syntax

```go
go functionName()
```

## Example

```go
package main

import (
    "fmt"
    "time"
)

func sayHello() {
    fmt.Println("Hello from Goroutine!")
}

func main() {
    go sayHello()

    time.Sleep(time.Second)
    fmt.Println("Main Function")
}
```

## Output

```text
Hello from Goroutine!
Main Function
```

*Note: Output order can vary because goroutines execute concurrently.*

## Key Points

- Goroutines are lightweight and efficient.
- Created using the `go` keyword.
- Managed by the Go runtime.
- Multiple goroutines can execute concurrently.
- Use synchronization to coordinate goroutines.


## How to Run

```bash
go run main.go
```

