# Topic 07: Testing

## What it is

Go has a **built-in testing framework** — no third-party libraries required. The `testing` package, the `go test` command, and a naming convention (`_test.go` files) give you everything you need to write unit tests, benchmarks, and examples. Testing in Go is deliberately simple: there's no `assert`, no `setUp`/`tearDown` classes, no test runner to configure. You write a function, call your code, and check the result with plain `if` statements.

## When to use it

Every piece of code you write in this repo. In LLD problems, tests prove that your design actually works — that the parking lot rejects invalid vehicles, that the vending machine state transitions are correct, that the pricing strategy calculates the right amount. Tests are also your **refactoring safety net**: when you change an internal implementation, tests tell you if you broke the contract.

## The Go way

### Test file naming

Test files live alongside the code they test, with a `_test.go` suffix:

```text
slot/
    slot.go          // package slot — production code
    slot_test.go     // package slot — tests for slot.go
```

The `_test.go` suffix is special — the Go toolchain excludes these files from production builds. They only compile and run when you execute `go test`.

### Test function signature

Every test function must:
1. Live in a `_test.go` file
2. Start with `Test` followed by an uppercase letter
3. Accept exactly one parameter: `*testing.T`

```go
func TestDeposit(t *testing.T) {
    acc := NewAccount("A001")
    acc.Deposit(500)

    if acc.Balance() != 500 {
        t.Errorf("expected balance 500, got %f", acc.Balance())
    }
}
```

There is no magic. You call your code, check the result, report failures with `t.Errorf` (continues running) or `t.Fatalf` (stops the test immediately).

### `t.Errorf` vs `t.Fatalf`

| Method | Behavior | Use when |
|---|---|---|
| `t.Errorf(format, args...)` | Logs failure, **continues** the test | You want to see all failures at once |
| `t.Fatalf(format, args...)` | Logs failure, **stops** the test | Continuing would panic or produce meaningless results |
| `t.Error(args...)` | Like `Errorf` without formatting | Simple message |
| `t.Fatal(args...)` | Like `Fatalf` without formatting | Simple message, must stop |

**Rule of thumb:** Use `t.Fatalf` when a `nil` check or setup step fails (everything after would be pointless). Use `t.Errorf` for value assertions where you want to collect multiple failures.

```go
func TestNewBooking(t *testing.T) {
    booking, err := NewBooking(guest, room, checkIn, checkOut)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)  // stop — can't test a nil booking
    }

    if booking.TotalPrice() != 300 {
        t.Errorf("expected total 300, got %f", booking.TotalPrice())  // continue
    }
    if booking.Guest() != guest {
        t.Errorf("expected guest %v, got %v", guest, booking.Guest())  // continue
    }
}
```

### Running tests

```bash
# Run all tests in the current package
go test

# Run all tests in the current package with verbose output
go test -v

# Run all tests in the entire module (recursive)
go test ./...

# Run a specific test by name (regex match)
go test -run TestDeposit

# Run tests with coverage
go test -cover

# Generate a coverage profile and view in browser
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Table-driven tests — the Go idiom

This is the most important pattern in Go testing. Instead of writing separate functions for each case, you define a slice of test cases and loop over them:

```go
func TestIsValidRoomType(t *testing.T) {
    tests := []struct {
        name     string
        rt       RoomType
        expected bool
    }{
        {"valid standard", Standard, true},
        {"valid deluxe", Deluxe, true},
        {"valid suite", Suite, true},
        {"invalid unknown", Unknown, false},
        {"invalid out of range", RoomType(99), false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := tt.rt.IsValid()
            if got != tt.expected {
                t.Errorf("RoomType(%d).IsValid() = %v, want %v", tt.rt, got, tt.expected)
            }
        })
    }
}
```

**Why table-driven tests matter:**
- Adding a new case is one line, not a whole new function
- `t.Run` gives each case a **name** — when one fails, you see exactly which one
- Forces you to think about edge cases systematically
- The pattern is universal across the Go ecosystem — every Go developer reads it instantly

### `t.Run` — subtests

`t.Run(name, func)` creates a **subtest**. Each subtest:
- Has its own name (shown in output)
- Can be run individually with `-run TestParent/subtest_name`
- Has its own `t` — calling `t.Fatalf` inside a subtest only stops that subtest, not the parent

```bash
# Run only the "valid standard" subtest
go test -run TestIsValidRoomType/valid_standard
```

Spaces in subtest names are replaced with underscores in the `-run` flag.

### `t.Helper()` — clean failure messages

When you write a helper function that calls `t.Errorf`, the failure message shows the line number **inside the helper**, not where you called it. `t.Helper()` fixes this:

```go
func assertBalance(t *testing.T, acc *Account, expected float64) {
    t.Helper()  // marks this function as a helper
    if acc.Balance() != expected {
        t.Errorf("expected balance %f, got %f", expected, acc.Balance())
        // Without t.Helper(): error points to this line
        // With t.Helper(): error points to where assertBalance was called
    }
}

