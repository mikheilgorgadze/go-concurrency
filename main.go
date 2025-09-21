package main

import (
	"fmt"
	"sync"
	"time"
)


func infiniteCount(thing string) {
	for i := 1; i <= 10; i++ {
		fmt.Println(i, thing)
		time.Sleep(time.Second * 1)
	}
}

func countWithChannel(thing string, c chan string) {
	for i := 1; i <= 10; i++ {
		fmt.Println("count with channel is executing")
		c <- thing
		time.Sleep(time.Second * 1)
	}
	close(c)
}

func main() {
	var wg sync.WaitGroup
	c := make(chan string, 2)

	wg.Go(func(){
		c <- "Hello world"
		c <- "Hi"
	})
	wg.Wait()

	fmt.Println(len(c))

	msg := <- c
	fmt.Println(msg)

	msg = <- c
	fmt.Println(msg)

}
