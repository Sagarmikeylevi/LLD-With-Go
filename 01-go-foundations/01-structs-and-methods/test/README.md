# Topic 01 Test: Structs & Methods

## Part A — Theory Questions (5 marks)

**Q1.** What happens if you call a pointer receiver method on a `nil` pointer? Does it compile? Does it run?

**Q2.** What's the output?
```go
type Counter struct {
    count int
}

func (c Counter) Increment() {
    c.count++
}

func main() {
    c := Counter{count: 5}
    c.Increment()
    c.Increment()
    c.Increment()
    fmt.Println(c.count)
}
```

**Q3.** Why does Go convention prefer `NewXxx` functions over exporting all fields and letting callers build structs directly?

**Q4.** You have a struct stored in a `map[string]Book` (value map). You retrieve it and modify a field. Will the map reflect the change? Why or why not?

**Q5.** When should you use a value receiver instead of a pointer receiver?

## Part B — Coding Task (3 marks)

Build a **Wallet**:

- Struct with `ownerName` and `balance` (both unexported)
- Constructor `NewWallet(owner string, initialBalance float64)` that returns an error if balance is negative
- `Deposit(amount float64) error`
- `Withdraw(amount float64) error` — fails if insufficient balance
- `Balance() float64` — getter
- `String() string` — implements `fmt.Stringer`, returns something like `"Sagar's wallet: ₹1500.00"`

**Pass mark: 6/8**

Solution: [test/wallet/](wallet/)