func TestMultipleDeposits(t *testing.T) {
    acc := NewAccount("A001")
    acc.Deposit(100)
    assertBalance(t, acc, 100)  // failure will point HERE
    acc.Deposit(200)
    assertBalance(t, acc, 300)
}
```

### `t.Cleanup` — teardown

`t.Cleanup` registers a function that runs after the test (or subtest) finishes, regardless of pass or fail. Multiple cleanup functions run in LIFO (last registered, first run) order:

```go
func TestWithTempFile(t *testing.T) {
    f, err := os.CreateTemp("", "test-*")
    if err != nil {
        t.Fatalf("creating temp file: %v", err)
    }
    t.Cleanup(func() {
        os.Remove(f.Name())  // guaranteed to run
    })

    // use f in tests...
}
```

### Testing errors

In Go, you test the **error itself**, not just whether it's nil. Since you control your error types (topic 04), you can assert on the exact error:

```go
func TestBookRoom_NoAvailableRoom(t *testing.T) {
    hotel := NewHotel("Test Hotel")
    guest := NewGuest("G1", "Alice", "alice@test.com")

    _, err := hotel.BookRoom(guest, Suite, checkIn, checkOut)
    if err == nil {
        t.Fatal("expected error when no rooms available, got nil")
    }

    // Check error message (simple approach)
    expected := "no available room"
    if !strings.Contains(err.Error(), expected) {
        t.Errorf("error should contain %q, got %q", expected, err.Error())
    }
}
```

For sentinel errors, use `errors.Is`:

```go
if !errors.Is(err, ErrNoAvailableRoom) {
    t.Errorf("expected ErrNoAvailableRoom, got %v", err)
}
```

For typed errors, use `errors.As`:

```go
var bookErr *BookingError
if !errors.As(err, &bookErr) {
    t.Errorf("expected *BookingError, got %T", err)
}
```

### Test organization — one test file per source file

Keep it simple:

```text
account/
    account.go         → account_test.go
    transaction.go     → transaction_test.go
```

### Same package vs `_test` package

You have two choices for the package declaration in test files:

```go
// Option 1: Same package — can access unexported identifiers
package account

