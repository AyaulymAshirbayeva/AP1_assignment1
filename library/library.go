package library

import (
	"bufio"
	"errors"
	"fmt"
	"strings"
)

// l1
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// l2
type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

// l3
func (l *Library) AddBook(b Book) error {
	_, exists := l.Books[b.ID]

	if exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.Books[b.ID] = b

	return nil
}

// l4
func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}

	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	book.IsBorrowed = true
	l.Books[id] = book

	return nil
}

// l5
func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	book.IsBorrowed = false
	l.Books[id] = book

	return nil
}

// l6
func (l *Library) ListAvailableBooks() []Book {
	var availableBooks []Book
	for _, book := range l.Books {
		if !book.IsBorrowed {
			availableBooks = append(availableBooks, book)
		}
	}
	return availableBooks
}

// l7
func RunMenu(scanner *bufio.Scanner) {
	lib := NewLibrary()
	for {

		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		choice := strings.TrimSpace(scanner.Text())

		switch choice {

		case "1":
			var book Book

			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			book.ID = strings.TrimSpace(scanner.Text())

			fmt.Print("Title: ")
			if !scanner.Scan() {
				return
			}
			book.Title = strings.TrimSpace(scanner.Text())

			fmt.Print("Author: ")
			if !scanner.Scan() {
				return
			}
			book.Author = strings.TrimSpace(scanner.Text())

			err := lib.AddBook(book)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}

			id := strings.TrimSpace(scanner.Text())
			err := lib.BorrowBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}

			id := strings.TrimSpace(scanner.Text())
			err := lib.ReturnBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			} else {
				fmt.Println("Available books:")
				for _, book := range books {
					fmt.Printf(
						"ID: %s | Title: %s | Author: %s\n",
						book.ID,
						book.Title,
						book.Author,
					)
				}
			}

		case "0":
			fmt.Println("Returning to main menu...")
			return

		default:
			fmt.Println("Invalid choice. Try again.")
		}
	}
}

var _ = errors.New
