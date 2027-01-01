# loandesk — Concurrency in Go: the Loan Desk

**Author:** Yerzhanov Amanzhol (SE-2526, Astana IT University)  
**Module:** `github.com/<username>/loandesk` (Go 1.26)

## Repository Layout

```text
loandesk/
├── go.mod
├── books.csv
├── README.md
├── exercises/
│   ├── a1/main.go
│   ├── a2/main.go
│   ├── a3/main.go
│   ├── a4/main.go
│   ├── a5/main.go
│   └── a6/main.go
├── catalog/
│   ├── book.go
│   ├── count.go
│   ├── registry.go
│   ├── simulate.go
│   └── *_test.go
└── cmd/
    └── loandesk/
        ├── main.go
        └── main_test.go
```

## How to Run

### Part A Exercises

```bash
go run -race ./exercises/a1
go run -race ./exercises/a2
go run -race ./exercises/a3
go run -race ./exercises/a4
go run -race ./exercises/a5
go run ./exercises/a6
```

> Note: On Windows, if `-race` requires cgo, enable `CGO_ENABLED=1` with a C compiler installed (or run in a Linux/WSL environment).

### Part B Command (`loandesk`)

```bash
go run ./cmd/loandesk
go run ./cmd/loandesk -file books.csv -workers 4 -members 3
go run ./cmd/loandesk -workers 1
go run ./cmd/loandesk -workers 8
go run ./cmd/loandesk -members 5
go run ./cmd/loandesk -workers 0
go run ./cmd/loandesk -file dup.csv
```

### Tests, Formatting, and Vet

```bash
go test -race -count=10 ./...
gofmt -l .
go vet ./...
```

## Expected Command Output (`go run ./cmd/loandesk`)

```text
Loaded 12 books from books.csv
Records 12
Sequential 7
Channel 7
Mutex 7
Every ID seen once: true
Cancelled run stopped
Members 3 tried 12 books each
Borrowed 7, rejected 29
Available after simulation 0
Available after returns 7
```

## Part A — README Questions

### A1. Fees in parallel
Six goroutines write to `fees[i]`, each to its own distinct index `i`. Because no two goroutines access the same slice element (and the slice header/length is fixed before launching them), there is no shared mutable memory conflict and no mutex is needed.

### A2. Hand-off on an unbuffered channel
A single sender goroutine writes the six IDs sequentially into one unbuffered channel, so each send synchronizes directly with a receive in `main` before the next value is sent. In a worker pool with two workers, goroutines race for scheduling and completion timing, so the order in which results arrive is non-deterministic.

### A3. Trace a buffered channel
Moving `ids <- 0` above the receive causes a deadlock because the channel has capacity `2` and already holds two unread values (`42` and `7`). The first line of the message is:

```text
fatal error: all goroutines are asleep - deadlock!
```

### A4. Zero can be a real message
Stopping on `id == 0` prints `id 42` and `id 7`, then exits early. That is wrong for this catalog because `0` is a valid book ID (`Data Structures Primer`), so checking `id == 0` falsely treats a real record as a sentinel and drops book `0` as well as the remaining IDs (`18`, `23`, `51`).

### A5. Stop a producer
After `close(done)`, `<-done` is immediately ready, so `select` chooses randomly between `case out <- i:` and `case <-done:`; if the runtime picks the send branch, one extra number can be sent. `main` drains the remaining values until `out` is closed so the producer goroutine is guaranteed to finish before printing `producer stopped`.

### A6. Lost updates
Even if an unsafe run happens to print `20000`, it is still broken because `n++` is not atomic and has a data race under the Go memory model. For example, goroutine A and goroutine B can both read `n = 100`, both compute `101`, and both write `101`, losing one increment.

First three lines of the `go run -race` report (replace with your actual run output if needed):

```text
WARNING: DATA RACE
Read at 0x00c0000180a0 by goroutine 7:
  main.main.func1()
```

## Part C — Design Questions

1. **Channel ownership and closing:** The producer (`feed`) closes `jobs`, a dedicated coordinator goroutine closes `results` after `wg.Wait()` on the producer and all workers, and a dedicated coordinator goroutine closes `outcomes` after all member goroutines finish. A worker cannot close `results` because multiple workers send to it concurrently; closing from one worker would race with other workers' sends and cause a panic (`send on closed channel`).
2. **Workers sending with plain `results <- r`:** If workers do not select on `<-done`, a worker blocked on `results <- r` (when no receiver is reading) cannot observe cancellation and stays stuck forever, causing a goroutine leak and preventing `wg.Wait()` from completing.
3. **Why the cancelled run count is never printed:** Cancelling early stops the pipeline before all books are processed, so any partial count would be incomplete and misleading rather than a valid catalog total.
4. **What `Registry`'s mutex protects:** The mutex in `Registry` protects the `loans` map (and its invariants). Checking whether a book is available/held and updating the map must happen under one lock so two goroutines cannot both pass the availability check and borrow the same book (TOCTOU race).
5. **Changing book ID 7 from `30` loan days to `0`:** Book `7` becomes available (`Available() == true`), so `Sequential`, `Channel`, and `Mutex` increase from `7` to `8`, simulation `Borrowed` increases from `7` to `8`, `Rejected` decreases accordingly (e.g., for 3 members / 36 attempts: `28`; for 5 members / 60 attempts: `52`), and `Available after simulation` remains `0` while `Available after returns` becomes `8`. Internally, the registry initializes one fewer `EarlierLoan` entry and conducts one more concurrent borrow/return cycle, even though structural output lines like `Records 12` and `Every ID seen once: true` stay the same.
