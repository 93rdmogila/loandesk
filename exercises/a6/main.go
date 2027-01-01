package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("Lost updates")
	var wg sync.WaitGroup
	n := 0
	for range 2 {
		wg.Go(func() {
			for range 10_000 {
				n++
			}
		})
	}
	nMutex := withMutex()
	nChannel := withChannel()
	wg.Wait()
	fmt.Println("count:", n)
	fmt.Println("with mutex:", nMutex)
	fmt.Println("with channel:", nChannel)
}

func withMutex() int {
	var mu sync.Mutex
	var wg sync.WaitGroup
	n := 0
	for range 2 {
		wg.Go(func() {
			for range 10_000 {
				mu.Lock()
				n++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return n
}

func withChannel() int {
	var wg sync.WaitGroup
	ch := make(chan int)
	for range 2 {
		wg.Go(func() {
			local := 0
			for range 10_000 {
				local++
			}
			ch <- local
		})
	}

	return <-ch + <-ch
}
