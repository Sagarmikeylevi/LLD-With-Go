# Topic 01: Encapsulation

## What it is

Encapsulation is the practice of **hiding internal state and requiring all interaction to happen through a controlled interface**. The object owns its data and decides what outsiders can see and do. Direct field access is replaced by methods that enforce the rules.

In classical OOP (Java, C#), encapsulation is built with `private` fields + `public` getters/setters + constructors. Go has none of those keywords, but it achieves the same thing — and often more cleanly — through two mechanisms:

1. **Exported vs unexported identifiers** — a name starting with an uppercase letter is exported (accessible from other packages). A lowercase name is unexported (package-private).
2. **Constructor functions** (`NewXxx`) that enforce invariants at creation time.

The syntax of exported/unexported is simple. The design discipline of *what to hide and why* is the real skill — and that's what this topic is about.

## When to use it

Always. Every struct you design in an LLD problem should start with this question: **"What can go wrong if someone sets this field directly?"** If the answer is anything other than "nothing," that field should be unexported.

Concrete scenarios where encapsulation prevents bugs:

- A `BankAccount` with a `balance` field — direct writes skip overdraft checks
- A `VendingMachine` with a `state` field — external code could set it to an invalid state
- A `Booking` with `checkIn` and `checkOut` — someone could set check-out before check-in
- A `ParkingSpot` with `isOccupied` and `vehicle` — these two must change together atomically

## The Go way

### Unexported fields, exported methods

This is the core pattern. Fields are lowercase (hidden), methods are uppercase (visible):

```go
// account.go — package account
type Account struct {
    id      string
    balance float64
    frozen  bool
}
```

Nobody outside `package account` can write `acc.balance = -1000`. They must go through methods that enforce the rules.

### Constructor functions enforce invariants at birth

Go has no constructors, but the `NewXxx` convention serves the same purpose. The constructor is the **only way** to create a valid instance:

```go
func NewAccount(id string, initialDeposit float64) (*Account, error) {
    if id == "" {
        return nil, errors.New("account ID cannot be empty")
    }
    if initialDeposit < 0 {
        return nil, errors.New("initial deposit cannot be negative")
    }
    return &Account{id: id, balance: initialDeposit}, nil
}
```

Because the fields are unexported, the only way to create an `Account` from outside the package is through `NewAccount`. A raw `account.Account{}` compiles but produces a zero-value struct — you control whether that zero value is valid or useless.

### Getters — no "Get" prefix

Go convention: the getter for a field `balance` is `Balance()`, not `GetBalance()`. The `Get` prefix is considered noise:

```go
func (a *Account) ID() string       { return a.id }
func (a *Account) Balance() float64  { return a.balance }
func (a *Account) IsFrozen() bool    { return a.frozen }
```

For booleans, the `Is` prefix is fine and reads naturally: `acc.IsFrozen()`.

### Setters — only when needed, with validation

Don't create a setter for every field. A setter exists only if:
1. The outside world legitimately needs to change that value, AND
2. There are rules to enforce when changing it

```go
func (a *Account) Deposit(amount float64) error {
    if a.frozen {
        return errors.New("account is frozen")
    }
    if amount <= 0 {
        return errors.New("deposit amount must be positive")
    }
    a.balance += amount
    return nil
}

func (a *Account) Withdraw(amount float64) error {
    if a.frozen {
        return errors.New("account is frozen")
    }
    if amount <= 0 {
        return errors.New("withdrawal amount must be positive")
    }
    if amount > a.balance {
        return errors.New("insufficient balance")
    }
    a.balance -= amount
    return nil
}
```

Notice: there is no `SetBalance()`. The balance changes only through `Deposit` and `Withdraw`, which enforce business rules. This is encapsulation doing its job — the method names describe *intent*, not *mechanism*.

### The zero-value question

Every Go type has a zero value (`""` for strings, `0` for numbers, `nil` for pointers/slices/maps, `false` for booleans). When you encapsulate, ask: **"Is the zero value of my struct valid or dangerous?"**

| Zero value is valid | Zero value is dangerous |
|---|---|
| `sync.Mutex{}` — ready to use | `Account{}` — no ID, zero balance might be unintended |
| `bytes.Buffer{}` — empty buffer, works fine | `Booking{}` — no guest, no room, no dates |

If the zero value is dangerous, your constructor is mandatory. If someone bypasses it with `Account{}`, they get an empty struct whose methods should either work safely or return clear errors.

### What NOT to encapsulate

Don't hide everything reflexively. Some structs are pure data — DTOs, configs, coordinates — with no invariants to protect:

```go
// No invariants — exported fields are fine
type Point struct {
    X, Y float64
}

type Config struct {
    Host    string
    Port    int
    Timeout time.Duration
}
```

If any combination of field values is valid, there's nothing to encapsulate. The rule: **hide what can break, expose what can't.**

### Encapsulation boundary = package

In Go, encapsulation happens at the **package level**, not the struct level. This means:

- All code in `package account` can access `Account`'s unexported fields
- There is no "private to this struct only" — if two structs are in the same package, they see each other's unexported fields

This is by design. It means your package should be **cohesive** — everything in it belongs together. If you find yourself wanting to hide a field from code in the same package, that code probably belongs in a different package.

### Encapsulation in LLD: a checklist

When designing a struct for an LLD problem, walk through this:

1. **List the fields.** What state does this entity hold?
2. **For each field, ask: "Can setting this to any arbitrary value break the system?"** If yes → unexported.
3. **Design a constructor** that validates all invariants and returns the struct in a known-good state.
4. **Add getters** only for fields the outside world needs to *read*.
5. **Add methods** (not setters) that describe *business operations* — `Deposit`, `BookRoom`, `Cancel` — not `SetBalance`, `SetStatus`.
6. **Test that the constructor rejects invalid inputs** and that methods maintain invariants.

## Common mistakes

| Mistake | Why it's wrong | Fix |
|---|---|---|
| Exporting all fields "for convenience" | Loses all control over state changes | Default to unexported, export only what's necessary |
| Writing `GetX()`/`SetX()` for every field | Mimics Java, not idiomatic Go; setters bypass invariants | Use `X()` for getters; replace setters with intent-named methods |
| Putting unrelated types in one package | They can access each other's internals | Split into focused packages |
| No constructor, relying on struct literals | No validation at creation time | Provide `NewXxx` constructor, unexport fields |
| Making the zero value crash | `nil` pointer panics, uninitialized maps | Either make zero value usable or document constructor requirement |

## Key takeaways

| Concept | Go mechanism |
|---|---|
| Private fields | Unexported (lowercase) struct fields |
| Public interface | Exported (uppercase) methods |
| Constructor | `NewXxx` function returning the struct |
| Getter convention | `Balance()` not `GetBalance()` |
| Setter alternative | Intent-named methods: `Deposit()`, `Withdraw()` |
| Encapsulation scope | Package level, not struct level |
| When NOT to hide | Pure data structs with no invariants |

## Exercises

**Exercise 1 — BankAccount:**

Create a `bankaccount` package with an encapsulated `Account` struct:

- Unexported fields: `id` (string), `holderName` (string), `balance` (float64), `frozen` (bool)
- Constructor: `NewAccount(id, holderName string, initialDeposit float64) (*Account, error)` — reject empty ID, empty name, negative deposit
- Getters: `ID()`, `HolderName()`, `Balance()`, `IsFrozen()`
- Methods: `Deposit(amount float64) error`, `Withdraw(amount float64) error`, `Freeze()`, `Unfreeze()`
- Business rules: can't deposit/withdraw on frozen accounts, can't withdraw more than balance, amounts must be positive
- Write table-driven tests proving all business rules work and invalid construction is rejected

**Exercise 2 — Inventory item:**

Create an `inventory` package with an encapsulated `Item` struct:

- Unexported fields: `sku` (string), `name` (string), `price` (float64), `quantity` (int)
- Constructor: `NewItem(sku, name string, price float64, quantity int) (*Item, error)` — validate all fields (no empty strings, price > 0, quantity >= 0)
- Getters for all fields
- Methods: `Restock(amount int) error`, `Sell(amount int) error`, `UpdatePrice(newPrice float64) error`
- Business rules: can't sell more than available, restock/sell amounts must be positive, price must be positive
- Write tests covering both valid operations and all error paths
