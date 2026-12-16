package main

import "fmt"
import "time"

func main(){
	go func(s string){
		for i:=0;i<3;i++ {
			fmt.Println(s)
			time.Sleep(500 * time.Millisecond)

		}
	}("Hello, Anonymous Function")

	time.Sleep(2 * time.Second) // Allow Goroutine to finish 
	fmt.Println("Main Function Complete.")
}