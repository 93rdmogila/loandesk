package catalog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

func (b Book) Available() bool {
	return b.LoanDays == 0
}

func LoadCSV(r io.Reader) ([]Book, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("line 1: %w", err)
	}
	if len(header) != 3 ||
		strings.TrimSpace(header[0]) != "id" ||
		strings.TrimSpace(header[1]) != "title" ||
		strings.TrimSpace(header[2]) != "loan_days" {
		return nil, errors.New("line 1: invalid header")
	}
	var books []Book
	line := 1
	seen := map[int]int{}
	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if len(rec) != 3 {
			return nil, fmt.Errorf("line %d: invalid records number", line)
		}
		id, err := strconv.Atoi(strings.TrimSpace(rec[0]))
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid id", line)
		}
		title := strings.TrimSpace(rec[1])
		if title == "" {
			return nil, fmt.Errorf("line %d: title is empty", line)
		}
		loanDays, err := strconv.Atoi(strings.TrimSpace(rec[2]))
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid loan_days", line)
		}
		if loanDays < 0 {
			return nil, fmt.Errorf("line %d: negative loan_days", line)
		}
		if _, ok := seen[id]; ok {
			return nil, fmt.Errorf("line %d: duplicate id %d (first seen on line %d)", line, id, seen[id])
		}
		seen[id] = line
		books = append(books, Book{ID: id, Title: title, LoanDays: loanDays})
	}
	return books, nil
}

func Sequential(books []Book) int {
	count := 0
	for _, book := range books {
		if book.Available() {
			count++
		}
	}
	return count
}
