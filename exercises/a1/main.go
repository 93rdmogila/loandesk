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
	for i := range books {
		wg.Go(func() {
			fees[i] = 100 * books[i].LoanDays
		})
	}
	wg.Wait()
	var total int
	for i, b := range books {
		total += fees[i]
		fmt.Printf("book %d: %d tenge\n", b.ID, fees[i])
	}
	fmt.Printf("total: %d tenge", total)
}
