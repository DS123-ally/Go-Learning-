package main
import (
	"fmt"
	"sync"
)

func task (wg *sync.WaitGroup){
	defer wg.Done()
	fmt.Println("Gorountine executed")
}

func main(){
	var wg sync.WaitGroup

	wg.Add(3)

	go task(&wg)
	go task(&wg)
	go task(&wg)



	wg.Wait()

	 fmt.Println("All goroutines completed")
}

