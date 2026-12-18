package main

import (
	"fmt"

	"example.com/assignment1/catalog"
)

func describe(f catalog.Finder, id int) string {
	book, found := f.Lookup(id)

	if !found {
		return fmt.Sprintf("%d MISSING", id)
	}

	if book.LoanDays == 0 {
		return fmt.Sprintf("%d %s AVAILABLE", book.ID, book.Title)
	}

	return fmt.Sprintf("%d %s LOAN %d", book.ID, book.Title, book.LoanDays)
}

func printSummary(c *catalog.Catalog) {
	available := 0
	onLoan := 0

	for _, book := range c.Books() {
		if book.LoanDays == 0 {
			available++
		} else {
			onLoan++
		}
	}

	fmt.Printf("TOTAL %d AVAILABLE %d ON_LOAN %d\n",
		available+onLoan, available, onLoan)
}

func main() {
	c := &catalog.Catalog{}

	defer fmt.Println("CLOSED")
	defer printSummary(c)

	// Add books
	additions := []struct {
		id    int
		title string
	}{
		{42, "Dune"},
		{7, "Solaris"},
		{42, "Other"},
		{0, "Dune"},
	}

	for _, item := range additions {
		fmt.Println("ADD", item.id, c.Add(item.id, item.title))
	}

	// Borrow books
	requests := []struct {
		id   int
		days int
	}{
		{42, 14},
		{42, 7},
		{7, 0},
		{99, 10},
		{7, 30},
	}

	for _, request := range requests {
		result := c.Borrow(request.id, request.days)
		fmt.Println("BORROW", request.id, request.days, result)
	}

	// Return book
	fmt.Println("RETURN", 42, c.Return(42))

	// Display all books
	for _, book := range c.Books() {
		fmt.Println(describe(c, book.ID))
	}

	// Display missing book
	fmt.Println(describe(c, 99))
}
