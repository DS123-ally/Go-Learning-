# Go (Golang) - Conditional Statements

## Introduction

Conditional statements in Go are used for decision-making. They control program execution based on whether specified conditions are true or false.

## Types of Conditional Statements

1. `if` Statement
2. `if-else` Statement
3. `if-else if` Ladder
4. Nested `if` Statement
5. `switch` Statement

## 1. If Statement

Executes a block of code when the condition is true.

```go
if age >= 18 {
    fmt.Println("Eligible")
}
```

## 2. If-Else Statement

Executes one block if the condition is true and another if false.

```go
if age >= 18 {
    fmt.Println("Eligible")
} else {
    fmt.Println("Not Eligible")
}
```

## 3. If-Else If Ladder

Checks multiple conditions sequentially.

```go
marks := 75

if marks >= 90 {
    fmt.Println("Grade A")
} else if marks >= 60 {
    fmt.Println("Grade B")
} else if marks >= 40 {
    fmt.Println("Grade C")
} else {
    fmt.Println("Fail")
}
```

## 4. Nested If Statement

An `if` statement inside another `if` statement.

```go
age := 20
hasID := true

if age >= 18 {
    if hasID {
        fmt.Println("Entry Allowed")
    }
}
```

## 5. Switch Statement

Selects one block of code from multiple cases.

```go
day := 2

switch day {
case 1:
    fmt.Println("Monday")
case 2:
    fmt.Println("Tuesday")
case 3:
    fmt.Println("Wednesday")
default:
    fmt.Println("Invalid Day")
}
```

## Key Points

- Go does not require parentheses around conditions.
- Curly braces `{}` are mandatory.
- Conditions must evaluate to a Boolean value.
- `switch` supports multiple cases.
- `default` executes when no case matches.

## How to Run

```bash
go run main.go
```

## References

- [GeeksforGeeks – Go Language](https://www.geeksforgeeks.org/go-language/)
- [Go Official Documentation](https://go.dev/doc/)
