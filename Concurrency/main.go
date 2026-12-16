package main
import "fmt"
import "time"

func display(str string){
	for i:=0;i < 4;i++{
		fmt.Println(str)
	}
}

/*func main(){
	go display("Hello, Goroutine") // Run  concurrently

	display("Hello, Dinesh") // Run normally
}

*/


/* Running Goroutines with Delay
To allow goroutines to complete, we can use time.Sleep() */

func main(){
	go display("Hello, Goroutine") // Run concurrently
	time.Sleep(time.Second)

	display("Hello, Dinesh") // Run normally
}