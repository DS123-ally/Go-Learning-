
# Identifiers in Go

## What are Identifiers?

Identifiers are names given to program elements such as variables, functions, constants, packages, and types.

They allow developers to identify and reference different elements within a Go program.

## Naming Rules

Go identifiers follow these rules:

1. An identifier can contain letters, digits, and underscores (`_`).
2. An identifier cannot start with a digit.
3. Identifiers are case-sensitive.
4. Go keywords cannot be used as identifiers.
5. Use meaningful names to improve code readability.

## Examples

```go
package main

import "fmt"

func main() {
    var studentName string = "Dinesh"
    var age int = 21

    const college = "AISSMS IOIT"

    fmt.Println(studentName)
    fmt.Println(age)
    fmt.Println(college)
}
```

## Case Sensitivity

Go treats uppercase and lowercase identifiers as different names.

```go
var name string = "Dinesh"
var Name string = "Seervi"
```

Here, `name` and `Name` are two different identifiers.

## Scope of Identifiers

Scope determines where an identifier can be accessed within a Go program.

- **Local Scope:** Declared inside a function or block.
- **Package Scope:** Declared outside functions and accessible throughout the same package.
- **Exported Identifiers:** Names beginning with an uppercase letter can be accessed from other packages.
- **Unexported Identifiers:** Names beginning with a lowercase letter are accessible only within their package.

## Important Points

- Identifiers are case-sensitive.
- Meaningful names improve readability.
- Uppercase first letters make identifiers exported.
- Lowercase first letters make identifiers unexported.

## Conclusion

Identifiers are essential in Go because they provide names to program elements and help developers organize, access, and manage code effectively.
