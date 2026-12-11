package main

import "fmt"

func main() {
    a, b := true, false

    fmt.Println("Logical AND:", a && b)
    fmt.Println("Logical OR:", a || b)
    fmt.Println("Logical NOT:", !a)
}