// Option 2: External test package — can only access exported identifiers
package account_test
```

| Approach | Access | Use when |
|---|---|---|
| Same package (`package account`) | Exported + unexported | Testing internal logic, helper functions |
| External (`package account_test`) | Exported only | Testing the public API as an outsider would |

**For LLD:** Start with same-package tests. They let you verify internal state directly. Use external tests when you want to prove that your public API is sufficient — if you can't test a behavior from outside, you might need to export something.

### `TestMain` — setup and teardown for all tests in a package

If you need to run setup **once** before all tests in a package (like creating a shared resource), use `TestMain`:

```go
func TestMain(m *testing.M) {
    // Setup: runs before all tests
    db := setupTestDB()

    // Run all tests
    code := m.Run()

    // Teardown: runs after all tests
    db.Close()

    os.Exit(code)
}
```

`TestMain` is a special function — there can be only one per package, and it replaces the default test runner. You **must** call `m.Run()` and `os.Exit()`.

### What makes a good test

| Do | Don't |
|---|---|
| Test **behavior**, not implementation | Test private field values directly |
| One logical assertion per test/subtest | Cram everything into one giant test |
| Name tests after the scenario | Name tests `Test1`, `Test2` |
| Test the happy path AND edge cases | Only test the happy path |
| Use table-driven tests for similar cases | Copy-paste tests with slight variations |
| Keep tests independent (no shared state) | Let tests depend on each other's side effects |
| Test error messages/types | Just check `err != nil` |

### Naming convention for test functions

```go
// Pattern: Test<Function>_<Scenario>
func TestDeposit_PositiveAmount(t *testing.T) { }
func TestDeposit_ZeroAmount(t *testing.T) { }
func TestDeposit_NegativeAmount(t *testing.T) { }
func TestBookRoom_NoAvailableRoom(t *testing.T) { }
func TestBookRoom_InvalidDates(t *testing.T) { }
func TestCancelBooking_NonExistentID(t *testing.T) { }
```

This naming makes `go test -v` output read like a specification.

## Testing in LLD — why it matters

In LLD interviews you won't write tests, but in this repo **every design gets tested**. Here's why:

1. **Tests validate your domain rules.** If `VendingMachine.SelectItem()` should fail when there's no money inserted, a test proves it.

2. **Tests catch regressions when you refactor.** When you swap a pricing strategy from flat-rate to hourly, tests ensure existing behavior doesn't break.

3. **Tests expose design problems.** If a class is hard to test, it probably has too many responsibilities or tight coupling. Testing pushes you toward better design — small interfaces, dependency injection, clear boundaries.

4. **Table-driven tests map perfectly to LLD scenarios.** A `PricingStrategy` test with cases for different vehicle types, durations, and edge cases is essentially a requirements table.

## Key takeaways

| Concept | Why it matters |
|---|---|
| `_test.go` files | Excluded from production builds automatically |
| `t.Errorf` / `t.Fatalf` | Report failures — no assertions needed |
| Table-driven tests | The Go idiom — one struct, many cases |
| `t.Run` subtests | Named, isolated, individually runnable |
| `t.Helper()` | Clean error messages from test helpers |
| Same package vs `_test` package | Internal vs external testing perspective |
| Test behavior, not implementation | Tests should survive refactors |

## Exercises

Write the code yourself, then paste it back for review.

**Exercise 1 — Calculator with table-driven tests:**

Build a simple `Calculator` struct with methods: `Add(a, b float64) float64`, `Subtract(a, b float64) float64`, `Multiply(a, b float64) float64`, `Divide(a, b float64) (float64, error)` — `Divide` returns an error for division by zero.

Write table-driven tests for **each** method. For `Divide`, include both success cases and the error case. Use `t.Run` for each subtest. Use `t.Fatalf` appropriately when checking errors.

**Exercise 2 — Test the Hotel booking system from topic 06:**

Take your hotel booking system code from the previous topic and write comprehensive tests:

- `TestNewRoom` — valid room, invalid room type, non-positive price
- `TestNewGuest` — valid guest, empty name
- `TestNewBooking` — valid booking (check totalPrice calculation for different night counts), unavailable room, check-out before check-in
- `TestHotel_BookRoom` — successful booking, no rooms of requested type, all rooms occupied
- `TestHotel_CancelBooking` — successful cancel (room becomes available again), non-existent booking ID
- Use table-driven tests where it makes sense (hint: `TestNewRoom` is a great candidate)

This exercise ties together everything from Go foundations: structs, methods, interfaces, errors, enums, visibility, and now testing.
