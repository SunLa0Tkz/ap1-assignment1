package main

import (
	"errors"
	"fmt"
	"strings"
)

type Book struct {
	ID        int
	Title     string
	Available bool
}

var catalog = []Book{
	{ID: 1, Title: "The Go Programming Language", Available: true},
	{ID: 2, Title: "Learning Go", Available: false},
}

type NotFoundError struct{ ID int }

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("book %d not found", e.ID)
}

type ValidationError struct{ Field, Problem string }

func (e ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Problem)
}

var ErrUnavailable = errors.New("book is not available")

func FindBook(id int) (*Book, error) {
	for i := range catalog {
		if catalog[i].ID == id {
			return &catalog[i], nil
		}
	}
	return nil, &NotFoundError{ID: id}
}

func BorrowBook(id int, member string) error {
	if strings.TrimSpace(member) == "" {
		return ValidationError{Field: "member", Problem: "must not be empty"}
	}
	book, err := FindBook(id)
	if err != nil {
		return fmt.Errorf("borrow book %d: %w", id, err)
	}
	if !book.Available {
		return fmt.Errorf("borrow book %d: %w", id, ErrUnavailable)
	}
	book.Available = false
	return nil
}

func Status(err error) (int, string) {
	var notFound *NotFoundError
	var invalid ValidationError
	switch {
	case err == nil:
		return 200, "OK"
	case errors.As(err, &notFound):
		return 404, "Not Found"
	case errors.As(err, &invalid):
		return 400, "Bad Request"
	case errors.Is(err, ErrUnavailable):
		return 409, "Conflict"
	default:
		return 500, "Internal Server Error"
	}
}

// checkWrong(true) == nil is false because the interface still has
// a type inside (*NotFoundError), only the value is nil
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

func main() {
	showBorrow(1, "Aruzhan")
	showBorrow(1, "Dias")
	showBorrow(42, "Dias")
	showBorrow(2, "  ")

	code, text := Status(errors.New("database is down"))
	fmt.Printf("unknown error: %d %s\n", code, text)

	fmt.Println("checkWrong(true) == nil:", checkWrong(true) == nil)
	fmt.Println("checkRight(true) == nil:", checkRight(true) == nil)
}

func showBorrow(id int, member string) {
	err := BorrowBook(id, member)
	code, text := Status(err)
	fmt.Printf("borrow(%d, %q): %d %s", id, member, code, text)
	if err != nil {
		fmt.Printf(": %v", err)
	}
	fmt.Println()
}
