# Topic 01: Structs & Methods

## What it is

Structs are Go's way of defining **entities** — the building blocks of any low-level design. Methods attach behavior to those entities. In LLD interviews, every entity you identify (User, Order, Vehicle, Slot) becomes a struct.

## Defining a struct

```go
type BankAccount struct {
    ID            string
    HolderName    string
    balance       float64  // unexported — only this package can touch it
}
```

- **Exported fields** (`ID`, `HolderName`) — accessible from other packages
- **Unexported fields** (`balance`) — private to the package, this is how Go does encapsulation

## Creating instances

```go
// Zero value — all fields get defaults (0, "", nil, false)
var acc BankAccount

// Struct literal
acc := BankAccount{
    ID:         "ACC-001",
    HolderName: "Sagar",
    balance:    1000.0,
}

// Pointer using &
acc := &BankAccount{ID: "ACC-002", HolderName: "Raj", balance: 500.0}
```

## Methods — value vs pointer receiver

This is the most important distinction for LLD:

```go
// Value receiver — gets a COPY of the struct
// Use for read-only operations
func (a BankAccount) Balance() float64 {
    return a.balance
}

// Pointer receiver — gets the actual struct, can modify it
// Use when the method changes state
func (a *BankAccount) Deposit(amount float64) {
    a.balance += amount
}

func (a *BankAccount) Withdraw(amount float64) error {
    if amount > a.balance {
        return fmt.Errorf("insufficient balance: have %.2f, want %.2f", a.balance, amount)
    }
    a.balance -= amount
    return nil
}
```

**Rule of thumb:**
- **Pointer receiver** (`*T`) — method modifies the struct, or the struct is large
- **Value receiver** (`T`) — method only reads, struct is small
- **Consistency** — if one method needs a pointer receiver, make them all pointer receivers

## Constructor functions

Go has no `new` keyword like Java. The convention is a `NewXxx` function:

```go
func NewBankAccount(id, name string, initialDeposit float64) (*BankAccount, error) {
    if initialDeposit < 0 {
        return nil, fmt.Errorf("initial deposit cannot be negative")
    }
    return &BankAccount{ID: id, HolderName: name, balance: initialDeposit}, nil
}
```

This is where you enforce invariants — e.g., reject negative initial deposits.

## Key takeaways for LLD

| Concept | Why it matters |
|---|---|
| Unexported fields | Forces access through methods — encapsulation |
| Pointer receivers | Entities have state that changes — use `*T` |
| Constructor functions | Enforce rules at creation time |
| Derive, don't duplicate | Use `IsAvailable()` over storing a redundant bool |
| Return errors, don't print | Domain logic should not know about stdout |
| camelCase naming | Go convention — not snake_case |
