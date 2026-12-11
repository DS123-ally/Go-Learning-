package main
import "fmt"

func main(){

	a:= 10
	a = 20
	fmt.Println("Simple Assignment:",a)

	// Arithmetic assignment
    a += 5
    fmt.Println("Arithmetic Assignment:", a)

	// Bitwise assignment
    a &= 7
    fmt.Println("Bitwise Assignment:", a)

	 // Shift assignment
    a <<= 2
    fmt.Println("Shift Assignment:", a)
}

