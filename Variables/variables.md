
# Variables in Go

## What are Variables?

Variables are named storage locations used to store data values in a program.

In Go, variables are declared using the `var` keyword or the short variable declaration operator `:=`.

Each variable has a name, data type, and value.

## 1. Variable Declaration

Go provides different ways to declare variables.

### Using var keyword

```go
package main

import "fmt"

func main() {
    var name string = "Dinesh"
    var age int = 21

    fmt.Println(name)
    fmt.Println(age)
}
```

### Using Type Inference

Go automatically determines the variable's data type from its assigned value.

```go
package main

import "fmt"

func main() {
    var name = "Dinesh"
    var age = 21

    fmt.Println(name)
    fmt.Println(age)
}
```

### Using Short Variable Declaration

The `:=` operator declares and initializes a variable.

```go
package main

import "fmt"

func main() {
    name := "Dinesh"
    age := 21

    fmt.Println(name)
    fmt.Println(age)
}
```

Note: Short variable declarations can only be used inside functions.

## 2. Multiple Variable Declaration

You can declare multiple variables together.

```go
package main

import "fmt"

func main() {
    var name, city string = "Dinesh", "Pune"
    var age, marks int = 21, 90

    fmt.Println(name, city)
    fmt.Println(age, marks)
}
```

## 3. Variable Declaration Without Initialization

Go automatically assigns a zero value if a variable is declared without an initial value.

| Data Type | Zero Value |
|---|---|
| int | 0 |
| float64 | 0 |
| string | "" |
| bool | false |
| pointer | nil |

Example:

```go
package main

import "fmt"

func main() {
    var age int
    var name string
    var isStudent bool

    fmt.Println(age)
    fmt.Println(name)
    fmt.Println(isStudent)
}
```

Output:

```text
0

false
```

## 4. Constants vs Variables

| Variables | Constants |
|---|---|
| Declared using `var` | Declared using `const` |
| Values can change | Values cannot change |
| Can be initialized later | Must be initialized when declared |
| Supports runtime values | Must be a constant expression |

Example:

```go
package main

import "fmt"

func main() {
    var age = 21
    const country = "India"

    age = 22

    fmt.Println(age)
    fmt.Println(country)
}
```

## 5. Important Rules

1. Variable names must follow Go identifier naming rules.
2. Variables are case-sensitive.
3. A variable's data type determines what values it can store.
4. Go does not allow unused local variables.
5. Variables declared with `var` can be initialized later.
6. Use `:=` for short variable declarations inside functions.

## Conclusion

Variables are essential in Go programming because they store and manage data during program execution. Go provides flexible variable declaration methods using `var`, type inference, and the short declaration operator `:=`.
