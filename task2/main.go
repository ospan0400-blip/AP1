package main

import (
	"errors"
	"fmt"
)

type Book struct {
	ID        int
	Title     string
	Available bool
}

type NotFoundError struct {
	ID int
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("Book %d not found", e.ID)
}

type ValidationError struct {
	Field   string
	Problem string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("Invalid %s: %s", e.Field, e.Problem)
}

var ErrUnavailable = errors.New("Book is not available")

var catalog = []Book{
	{ID: 1, Title: "Lets go", Available: true},
	{ID: 2, Title: "Clean code", Available: false},
}

func FindBook(id int) (*Book, error) {
	for i := 0; i < len(catalog); i++ {
		if catalog[i].ID == id {
			return &catalog[i], nil
		}
	}
	return nil, &NotFoundError{ID: id}
}

func BorrowBook(id int, member string) error {
	if member == "" {
		return ValidationError{Field: "Member", Problem: "must not be empty"}
	}

	book, err := FindBook(id)
	if err != nil {
		return fmt.Errorf("Borrow book %d: %w", id, err)
	}

	if !book.Available {
		return fmt.Errorf("Borrow book %d: %w", id, ErrUnavailable)
	}

	book.Available = false
	return nil
}

func Status(err error) (int, string) {
	if err == nil {
		return 200, "200 OK"
	}

	var nf *NotFoundError

	if errors.As(err, &nf) {
		return 404, fmt.Sprintf("404 Not Found: %v", err)
	}
	var ve ValidationError

	if errors.As(err, &ve) {
		return 400, fmt.Sprintf("400 Bad Request: %v", err)
	}
	if errors.Is(err, ErrUnavailable) {
		return 409, fmt.Sprintf("409 Conflict: %v", err)
	}

	return 500, fmt.Sprintf("500 Internal Server Error: %v", err)
}

func checkWrong(ok bool) error {
	var e *NotFoundError

	if !ok {
		e = &NotFoundError{ID: 0}
	}
	return e
}

func checkRight(ok bool) error {
	if !ok {
		return &NotFoundError{ID: 0}
	}

	return nil
}

func runBorrow(id int, member string) {
	err := BorrowBook(id, member)

	_, msg := Status(err)
	fmt.Printf("borrow(%d, %q): %s\n", id, member, msg)
}

func main() {
	runBorrow(1, "Aruzhan")
	runBorrow(1, "Dias")
	runBorrow(999, "dsadkas")
	runBorrow(42, "Dias")
	runBorrow(2, " ")

	unknownErr := errors.New("database timeout")
	_, unknownMsg := Status(unknownErr)
	fmt.Printf("unknown error: %s\n", unknownMsg)

	fmt.Printf("checkWrong(true) == nil: %v\n", checkWrong(true) == nil)
	fmt.Printf("checkRight(true) == nil: %v\n", checkRight(true) == nil)
}
