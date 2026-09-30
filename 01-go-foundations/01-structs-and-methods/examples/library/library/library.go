package library

import "fmt"

type Book struct {
	Title      string
	Author     string
	stockCount int
}

type Library struct {
	books map[string]*Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]*Book),
	}
}

func (l *Library) AddBook(title, author string, stockCount int) error {
	if stockCount < 0 {
		return fmt.Errorf("stock count cannot be negative")
	}

	_, err := l.getBookByName(title)
	if err == nil {
		return fmt.Errorf("this book is already existing in the library")
	}

	book := &Book{
		Title:      title,
		Author:     author,
		stockCount: stockCount,
	}

	l.books[book.Title] = book

	return nil
}

func (l *Library) DisplayAllBooks() {
	for _, book := range l.books {
		fmt.Printf(
			"Title: %s | Author: %s | Stock: %d\n",
			book.Title,
			book.Author,
			book.stockCount,
		)
	}
}

func (l *Library) UpdateBookStock(title string, newStockCount int) error {
	if newStockCount < 0 {
		return fmt.Errorf("stock count cannot be negative")
	}

	book, err := l.getBookByName(title)
	if err != nil {
		return err
	}

	book.stockCount = newStockCount

	return nil
}

func (l *Library) Borrow(title string) error {
	book, err := l.getBookByName(title)
	if err != nil {
		return err
	}

	if book.stockCount <= 0 {
		return fmt.Errorf("book is out of stock")
	}

	book.stockCount--

	return nil
}

func (l *Library) Return(title string) error {
	book, err := l.getBookByName(title)
	if err != nil {
		return err
	}

	book.stockCount++

	return nil
}

func (l *Library) getBookByName(title string) (*Book, error) {
	book, ok := l.books[title]
	if !ok {
		return nil, fmt.Errorf("book not found")
	}

	return book, nil
}
