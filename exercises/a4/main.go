package main

import "fmt"

type Book struct {
	ID, LoanDays int
}

func ids(books []Book) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, book := range books {
			ch <- book.ID
		}

	}()
	return ch

}
func main() {
	fmt.Println("Zero can be a real message")
	books := []Book{{42, 0}, {7, 30}, {0, 0}, {18, 5}, {23, 0}, {51, 0}}
	ch := ids(books)
	for {
		v, ok := <-ch
		if !ok {
			fmt.Println("closed")
			break
		} else {
			fmt.Println("id", v)
		}
	}

	count := 0
	for range ids(books) {
		count++
	}
	fmt.Printf("range saw %d IDs", count)

}
