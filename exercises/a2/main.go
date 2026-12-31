package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hand-off on an unbuffered channel")
	snapshots := []int{42, 7, 0, 18, 23, 51}
	ids := make(chan int)
	go func() {
		for _, i := range snapshots {
			ids <- i
		}
	}()
	for i := 0; i < len(snapshots); i++ {
		fmt.Print(<-ids, " ")
	}

}
