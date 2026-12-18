# Assignment 1. Library Loans in Go

## Student Information

- Name: Rakhym Sabyr
- Group: SE-2517
- Repository: https://github.com/sabyr2007-design/Assignment_1_Go

## How to Run the Program

Requirements: Go 1.26 or later.

Open a terminal in the project root directory and run:

```bash
go test -v ./...
```

To run the demonstration:

```bash
go run .
```

To format the source code:

```bash
go fmt ./...
```

## Program Design

The project contains two packages:

- `catalog` stores books and implements the library business rules.
- `main` demonstrates the catalog operations and prints the results.

Each book contains an ID, a title and a loan period. A loan period of 0 means that the book is available.

## Why Both a Slice and a Map Are Used

The catalog uses a slice (`[]Book`) and a map (`map[int]int`) for different purposes.

The slice stores books in their insertion order. It is used to list all books in the correct order.

The map connects each book ID to its position in the slice. This allows the program to find a book by its ID efficiently.

## How Missing IDs Are Distinguished from Position Zero

The map lookup returns two values: the position and a boolean indicating whether the key exists.

The boolean is important because position 0 is valid. Therefore, the program checks whether the ID exists instead of assuming that position 0 means the ID is missing.

## Deferred Calls

The program registers two deferred calls:

1. `defer fmt.Println("CLOSED")`
2. `defer printSummary(c)`

Deferred calls execute in last-in, first-out order. Therefore, `printSummary` runs first and `CLOSED` is printed last.

The summary function receives the catalog pointer. It reads the books when the function executes, so it counts the final catalog state after all operations.

## Two Additional Checks

### Check 1: Returning an Already Available Book

- **Starting state:** Book 42 is available (`LoanDays = 0`).
- **Request:** `Return(42)`.
- **Expected result:** `AVAILABLE`.
- **Observed result:** `AVAILABLE`.
- **Final state:** Book 42 remains available (`LoanDays = 0`).

### Check 2: Invalid Loan Period for a Book Already on Loan

- **Starting state:** Book 7 is on loan for 30 days (`LoanDays = 30`).
- **Request:** `Borrow(7, 0)`.
- **Expected result:** `INVALID_DAYS`, because the loan period is checked before the active-loan status.
- **Observed result:** `INVALID_DAYS`.
- **Final state:** Book 7 remains on loan for 30 days (`LoanDays = 30`).

## Sources and AI Acknowledgement

The assignment brief and the supplied starter project were used as the primary sources.

I used ChatGPT to help understand the requirements, implement the catalog operations, write the demonstration code and prepare additional checks. I reviewed the code and verified the results using `go test ./...` and `go run .`.
