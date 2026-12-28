package library

import (
	"fmt"
	"learning/exercise5/utils"
)

func AddBooks(lib *Library) error {
	id := utils.GenerateID()
	title := utils.ReadNoneEmptyStr("enter a book name: ")
	author := utils.ReadNoneEmptyStr("enter the author: ")
	// does not need to check cuz uuid never duplicate
	if err := lib.AddBookStore(id, title, author); err != nil {
		return err
	}
	fmt.Println("add successful")
	return nil
}
func BookList(lib *Library) error {
	books := lib.ListBooksStore()
	if len(books) == 0 {
		fmt.Println("book list empty")
	}
	for _, book := range books {
		fmt.Print(book.GetinfoBook())
	}
	return nil
}
func AddBorrower(lib *Library) error {
	id := utils.GenerateID()
	name := utils.ReadNoneEmptyStr("enter borrower name: ")
	email := utils.ReadNoneEmptyStr("enter borrower email: ")
	if err := lib.AddBorrowerStore(id, name, email); err != nil {
		return err
	}
	fmt.Println("add succesful")
	return nil
}
func BorrowerList(lib *Library) error {
	borrowers := lib.ListBorrowerStore()
	if len(borrowers) == 0 {
		fmt.Println("borrower list empty")
	}
	for _, borrower := range borrowers {
		fmt.Print(borrower.GetInfoBorrower())
	}
	return nil
}
func Borrow(lib *Library) error {
	transID := utils.GenerateID()
	bookId := utils.ReadNoneEmptyStr("enter book ID: ")
	borrowerId := utils.ReadNoneEmptyStr("enter borrower id: ")
	if err := lib.AddTransactionStore(transID, bookId, borrowerId); err != nil {
		return err
	}
	fmt.Println("add succesful")
	return nil
}
func BorrowHistory(lib *Library) error {
	borrowId := utils.ReadNoneEmptyStr("enter borrow id: ")
	transactions := lib.ListBorrowHistoryByBorrowerStore(borrowId)
	if len(transactions) == 0 {
		fmt.Println("no history\n")
		return nil
	}
	fmt.Println("---history---")
	for _, trans := range transactions {
		returnDate := "not return"
		if !trans.ReturnDate.IsZero() {
			returnDate = trans.ReturnDate.Format("2006-01-02")
		}
		fmt.Printf("transID: %s, book title: %s, borrow day: %s, return day: %s\n", trans.ID, lib.GetBookTitleStore(trans.BookID), trans.BorrowDate.Format("2006-01-02"), returnDate)
	}
	return nil
}
func Return(lib *Library) error {
	transId := utils.ReadNoneEmptyStr("enter id: ")
	if err := lib.ReturnBookStore(transId); err != nil {
		return err
	}
	fmt.Println("succesful")
	return nil
}
func Search(lib *Library) error {
	query := utils.ReadNoneEmptyStr("enter title or author to search: ")
	books := lib.SearchBookStore(query)
	if len(books) == 0 {
		fmt.Println("book not exist")
	}
	for _, book := range books {
		fmt.Print(book.GetinfoBook())
	}
	return nil
}
