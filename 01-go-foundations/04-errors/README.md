# Topic 04: Errors

## What it is

Go has no exceptions. No `try/catch`, no `throws` clause, no stack unwinding. Instead, errors are **values** — regular values returned from functions alongside the actual result. You check them explicitly, every time.

```go
file, err := os.Open("config.json")
if err != nil {
    // handle it — don't ignore it
}
```

This is Go's most deliberate design choice: errors are not special control flow. They are data you inspect, wrap, compare, and pass around like any other value.

## The `error` interface

The entire error system is built on one interface:

```go
type error interface {
    Error() string
}
```

That's it. Anything with an `Error() string` method is an error. This means you can create your own error types with extra context — which is exactly what you'll do in LLD.

## Creating errors

### Simple errors — `errors.New` and `fmt.Errorf`

```go
import "errors"

func Withdraw(amount float64) error {
    if amount <= 0 {
        return errors.New("amount must be positive")
    }
    return nil // nil means no error
}
```

When you need to include dynamic values:

```go
func Withdraw(balance, amount float64) error {
    if amount > balance {
        return fmt.Errorf("insufficient funds: need %.2f, have %.2f", amount, balance)
    }
    return nil
}
```

### Custom error types — this is where LLD lives

For real systems, string errors aren't enough. You need errors that carry structured data:

```go
type InsufficientFundsError struct {
    AccountID string
    Requested float64
    Available float64
}

func (e *InsufficientFundsError) Error() string {
    return fmt.Sprintf(
        "account %s: insufficient funds (requested %.2f, available %.2f)",
        e.AccountID, e.Requested, e.Available,
    )
}
```

Now callers can inspect the error programmatically — not just read a string:

```go
func (a *Account) Withdraw(amount float64) error {
    if amount > a.Balance {
        return &InsufficientFundsError{
            AccountID: a.ID,
            Requested: amount,
            Available: a.Balance,
        }
    }
    a.Balance -= amount
    return nil
}
```

Use a pointer receiver on `Error()` — this is the convention for custom error types.

## Checking errors — `errors.Is` and `errors.As`

### Sentinel errors — known, fixed error values

```go
var (
    ErrNotFound     = errors.New("not found")
    ErrUnauthorized = errors.New("unauthorized")
    ErrSlotFull     = errors.New("parking slot full")
)
```

Check them with `errors.Is`:

```go
err := repo.FindUser("U-99")
if errors.Is(err, ErrNotFound) {
    // create a new user instead
}
```

**Why `errors.Is` and not `==`?** Because errors can be wrapped (more on this below), and `errors.Is` unwraps the chain to find a match. `==` only checks the outermost error.

### Type checking — `errors.As`

When you need to extract data from a custom error type:

```go
var insuffErr *InsufficientFundsError
if errors.As(err, &insuffErr) {
    fmt.Printf("You need %.2f more\n", insuffErr.Requested - insuffErr.Available)
}
```

`errors.As` walks the error chain and fills your variable if it finds a matching type.

## Wrapping errors — adding context without losing the cause

This is the most important error technique for LLD. When an error passes through layers (repository → service → handler), each layer should add context:

```go
func (s *OrderService) PlaceOrder(userID string, items []Item) error {
    user, err := s.userRepo.Find(userID)
    if err != nil {
        return fmt.Errorf("place order: find user %s: %w", userID, err)
    }

    err = s.paymentService.Charge(user, total)
    if err != nil {
        return fmt.Errorf("place order: charge payment: %w", err)
    }

    return nil
}
```

The `%w` verb wraps the original error. Now the caller sees `"place order: find user U-42: not found"` but can still use `errors.Is(err, ErrNotFound)` to check the root cause.

### Wrap vs no-wrap

| Verb | What it does |
|---|---|
| `%w` | Wraps — original error is preserved, `errors.Is`/`errors.As` can find it |
| `%v` | Formats — original error becomes part of the string, but the chain is broken |

Use `%w` when callers need to inspect the underlying error. Use `%v` when you want to hide implementation details (e.g., at an API boundary).

## The error handling pattern

Go code follows one rhythm:

```go
result, err := doSomething()
if err != nil {
    return ..., fmt.Errorf("context: %w", err)
}
// happy path continues un-indented
```

