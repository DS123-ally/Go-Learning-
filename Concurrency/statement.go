package main
import "fmt"
import "time"


func task1(ch chan string){
	time.Sleep(2 * time.Second)
	ch <- "Task 1 Completed "
}

func task2(ch chan string){
	time.Sleep(4 * time.Second)
	ch <- "Task 2 Completed "
}

func main(){

	ch1 := make(chan string)
	ch2 := make(chan string)

	go task1(ch1)
	go task2(ch2)


	select {
	case msg1 := <- ch1:
		fmt.Println(msg1)

    case msg2 := <- ch2:
		fmt.Println(msg2)
	}
}

/*

select {
    case value := <-channel1:
        // Executes if channel1 is ready to send/receive
    case channel2 <- value:
        // Executes if channel2 is ready to send/receive
    default:
        // Executes if no other case is ready
}

Key Points:
1. select waits until at least one channel operation is ready.
2. If multiple cases are ready, one is chosen at random.
3. The default case executes if no other case is ready, avoiding a block.


*/