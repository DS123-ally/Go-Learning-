
# Operators in Go

## What are Operators?

Operators are special symbols used to perform operations on variables and values.

Go provides different types of operators to perform arithmetic calculations, comparisons, logical operations, assignments, and bitwise operations.

## 1. Arithmetic Operators

Arithmetic operators are used to perform mathematical calculations.

| Operator | Description | Example |
|---|---|---|
| `+` | Addition | `a + b` |
| `-` | Subtraction | `a - b` |
| `*` | Multiplication | `a * b` |
| `/` | Division | `a / b` |
| `%` | Modulus (remainder) | `a % b` |

Example:

```go
package main

import "fmt"

func main() {
    a := 10
    b := 3

    fmt.Println(a + b)
    fmt.Println(a - b)
    fmt.Println(a * b)
    fmt.Println(a / b)
    fmt.Println(a % b)
}
```

Output:

```text
13
7
30
3
1
```

## 2. Relational (Comparison) Operators

These operators compare two values and return a Boolean result (`true` or `false`).

| Operator | Description |
|---|---|
| `==` | Equal to |
| `!=` | Not equal to |
| `>` | Greater than |
| `<` | Less than |
| `>=` | Greater than or equal to |
| `<=` | Less than or equal to |

Example:

```go
package main

import "fmt"

func main() {
    a := 10
    b := 20

    fmt.Println(a == b)
    fmt.Println(a != b)
    fmt.Println(a > b)
    fmt.Println(a < b)
    fmt.Println(a >= b)
    fmt.Println(a <= b)
}
```

## 3. Logical Operators

Logical operators are used to combine or reverse Boolean conditions.

| Operator | Description |
|---|---|
| `&&` | Logical AND |
| `||` | Logical OR |
| `!` | Logical NOT |

Example:

```go
package main

import "fmt"

func main() {
    age := 21
    hasID := true

    fmt.Println(age >= 18 && hasID)
    fmt.Println(age < 18 || hasID)
    fmt.Println(!hasID)
}
```

## 4. Assignment Operators

Assignment operators are used to assign or update variable values.

| Operator | Description | Equivalent |
|---|---|---|
| `=` | Assign | `a = 10` |
| `+=` | Add and assign | `a = a + 5` |
| `-=` | Subtract and assign | `a = a - 5` |
| `*=` | Multiply and assign | `a = a * 5` |
| `/=` | Divide and assign | `a = a / 5` |
| `%=` | Modulus and assign | `a = a % 5` |

Example:

```go
package main

import "fmt"

func main() {
    a := 10

    a += 5
    fmt.Println(a)

    a -= 3
    fmt.Println(a)

    a *= 2
    fmt.Println(a)
}
```

## 5. Bitwise Operators

Bitwise operators perform operations on individual bits of integer values.

| Operator | Description |
|---|---|
| `&` | Bitwise AND |
| `|` | Bitwise OR |
| `^` | Bitwise XOR |
| `&^` | Bit clear (AND NOT) |
| `<<` | Left shift |
| `>>` | Right shift |

Example:

```go
package main

import "fmt"

func main() {
    a := 5
    b := 3

    fmt.Println(a & b)
    fmt.Println(a | b)
    fmt.Println(a ^ b)
    fmt.Println(a &^ b)
    fmt.Println(a << 1)
    fmt.Println(a >> 1)
}
```

## 6. Unary Operators

Unary operators operate on a single operand.

| Operator | Description |
|---|---|
| `+` | Positive value |
| `-` | Negative value |
| `!` | Logical NOT |
| `^` | Bitwise complement |
| `&` | Address of a variable |
| `*` | Dereference a pointer |

Example:

```go
package main

import "fmt"

func main() {
    a := 10

    ptr := &a

    fmt.Println(-a)
    fmt.Println(!true)
    fmt.Println(*ptr)
    fmt.Println(&a)
}
```

## 7. Increment and Decrement Operators

Go supports increment (`++`) and decrement (`--`) statements.

Example:

```go
package main

import "fmt"

func main() {
    a := 10

    a++
    fmt.Println(a)

    a--
    fmt.Println(a)
}
```

Output:

```text
11
10
```

**Note:** In Go, `++` and `--` are statements, not expressions. They cannot be used inside assignments or larger expressions.

## 8. Operator Precedence

Operator precedence determines the order in which operators are evaluated.

| Precedence | Operators |
|---|---|
| Highest | `*`, `/`, `%`, `<<`, `>>`, `&`, `&^` |
| | `+`, `-`, `|`, `^` |
| | `==`, `!=`, `<`, `<=`, `>`, `>=` |
| | `&&` |
| Lowest | `||` |

Parentheses `()` can be used to control the order of evaluation.

## Important Points

1. Operators perform operations on variables and values.
2. Comparison operators return Boolean values.
3. Logical operators work with Boolean expressions.
4. Bitwise operators work on integer values.
5. Go does not support the ternary operator (`condition ? a : b`).
6. Go does not have a dedicated exponentiation operator. Use `math.Pow()` for floating-point exponentiation.

## Conclusion

Operators are fundamental building blocks of Go programming. They help perform calculations, compare values, evaluate conditions, manipulate bits, and update variables.
