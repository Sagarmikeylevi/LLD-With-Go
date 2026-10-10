# Topic 04 Test: Errors

## Part A — Theory Questions (5 marks)

**Q1.** What's wrong with this code? How do you fix it?
```go
err := doSomething()
if err == ErrNotFound {
    // handle not found
}
```

**Q2.** What's the difference between `%w` and `%v` in `fmt.Errorf`? When would you use `%v` over `%w`?

**Q3.** What's the output? Why?
```go
var ErrNotFound = errors.New("not found")

func findUser(id string) error {
    return fmt.Errorf("find user %s: %w", id, ErrNotFound)
}

func main() {
    err := findUser("U-42")
    fmt.Println(err)
    fmt.Println(errors.Is(err, ErrNotFound))
}
```

**Q4.** When should you use a sentinel error vs a custom error type? Give one concrete example of each.

**Q5.** What does `errors.As` do that `errors.Is` cannot? Why does `errors.As` take a `&pointer` as its second argument?

## Part B — Coding Task (3 marks)

Build a **Library Checkout** error system:

- Define sentinel errors: `ErrBookNotFound`, `ErrMemberNotFound`, `ErrAlreadyBorrowed`
- Define a custom error type `BorrowLimitError` with fields `MemberID string`, `CurrentBorrows int`, `MaxBorrows int` — implement `Error() string`
- Create a `Library` struct with a `Checkout(memberID, bookID string)` method that can return any of the above errors
- Write a `transfer` function that wraps errors from `Checkout` with context using `%w`
- In `main`, test all four error cases and handle each differently:
  - `errors.Is` for sentinels — print a distinct message for each
  - `errors.As` for `BorrowLimitError` — print how many more books the member can borrow
  - Catch unknown errors with a fallback

**Pass mark: 6/8**
