package models

import (
	"fmt"
	"time"
)

type Book struct {
	ID     string
	Title  string
	Author string
	Status bool
}
type Borrower struct {
	ID    string
	Name  string
	Email string
}
type Transaction struct {
	ID         string
	BookID     string
	BorrowID   string
	BorrowDate time.Time
	ReturnDate time.Time
}

func (b Book) GetinfoBook() string {
	stat := "available"
	if b.Status {
		stat = "not available"
	}
	return fmt.Sprintf("ID: %s, title: %s, author: %s, status: %s\n", b.ID, b.Title, b.Author, stat)
}
func (b Borrower) GetInfoBorrower() string {
	return fmt.Sprintf("ID: %s, name: %s, email: %s\n", b.ID, b.Name, b.Email)
}
