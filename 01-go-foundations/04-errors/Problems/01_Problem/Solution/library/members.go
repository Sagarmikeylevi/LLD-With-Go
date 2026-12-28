package library

type Member struct {
	ID            string
	Name          string
	BorrowedBooks []Book
}

var sampleMembers = []Member{
	{ID: "m-1", Name: "sagar", BorrowedBooks: []Book{
		{ID: "b-1", Name: "The Alchemist", Price: 299.00},
		{ID: "b-2", Name: "Atomic Habits", Price: 399.00},
	}},
}
