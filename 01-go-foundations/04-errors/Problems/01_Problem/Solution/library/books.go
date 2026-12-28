package library

type Book struct {
	ID    string
	Name  string
	Price float64
}

var sampleBooks = []Book{
	{ID: "b-1", Name: "The Alchemist", Price: 299.00},
	{ID: "b-2", Name: "Atomic Habits", Price: 399.00},
	{ID: "b-3", Name: "Clean Code", Price: 649.00},
	{ID: "b-4", Name: "The Silent Patient", Price: 299.00},
	{ID: "b-5", Name: "Deep Work", Price: 349.00},
}