The happy path is **not indented**. Error handling is the early return. This keeps the main logic at the left margin and easy to follow.

## Sentinel errors vs custom types — when to use which

| Use | When |
|---|---|
| Sentinel (`ErrNotFound`) | The error identity is enough — callers just need to know *what* happened |
| Custom type (`InsufficientFundsError`) | Callers need *data* about what happened — amounts, IDs, timestamps |
| `fmt.Errorf` with `%w` | Adding context while passing an error up the call stack |

## Implementing `Unwrap` for custom types

If your custom error wraps another error, implement `Unwrap()` so `errors.Is`/`errors.As` can traverse the chain:

```go
type ServiceError struct {
    Operation string
    Err       error // the wrapped error
}

func (e *ServiceError) Error() string {
    return fmt.Sprintf("%s: %s", e.Operation, e.Err)
}

func (e *ServiceError) Unwrap() error {
    return e.Err
}
```

Now:
```go
svcErr := &ServiceError{
    Operation: "create order",
    Err:       ErrNotFound,
}

errors.Is(svcErr, ErrNotFound) // true — Unwrap lets it see through
```

## Don't panic

`panic` exists in Go but is **not** for error handling. It's for truly unrecoverable situations — programmer bugs, impossible states. In LLD code:

- **Never** `panic` for expected errors (invalid input, not found, insufficient funds)
- **Rarely** `panic` even for unexpected errors — return an error instead
- `panic` only for invariant violations that mean the program is broken (e.g., a nil dependency that should have been injected)

## Errors in LLD — real patterns

### Domain errors as types

```go
// Each domain has its own error types
type SlotNotAvailableError struct {
    SlotType string
    Floor    int
}

type VehicleAlreadyParkedError struct {
    LicensePlate string
}

type InvalidTransitionError struct {
    From string
    To   string
}
```

### Error checking drives control flow

```go
func (m *VendingMachine) Dispense() error {
    err := m.state.Dispense()
    if errors.Is(err, ErrNoItemSelected) {
        return fmt.Errorf("dispense: %w", err)
    }
    var coinErr *InsufficientCoinsError
    if errors.As(err, &coinErr) {
        return fmt.Errorf("dispense: insert %d more coins: %w", coinErr.Remaining, err)
    }
    return nil
}
```

### Don't use errors for control flow you can avoid

```go
// Bad — using error to check existence
user, err := repo.Find(id)
if err != nil {
    // is this "not found" or "database down"?
}

// Better — separate the concepts
exists := repo.Exists(id)
if !exists {
    return ErrNotFound
}
```

Or use the comma-ok pattern where it makes sense:

```go
user, ok := users[id]
if !ok {
    return ErrNotFound
}
```

## Key takeaways for LLD

| Concept | Why it matters |
|---|---|
| Errors are values | You return them, check them, wrap them — no hidden control flow |
| Custom error types carry data | `InsufficientFundsError` tells you *how much* is missing, not just that it failed |
| `errors.Is` checks identity | Use for sentinel errors — works through wrapping |
| `errors.As` checks type | Use for custom error types — extracts the data |
| `%w` wraps, preserving the chain | Each layer adds context without hiding the root cause |
| Happy path stays un-indented | Error handling returns early, main logic flows at the left margin |
| Never panic for expected errors | Errors are normal — they're part of the API contract |

## Exercises

Try these — write the code yourself, then paste it back for review.

1. **Bank account errors:** Create custom error types for a bank account — `InsufficientFundsError`, `AccountNotFoundError`, `InvalidAmountError`. Write a `Transfer(from, to, amount)` function that returns wrapped errors with context. Use `errors.Is` and `errors.As` in `main()` to handle each case differently.

2. **Parking lot errors:** Define sentinel errors and custom error types for a parking lot — `ErrParkingFull`, `ErrAlreadyParked`, `SlotNotAvailableError` (with floor/slot type info). Write a `Park(vehicle)` function that wraps errors through a service layer. Demonstrate unwrapping to extract slot details.

3. **Error chain inspection:** Write a function that takes an `error` and prints the full chain — each layer of wrapping on a separate line. Use `errors.Unwrap()` in a loop. Test it with a 3-layer wrapped error like `handler → service → repository`.
