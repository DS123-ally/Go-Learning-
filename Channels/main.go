package main
import "fmt"

func main(){

	var a chan int
	if a == nil {
		fmt.Println("Channel is nil")
		a = make(chan int)
		fmt.Printf("Type of a is %T", a)
	}
}

/*
 Sending and receiving from a channel

In the first line, the arrow points outwards from a and hence we are reading from channel a and storing the value to the variable data.

data := <- a // read from channel a


In the second line, the arrow points towards a and hence we are writing to channel a.

a <- data // write to channel a

*/