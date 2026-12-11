
# Keywords in Go

## What are Keywords?

Keywords are reserved words in the Go programming language that have predefined meanings and specific purposes.

They are part of Go's syntax and cannot be used as identifiers, such as variable names, function names, or constant names.

## List of Go Keywords

Go has 25 reserved keywords.

| Category | Keywords |
|---|---|
| Declaration | `var`, `const`, `func`, `type`, `import`, `package` |
| Control Flow | `if`, `else`, `switch`, `case`, `default`, `for`, `range` |
| Jump Statements | `break`, `continue`, `goto`, `fallthrough` |
| Functions & Concurrency | `return`, `go`, `defer`, `select` |
| Types & Interfaces | `struct`, `interface`, `map`, `chan` |

**Note:** The table above groups common keywords but does not represent a complete or mutually exclusive categorization. The complete list is below.

## All 25 Go Keywords

```go
break       default       func        interface   select
case        defer         go          map         struct
chan        else          goto        package     switch
const       fallthrough   if          range       type
continue    for           import      return      var
```

## Example Program

```go
package main

import "fmt"

func main() {
    var age int = 21
    const name = "Dinesh"

    if age >= 18 {
        fmt.Println(name, "is an adult")
    } else {
        fmt.Println(name, "is a minor")
    }

    for i := 1; i <= 3; i++ {
        fmt.Println(i)
    }
}
```

## Important Points

1. Go contains exactly 25 keywords.
2. Keywords are reserved and cannot be used as identifiers.
3. Keywords are case-sensitive.
4. Keywords have predefined meanings in Go syntax.
5. You can use built-in functions and types as identifiers, but doing so is generally discouraged.

## Conclusion

Keywords are fundamental building blocks of Go programming. They define the structure, control flow, declarations, and behavior of Go programs.
