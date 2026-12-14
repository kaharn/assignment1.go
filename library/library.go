package library

import (
	"bufio"
	"fmt"
	"strings"
)

// Book represents a book in the library.
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// Library manages a collection of books keyed by their ID.
type Library struct {
	books map[string]Book
}

// NewLibrary creates and initializes a new Library.
func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

// AddBook adds a new book to the library. Returns an error if the ID already exists.
func (l *Library) AddBook(b Book) error {
	if b.ID == "" {
		return fmt.Errorf("book ID cannot be empty")
	}
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

// BorrowBook marks a book as borrowed. Returns an error if not found or already borrowed.
func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

// ReturnBook marks a borrowed book as returned. Returns an error if not found or not borrowed.
func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

// ListAvailableBooks returns a slice of all books that are not currently borrowed.
func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}

// RunMenu runs the interactive console menu for the Library exercise.
func RunMenu(scanner *bufio.Scanner) {
	lib := NewLibrary()

	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())

			fmt.Print("Title: ")
			if !scanner.Scan() {
				return
			}
			title := strings.TrimSpace(scanner.Text())

			fmt.Print("Author: ")
			if !scanner.Scan() {
				return
			}
			author := strings.TrimSpace(scanner.Text())

			err := lib.AddBook(Book{ID: id, Title: title, Author: author})
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())
			if err := lib.BorrowBook(id); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())
			if err := lib.ReturnBook(id); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			available := lib.ListAvailableBooks()
			if len(available) == 0 {
				fmt.Println("No available books.")
			} else {
				for _, b := range available {
					fmt.Printf("- [%s] %s by %s\n", b.ID, b.Title, b.Author)
				}
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option. Please try again.")
		}
	}
}
