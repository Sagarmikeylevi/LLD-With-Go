# Topic 06 Test: Packages and Visibility

## Part A — Theory Questions (5 marks)

**Q1.** What is the single rule that determines whether an identifier is exported or unexported in Go?

**Q2.** Why does this code fail to compile?
```go
package main

import "github.com/user/repo/wallet"

func main() {
    w := wallet.Wallet{balance: 100}
    fmt.Println(w.balance)
}
```

**Q3.** You have two packages: `order` imports `payment`, and `payment` imports `order`. The compiler rejects this. Name two ways to break this circular dependency.

**Q4.** What is wrong with this package and function name?
```go
package payment

func NewPayment(amount float64) *Payment { ... }
```

**Q5.** You have this struct in package `booking`:
```go
type Booking struct {
    ID         string
    guest      *Guest
    room       *Room
    totalPrice float64
}
```
A colleague in another package writes `b.totalPrice = 0` to "fix" a billing bug. The compiler rejects it. They then export the field (`TotalPrice`). Why is that the wrong fix, and what should they do instead?

**Q6.** When should you use the `internal/` package, and how does it differ from simply using unexported identifiers?

## Part B — Coding Task (3 marks)

Build a **Library system** with visibility enforcement:

- `Book` — unexported fields: `id`, `title`, `author`, `isBorrowed`. Constructor `NewBook(title, author string)` that rejects empty title/author. Exported getters. Unexported `markBorrowed()` / `markReturned()` that only the `Library` should call.
- `Member` — unexported fields: `id`, `name`, `borrowedBooks []*Book`. Constructor `NewMember(name string)`. A method `BorrowedCount() int`. Unexported `addBook(b *Book)` / `removeBook(bookID string)`.
- `Library` — unexported fields: `books`, `members`. Methods:
  - `AddBook(book *Book)`
  - `RegisterMember(member *Member)`
  - `BorrowBook(memberID, bookID string) error` — validates both exist, book is available, then calls the unexported helpers on Book and Member
  - `ReturnBook(memberID, bookID string) error` — reverse of borrow
- In `main()`, demonstrate: add books, register members, borrow, return, try to borrow an already-borrowed book

The point: `main` (outside the package) cannot call `markBorrowed()` or `addBook()` directly — all state changes are forced through `Library` methods.

**Pass mark: 6/8**
