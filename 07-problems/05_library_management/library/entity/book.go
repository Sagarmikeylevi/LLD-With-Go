package entity

type Book struct {
	ID            string
	LibraryID     string
	Title         string
	Author        string
	Stock         int
	BorrowedCount int
}
