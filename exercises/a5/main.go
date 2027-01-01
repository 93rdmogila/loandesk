package main

import (
	"fmt"
)

func produce(done <-chan struct{}) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		i := 1
		for {
			select {
			case out <- i:
				i++
			case <-done:
				return
			}
		}
	}()
	return out
}

func main() {
	fmt.Println("Stop a producer")
	done := make(chan struct{})
	ch := produce(done)
	for range 3 {
		fmt.Println(<-ch)
	}
	close(done)
	for range ch {
	}
	fmt.Println("producer stopped")
}
