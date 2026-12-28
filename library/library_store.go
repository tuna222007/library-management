package library

import (
	"fmt"
	"learning/exercise5/models"
	"strings"
	"time"
)

type Library struct {
	books        map[string]models.Book
	borrowers    map[string]models.Borrower
	transactions map[string]models.Transaction
}

// constructor
func NewLib() *Library {
	return &Library{
		books:        make(map[string]models.Book),
		borrowers:    make(map[string]models.Borrower),
		transactions: make(map[string]models.Transaction),
	}
}

func (lib *Library) AddBookStore(id, title, author string) error {
	// actually we not need to check duplicate because uuid never duplicate
	if _, exist := lib.books[id]; exist {
		return fmt.Errorf("book ID %s already exist", id)
	}
	lib.books[id] = models.Book{
		ID:     id,
		Title:  title,
		Author: author,
	}
	return nil
}

//	func (lib Library) ListBooksStore() map[string]models.Book {
//		return lib.book
//	}

// put map into slice for easier to use in the future (sort, insert,...)
func (lib *Library) ListBooksStore() []models.Book {
	books := make([]models.Book, 0, len(lib.books))
	for _, book := range lib.books {
		books = append(books, book)
	}
	return books
}
func (lib *Library) AddBorrowerStore(id, name, email string) error {
	lib.borrowers[id] = models.Borrower{
		ID:    id,
		Name:  name,
		Email: email,
	}
	return nil
}
func (lib *Library) ListBorrowerStore() []models.Borrower {
	borrowers := make([]models.Borrower, 0, len(lib.borrowers))
	for _, borrower := range lib.borrowers {
		borrowers = append(borrowers, borrower)
	}
	return borrowers
}
func (lib *Library) AddTransactionStore(id, bookId, borrowId string) error {
	book, exist := lib.books[bookId]
	if !exist {
		return fmt.Errorf("book with id %s not exist\n", bookId)
	}

	if book.Status {
		return fmt.Errorf("book with title \"%s\" already being borrowed\n", book.Title)
	}

	if _, borrowerExist := lib.borrowers[borrowId]; !borrowerExist {
		return fmt.Errorf("borrower with id %s is not exist\n", borrowId)
	}
	book.Status = true
	lib.books[bookId] = book
	lib.transactions[id] = models.Transaction{
		ID:         id,
		BookID:     bookId,
		BorrowID:   borrowId,
		BorrowDate: time.Now(),
	}
	return nil
}
func (lib *Library) ListBorrowHistoryByBorrowerStore(borrowerId string) []models.Transaction {
	if _, borrowerExist := lib.borrowers[borrowerId]; !borrowerExist {
		return nil
	}
	var history []models.Transaction
	for _, trans := range lib.transactions {
		if trans.BorrowID == borrowerId {
			history = append(history, trans)
		}
	}
	return history
}
func (lib *Library) GetBookTitleStore(bookid string) string {
	book := lib.books[bookid]
	return book.Title
}
func (lib *Library) ReturnBookStore(transID string) error {
	trans, exist := lib.transactions[transID]
	if !exist {
		return fmt.Errorf("transID not exist\n")
	}
	if !trans.ReturnDate.IsZero() {
		return fmt.Errorf("book already return\n")
	}
	book, exist := lib.books[trans.BookID]
	// update status
	if !exist {
		return fmt.Errorf("book not exist\n")
	}
	book.Status = false
	lib.books[trans.BookID] = book
	// update returnDate
	trans.ReturnDate = time.Now()
	lib.transactions[transID] = trans
	return nil
}
func (lib *Library) SearchBookStore(query string) []models.Book {
	query = strings.ToLower(query)
	var result []models.Book
	for _, book := range lib.books {
		if strings.Contains(strings.ToLower(book.Title), query) || strings.Contains(strings.ToLower(book.Author), query) {
			result = append(result, book)
		}
	}
	return result
}
