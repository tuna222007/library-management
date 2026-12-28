package main

import (
	"fmt"
	"learning/exercise5/library"
	"learning/exercise5/utils"
)

func main() {
	// the id use in this is called uuid, get from the google repo: https://github.com/google/uuid
	lib := library.NewLib()
	for {
		utils.ClearScreen()
		fmt.Println("---LIBRARY MANAGEMENT---")
		fmt.Println("1. Adding books")
		fmt.Println("2. Show book list")
		fmt.Println("3. Add book borrower")
		fmt.Println("4. Show borrowers list")
		fmt.Println("5. Borrow books")
		fmt.Println("6. Borrowed books history")
		fmt.Println("7. Return books")
		fmt.Println("8. Searching for books")
		fmt.Println("9. Exit")
		choice := utils.ReadInt("command: ")
		utils.ClearScreen()
		switch choice {
		case 1:
			fmt.Println("---ADDING BOOKS")
			if err := library.AddBooks(lib); err != nil {
				fmt.Printf("error when adding: %v ", err)
			}

		case 2:
			fmt.Println("---BOOK LIST---")
			if err := library.BookList(lib); err != nil {
				fmt.Printf("error when show list: %v ", err)
			}
		case 3:
			fmt.Println("---ADD BOOK BORROWER---")
			if err := library.AddBorrower(lib); err != nil {
				fmt.Printf("error when adding: %v ", err)
			}
		case 4:
			fmt.Println("---BORROWER LIST---")
			if err := library.BorrowerList(lib); err != nil {
				fmt.Printf("error when show list: %v ", err)
			}
		case 5:
			fmt.Println("---BORROW BOOKS---")
			if err := library.Borrow(lib); err != nil {
				fmt.Printf("error when borrow: %v ", err)
			}
		case 6:
			fmt.Println("---BORROWED HISTORY")
			if err := library.BorrowHistory(lib); err != nil {
				fmt.Printf("error when show history: %v ", err)
			}
		case 7:
			fmt.Println("---RETURN BOOK---")
			if err := library.Return(lib); err != nil {
				fmt.Printf("error when return book: %v ", err)
			}
		case 8:
			fmt.Println("---SEARCHING FOR BOOKS---")
			if err := library.Search(lib); err != nil {
				fmt.Printf("error when searching: %v ", err)
			}
		case 9:
			fmt.Println("thank you for using")
			return
		default:
			fmt.Println("please enter the number in menu")
		}
		utils.ReadInput("press enter to continue...")
	}
}
