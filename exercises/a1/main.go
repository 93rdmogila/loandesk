package main

import (
	"fmt"
	"sync"
)

type Book struct {
	ID, LoanDays int
}

func main() {
	var wg sync.WaitGroup
	fmt.Println("Fees in parallel")
	books := []Book{{42, 0}, {7, 30}, {0, 0}, {18, 5}, {23, 0}, {51, 0}}
	fees := make([]int, len(books))
	for i, t := range books {
		wg.Go(func() {
			fees[i] = t.LoanDays * 100
		})
	}
	wg.Wait()
	total := 0
	for i, t := range books {
		fmt.Printf("book %d: %d tenge\n", t.ID, fees[i])
		total += fees[i]
	}
	fmt.Printf("total: %d tenge", total)
}
