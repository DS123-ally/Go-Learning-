# Go (Golang) - For Loops

## Introduction

In Go, the `for` loop is used to execute a block of code repeatedly until a specified condition becomes false.

Go supports different ways of using the `for` loop.

## Types of For Loops

1. Traditional For Loop
2. While-Style For Loop
3. Infinite For Loop
4. Range For Loop
5. Nested For Loop

## 1. Traditional For Loop

Used when the number of iterations is known.

```go
for i := 1; i <= 5; i++ {
    fmt.Println(i)
}
```

## 2. While-Style For Loop

Executes while the condition is true.

```go
i := 1

for i <= 5 {
    fmt.Println(i)
    i++
}
```

## 3. Infinite For Loop

Runs continuously until stopped using `break` or another control mechanism.

```go
for {
    fmt.Println("Hello Go")
    break
}
```

## 4. Range For Loop

Used to iterate over arrays, slices, maps, strings, and other iterable data.

```go
numbers := []int{10, 20, 30, 40}

for index, value := range numbers {
    fmt.Println(index, value)
}
```

## 5. Nested For Loop

A loop inside another loop.

```go
for i := 1; i <= 3; i++ {
    for j := 1; j <= 2; j++ {
        fmt.Println(i, j)
    }
}
```

## Loop Control Statements

### Break
Terminates the loop.

```go
for i := 1; i <= 5; i++ {
    if i == 3 {
        break
    }
    fmt.Println(i)
}
```

### Continue
Skips the current iteration.

```go
for i := 1; i <= 5; i++ {
    if i == 3 {
        continue
    }
    fmt.Println(i)
}
```

## Key Points

- Go uses only the `for` keyword for looping.
- Go does not have separate `while` or `do-while` loops.
- `range` helps iterate over collections.
- `break` terminates a loop.
- `continue` skips the current iteration.

## How to Run

```bash
go run main.go
```

## References

- [GeeksforGeeks – Go Loops](https://www.geeksforgeeks.org/go-language/loops-in-go-language/)
- [Official Go Documentation](https://go.dev/tour/flowcontrol/1)