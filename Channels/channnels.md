# Channels in Golang

Channels are a built-in feature of Go that enables communication
and synchronization between goroutines. They allow goroutines
to send and receive data without directly sharing memory.

## 1. Creating a Channel

A channel can be created using the `make()` function.

### Syntax

```go
channelName := make(chan dataType)
```

### Example

```go
ch := make(chan int)
messages := make(chan string)
```

## 2. Channel Operations

| Operation | Syntax |
|-----------|--------|
| Create | `ch := make(chan int)` |
| Send | `ch <- value` |
| Receive | `value := <-ch` |
| Close | `close(ch)` |
| Length | `len(ch)` |
| Capacity | `cap(ch)` |

The `<-` operator represents the direction of data flow.

## 3. Sending and Receiving Data

```go
package main

import "fmt"

func main() {
    ch := make(chan int)

    go func() {
        ch <- 100
    }()

    value := <-ch
    fmt.Println(value)
}
```

### Output

```text
100
```

### Explanation

- `make(chan int)` creates an integer channel.
- `go func()` starts an anonymous goroutine.
- `ch <- 100` sends a value to the channel.
- `<-ch` receives the value from the channel.
- The main goroutine waits until the value is available.

## 4. Types of Channels

### A. Unbuffered Channel

An unbuffered channel has zero storage capacity.
The sender and receiver must both be ready for communication.

```go
package main

import "fmt"

func main() {
    ch := make(chan string)

    go func() {
        ch <- "Hello Go"
    }()

    fmt.Println(<-ch)
}
```

### Output

```text
Hello Go
```

### B. Buffered Channel

A buffered channel has a fixed storage capacity.
The sender can send values without waiting for a receiver
until the buffer becomes full.

```go
package main

import "fmt"

func main() {
    ch := make(chan int, 3)

    ch <- 10
    ch <- 20
    ch <- 30

    fmt.Println(<-ch)
    fmt.Println(<-ch)
    fmt.Println(<-ch)
}
```

### Output

```text
10
20
30
```

## 5. Buffered vs Unbuffered Channels

| Feature | Unbuffered | Buffered |
|---------|------------|----------|
| Capacity | Zero | Greater than zero |
| Declaration | `make(chan int)` | `make(chan int, 3)` |
| Sending | Waits for receiver | Waits when buffer is full |
| Receiving | Waits for sender | Waits when buffer is empty |
| Communication | Direct handoff | Can be asynchronous |

## 6. Channel Directions

Channels can be classified based on the direction of data flow.

### A. Bidirectional Channel

Allows both sending and receiving data.

```go
var ch chan int
```

### B. Send-Only Channel

Allows only sending data.

```go
func send(ch chan<- int) {
    ch <- 100
}
```

### C. Receive-Only Channel

Allows only receiving data.

```go
func receive(ch <-chan int) {
    fmt.Println(<-ch)
}
```

### Complete Example

```go
package main

import "fmt"

func send(ch chan<- int) {
    ch <- 100
}

func receive(ch <-chan int) {
    fmt.Println(<-ch)
}

func main() {
    ch := make(chan int)

    go send(ch)
    receive(ch)
}
```

### Output

```text
100
```

## 7. Closing a Channel

The `close()` function indicates that no more values
will be sent through a channel.

```go
close(ch)
```

### Example

```go
package main

import "fmt"

func main() {
    ch := make(chan int, 2)

    ch <- 10
    ch <- 20

    close(ch)

    fmt.Println(<-ch)
    fmt.Println(<-ch)
}
```

### Output

```text
10
20
```

Values already stored in the channel can still be received
after closing it.

## 8. Checking Whether a Channel Is Closed

Go provides the comma-ok syntax to check whether a value
was successfully received.

```go
value, ok := <-ch
```

- `ok = true`: A value was received.
- `ok = false`: The channel is closed and empty.

### Example

```go
package main

import "fmt"

func main() {
    ch := make(chan int, 1)

    ch <- 10
    close(ch)

    value, ok := <-ch
    fmt.Println(value, ok)

    value, ok = <-ch
    fmt.Println(value, ok)
}
```

### Output

```text
10 true
0 false
```

## 9. Iterating Over a Channel

The `for range` loop receives values until the channel
is closed and all remaining values have been consumed.

```go
package main

import "fmt"

func main() {
    ch := make(chan int)

    go func() {
        for i := 1; i <= 5; i++ {
            ch <- i
        }
        close(ch)
    }()

    for value := range ch {
        fmt.Println(value)
    }
}
```

### Output

```text
1
2
3
4
5
```

## 10. Select Statement

The `select` statement allows a goroutine to wait for
multiple channel operations.

```go
package main

import "fmt"

func main() {
    ch1 := make(chan string, 1)
    ch2 := make(chan string, 1)

    ch1 <- "Channel 1"
    ch2 <- "Channel 2"

    select {
    case msg := <-ch1:
        fmt.Println(msg)

    case msg := <-ch2:
        fmt.Println(msg)
    }
}
```

### Possible Output

```text
Channel 1
```

If multiple cases are ready, Go selects one pseudo-randomly.

## 11. Length and Capacity of a Channel

- `len()` returns the number of buffered values.
- `cap()` returns the channel's buffer capacity.

```go
package main

import "fmt"

func main() {
    ch := make(chan int, 5)

    ch <- 10
    ch <- 20

    fmt.Println("Length:", len(ch))
    fmt.Println("Capacity:", cap(ch))
}
```

### Output

```text
Length: 2
Capacity: 5
```

## 12. Deadlock in Channels

A deadlock can occur when goroutines are blocked and
no goroutine can continue execution.

```go
package main

func main() {
    ch := make(chan int)

    ch <- 10
}
```

### Output

```text
fatal error: all goroutines are asleep - deadlock!
```

This occurs because an unbuffered channel has no receiver.

## 13. Nil Channel

A channel declared without initialization has a nil value.

```go
var ch chan int
```

- Sending to a nil channel blocks indefinitely.
- Receiving from a nil channel blocks indefinitely.
- Closing a nil channel causes a panic.

## 14. Advantages of Channels

- Communication between goroutines.
- Synchronization of concurrent operations.
- Type-safe data transfer.
- Reduced need for explicit locks.
- Support for concurrent programming patterns.

## 15. Best Practices

- Close channels from the sender side when appropriate.
- Never send data to a closed channel.
- Never close an already closed channel.
- Use `for range` to consume values until closure.
- Avoid unnecessary buffering.
- Ensure channels are properly initialized.

## References

- [GeeksforGeeks - Concurrency and Parallelism](https://www.geeksforgeeks.org/go-language/go-concurrency-and-parallelism/)
- [GeeksforGeeks - Close a Channel](https://www.geeksforgeeks.org/go-language/go-close-a-channel/)
- [Go Language Specification](https://go.dev/ref/spec#Channel_types)