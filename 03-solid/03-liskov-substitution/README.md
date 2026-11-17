# Topic 03: Liskov Substitution Principle (LSP)

## What it is

LSP in one line: **don't lie about what you can do.**

If a type says "I implement this interface," it must *actually* do what that interface promises. Not partially. Not "sort of." Not "except in this one case." It must honestly, fully deliver on the contract.

In Go, an **interface** is a contract. Any struct that implements it is signing up for a job. LSP says: if you signed up for the job, do the job. If you can't, don't sign up.

The Go compiler checks that your struct has the right method signatures — the right "shape." But it can't check whether the behavior behind those methods is honest. A struct can implement an interface, compile successfully, and still be a liar at runtime. That's what LSP catches.

**The practical test**: if you swap one implementation for another and the caller breaks — even though the code compiles — that's an LSP violation.

## The problem: a real-world analogy

Imagine you're hiring a delivery driver. The job contract says:

> "You will pick up a package and deliver it to the given address."

You hire three drivers:
- **Driver A** — picks up the package, delivers it. Works perfectly.
- **Driver B** — picks up the package, delivers it via a different route. Also works perfectly. Different approach, same promise kept.
- **Driver C** — shows up, takes the package, throws it in the trash, and says "done."

Driver C signed the contract but didn't honor it. That's an LSP violation.

**You (the caller) shouldn't need to ask "wait, which driver did I hire?" before trusting the result.** If you have to check, the contract is broken.

## The problem in Go code

Here's the delivery analogy translated to Go:

```go
type Deliverer interface {
    Deliver(pkg string, address string) error
}
```

The behavioral promise: if `Deliver` returns `nil`, the package was delivered.

```go
// Honest implementation — delivers via courier
type CourierService struct{}

func (c *CourierService) Deliver(pkg string, address string) error {
    fmt.Printf("Courier delivering '%s' to %s\n", pkg, address)
    return nil // package was delivered — promise kept
}

// Honest implementation — delivers via drone
type DroneService struct{}

func (d *DroneService) Deliver(pkg string, address string) error {
    fmt.Printf("Drone delivering '%s' to %s\n", pkg, address)
    return nil // package was delivered — promise kept
}

// LIAR — says "done" but delivers nothing
type FakeService struct{}

func (f *FakeService) Deliver(pkg string, address string) error {
    return nil // returns success but never delivered anything
}
```

`FakeService` compiles. It satisfies the interface. But it lies — `Deliver` returns `nil` (success) without delivering. Any caller that trusts the result is now broken without knowing it.

## Why this matters practically

The whole point of interfaces is that **callers don't care which implementation they got.** That's what makes code flexible and extensible. LSP is what makes that trust possible.

```go
func ShipOrder(d Deliverer, pkg string, addr string) error {
    return d.Deliver(pkg, addr)
}
```

This function works with `CourierService`, `DroneService`, or any future service — **as long as they all honestly deliver.** You can add `BikeMessenger`, `MailService`, `TeleportService` — `ShipOrder` never changes.

But the moment one implementation lies, `ShipOrder` breaks for users of that implementation. And now you're writing ugly workarounds:

```go
func ShipOrder(d Deliverer, pkg string, addr string) error {
    // You should NEVER need to do this:
    if _, ok := d.(*FakeService); ok {
        return fmt.Errorf("can't use fake service")
    }
    return d.Deliver(pkg, addr)
}
```

That type check — `d.(*FakeService)` — is the smell. The moment you're checking what's behind the interface, the interface is meaningless. You've lost the whole benefit.

## A concrete example: Storage

```go
type Storage interface {
    Save(key string, value string) error
    Load(key string) (string, error)
}
```

The promise: `Save` stores the value. After a successful `Save`, calling `Load` with the same key returns that value.

```go
// Honest — actually stores things
type MemoryStorage struct {
    data map[string]string
}

func (m *MemoryStorage) Save(key string, value string) error {
    m.data[key] = value
    return nil
}

func (m *MemoryStorage) Load(key string) (string, error) {
    val, ok := m.data[key]
    if !ok {
        return "", fmt.Errorf("key not found: %s", key)
    }
    return val, nil
}
```

```go
// LIAR — calls itself "Storage" but refuses to store
type ReadOnlyStorage struct {
    data map[string]string
}

func (r *ReadOnlyStorage) Save(key string, value string) error {
    return fmt.Errorf("read-only: writes not allowed")
}

func (r *ReadOnlyStorage) Load(key string) (string, error) {
    val, ok := r.data[key]
    if !ok {
        return "", fmt.Errorf("key not found: %s", key)
    }
    return val, nil
}
```

`ReadOnlyStorage` satisfies the `Storage` interface — the compiler is happy. But it's lying. It says "I am a Storage" but it can't store. Any function that calls `Save` and trusts the contract is broken:

```go
func StoreUserPreference(s Storage, key string, value string) error {
    return s.Save(key, value) // works with MemoryStorage, always fails with ReadOnlyStorage
}
```

You can't swap `MemoryStorage` for `ReadOnlyStorage` without breaking the caller. That's the LSP violation.

## The three ways types lie

### 1. A method that always fails

The type implements a method but always returns an error, no matter what:

```go
func (r *ReadOnlyStorage) Save(key, value string) error {
    return fmt.Errorf("read-only: writes not allowed") // always fails
}
```

If you can't save, don't implement `Storage`. You're signing up for a job you can't do.

### 2. A method that does nothing

The type implements a method but silently does nothing:

```go
type NoOpCache struct{}

func (n *NoOpCache) Set(key, value string) error {
    return nil // says "success" but stored nothing
}

func (n *NoOpCache) Get(key string) (string, error) {
    return "", fmt.Errorf("not found") // of course — nothing was ever stored
}
```

`Set` returns `nil` (success), but `Get` can never find anything. The caller did `Set("user", "alice")` and got back "success." Then `Get("user")` returns "not found." The postcondition — "after a successful Set, Get returns the value" — is broken.

### 3. A method that demands extra requirements

The interface says "validate any non-empty string," but one implementation rejects strings under 10 characters:

```go
type Validator interface {
    Validate(input string) error
}
```

```go
// Honest — accepts any non-empty string as the interface promises
type EmailValidator struct{}

func (e *EmailValidator) Validate(input string) error {
    if input == "" {
        return fmt.Errorf("input cannot be empty")
    }
    if !strings.Contains(input, "@") {
        return fmt.Errorf("invalid email")
    }
    return nil
}

// LIAR — demands more than the interface promises
type StrictValidator struct{}

func (s *StrictValidator) Validate(input string) error {
    if len(input) < 10 {
        return fmt.Errorf("must be at least 10 characters") // surprise! new rule
    }
    return nil
}
```

The caller passes `"hey@go.co"` — 10 characters, has an "@", non-empty. `EmailValidator` says fine. `StrictValidator` says fine too (exactly 10 chars). But pass `"a@b.co"` (6 chars) — `EmailValidator` says fine, `StrictValidator` rejects it. The caller followed the interface's rules and still got rejected. That's the type demanding more than it's allowed to.

In formal terms: **preconditions can't be strengthened.** An implementation can't demand more from the caller than the interface promised.

And the reverse: **postconditions can't be weakened.** An implementation can't deliver less to the caller than the interface promised (like `NoOpCache` promising to store but storing nothing).

## The fix: don't fake it, split it

If a type can't honestly do everything an interface promises, **don't force it.** Make a smaller interface it *can* honestly satisfy.

The `ReadOnlyStorage` problem:

```go
// BAD — one big interface that ReadOnlyStorage can't fully satisfy
type Storage interface {
    Save(key, value string) error
    Load(key string) (string, error)
}
```

```go
// GOOD — split by capability
type Reader interface {
    Load(key string) (string, error)
}

type Writer interface {
    Save(key, value string) error
}

type ReadWriter interface {
    Reader
    Writer
}
```

Now:
- Functions that only read accept `Reader`
- Functions that read and write accept `ReadWriter`
- `ReadOnlyStorage` implements `Reader` (which it can honestly do) and never pretends to be a `Writer`

No lying. No faking. Every type only signs up for jobs it can actually do.

This is why Go encourages small interfaces. The smaller the interface, the easier it is for every implementation to honestly satisfy the full contract.

## How to spot LSP violations

**1. A method that panics or always returns an error**

If a method exists just to make the compiler happy but always fails at runtime, the type doesn't genuinely implement the interface.

```go
func (n *NullWriter) Write(data []byte) (int, error) {
    panic("NullWriter does not support writing") // if you can't write, don't be a Writer
}
```

**2. The caller checks the concrete type behind an interface**

```go
if _, ok := animal.(*Fish); ok {
    // skip the Walk() call because fish can't walk
}
```

If you need type assertions to decide how to use an interface, either the interface is wrong or some implementations don't belong in it.

**3. "This implementation is special" comments**

Comments like "Note: this implementation ignores the timeout parameter" or "this one doesn't actually persist anything" are red flags. If an implementation needs disclaimers, it doesn't satisfy the contract.

**4. `switch impl.(type)` inside a function that accepts an interface**

```go
func Feed(a Animal) {
    switch a.(type) {
    case *Dog:
        // dogs eat kibble
    case *Cat:
        // cats eat fish
    case *Fish:
        // fish eat flakes
    }
}
```

If you're switching on the concrete type, you've defeated the purpose of the interface. The function should call `a.Eat()` and trust that each animal knows how to eat.

## The classic example: Square and Rectangle

This is the textbook LSP problem. In geometry, a square "is a" rectangle. In code, it isn't — because their behaviors conflict.

A rectangle has independent width and height. You can change one without affecting the other.

```go
type Rectangle interface {
    SetWidth(w float64)
    SetHeight(h float64)
    Area() float64
}
```

A `RealRectangle` works fine — `SetWidth(5)` then `SetHeight(3)` gives area 15. Width and height are independent.

But a square must keep all sides equal. If `SetWidth(5)` also silently changes height to 5, the caller gets a surprise:

```go
func ResizeAndCalculate(r Rectangle) float64 {
    r.SetWidth(5)
    r.SetHeight(3)
    // Caller expects area = 5 * 3 = 15
    return r.Area()
}
```

With a true rectangle, you get 15. With a square, `SetHeight(3)` changed width to 3 too, so you get 9. Same code, different result, broken expectation.

**The fix**: don't model Square as a subtype of Rectangle. Give them a simpler, shared interface that both can honestly implement:

```go
type Shape interface {
    Area() float64
}
```

Both `Rectangle` and `Square` can honestly report their area. No conflicting behaviors.

**The lesson**: "is-a" in the real world doesn't always mean "is-a" in code. Design by behavior, not by taxonomy.

## Testing for LSP: contract tests

The best way to prove LSP is a **shared contract test** — one test function that every implementation must pass:

```go
func RunStorageContractTest(t *testing.T, s Storage) {
    // Test 1: Save then Load returns the value
    err := s.Save("name", "alice")
    if err != nil {
        t.Fatalf("Save failed: %v", err)
    }
    val, err := s.Load("name")
    if err != nil {
        t.Fatalf("Load failed: %v", err)
    }
    if val != "alice" {
        t.Fatalf("expected alice, got %s", val)
    }

    // Test 2: Load a missing key returns an error
    _, err = s.Load("nonexistent")
    if err == nil {
        t.Fatal("expected error for missing key")
    }

    // Test 3: Save overwrites existing value
    s.Save("name", "bob")
    val, _ = s.Load("name")
    if val != "bob" {
        t.Fatalf("expected bob after overwrite, got %s", val)
    }
}
```

Now run it for every implementation:

```go
func TestMemoryStorage(t *testing.T) {
    RunStorageContractTest(t, &MemoryStorage{data: make(map[string]string)})
}

func TestFileStorage(t *testing.T) {
    RunStorageContractTest(t, NewFileStorage("/tmp/test"))
}
```

If an implementation can't pass the shared test, it's not a valid substitute. That's LSP enforced through testing.

## Common mistakes

| Mistake | Why it's wrong | Fix |
|---|---|---|
| No-op or panicking methods to satisfy an interface | The type compiles but lies about its capability — callers break at runtime | Don't implement the interface; use a narrower interface the type can genuinely satisfy |
| Forcing Square into a Rectangle interface | Feels logical ("square is a rectangle") but the behaviors conflict | Model based on behavior, not real-world taxonomy; use a simpler shared interface |
| Fat interfaces that not all types can fully satisfy | Some implementations can only do half the methods, leading to fake implementations | Split into smaller interfaces — each type implements only what it honestly can |
| Different error behavior across implementations | One returns `nil` on "not found," another returns an error — callers can't handle them uniformly | Agree on error conventions in the interface contract |
| Only testing the happy path | You never discover that one implementation behaves differently under edge cases | Write shared contract tests that all implementations must pass |
| Confusing LSP with "same output for same input" | Different implementations *should* produce different results (that's the point of having multiple implementations) — LSP is about honoring the same **contract** | Focus on behavioral promises (the method does what it says), not identical outputs |

## Key takeaways

| Concept | What it means |
|---|---|
| Don't lie about what you can do | If a type implements an interface, it must honestly fulfill every method's promise |
| Compiler checks shape, LSP checks behavior | Go ensures method signatures match; LSP ensures the behavior behind them is honest |
| Substitutability is the test | If swapping one implementation for another breaks the caller (even though it compiles), that's an LSP violation |
| Preconditions can't be strengthened | An implementation can't demand more from the caller than the interface promised |
| Postconditions can't be weakened | An implementation can't deliver less to the caller than the interface promised |
| No-op methods = lying | A method that does nothing or always fails is a fake — the type doesn't genuinely implement the interface |
| Don't fake it, split it | If a type can only do part of what an interface promises, split the interface so the type only signs up for what it can do |
| Contract tests prove LSP | A shared test that all implementations must pass is the most concrete way to verify substitutability |
| Design by behavior, not taxonomy | "Is-a" in the real world doesn't always mean "is-a" in code |

## Exercises

**Exercise 1 — Bird hierarchy with LSP:**

Build a system that models birds — but respect LSP:

- Define a `Bird` interface with `Name() string` and `Move() string` — `Move` returns a description of how the bird moves (e.g., "flies through the air", "swims in the water", "runs on the ground")
- Implement `Eagle` (`Move` returns "flies through the air"), `Penguin` (`Move` returns "swims in the water"), and `Ostrich` (`Move` returns "runs on the ground")
- Build a `BirdWatcher` struct with a method `Observe(birds []Bird)` that prints each bird's name and movement
- **Verify LSP**: all three birds work correctly with `BirdWatcher` without any type checks or special handling
- **Anti-pattern to show**: write a bad version with a `Flyer` interface that has `Fly() string`. Implement it for `Eagle`. Now try to make `Penguin` implement `Flyer` — show what goes wrong (panicking or returning "can't fly") and explain why this violates LSP
- **Fix**: show that the `Bird` + `Move` design avoids the problem entirely because every bird can honestly describe how it moves

**Exercise 2 — Storage interface with contract tests:**

Build a key-value storage system and prove LSP with shared tests:

- Define a `Store` interface: `Put(key string, value string) error` and `Get(key string) (string, error)`
- Contract: `Put` stores the value; a subsequent `Get` with the same key returns it. `Get` on a missing key returns an error. `Put` with an existing key overwrites the value
- Implement `MemoryStore` (backed by `map[string]string`) and `SliceStore` (backed by a slice of key-value pairs — less efficient but behaviorally identical)
- Write a shared contract test function: `func RunStoreContractTests(t *testing.T, store Store)` that tests the full contract — put-then-get, overwrite, missing key
- Call the shared test function for both implementations
- **Verify LSP**: both implementations pass the identical contract tests
- **Anti-pattern to show**: write a `CappedStore` that silently drops entries when it exceeds a capacity (i.e., `Put` returns `nil` but doesn't store). Show that it fails the contract test — proving it's not a valid substitute

**Exercise 3 — Notification system respecting LSP:**

Build a notification system where every channel genuinely sends:

- Define a `Notifier` interface: `Notify(recipient string, message string) error` and `Channel() string`
- Contract: `Notify` delivers the message to the recipient. Returns `nil` on success, an error only on delivery failure — not because the channel doesn't support notification
- Implement `EmailNotifier` (prints "Sending email to [recipient]: [message]"), `SMSNotifier` (prints "Sending SMS to [recipient]: [message]"), and `PushNotifier` (prints "Sending push to [recipient]: [message]")
- Build a `NotificationService` with method `SendAll(recipient string, message string, notifiers []Notifier) error`
- **Verify LSP**: pass any combination of notifiers to `SendAll` — they all work identically from the caller's perspective
- **Anti-pattern to show**: add a `DisabledNotifier` that implements `Notifier` but always returns an error "notifications disabled." Show why this violates LSP — the caller expects `Notify` to attempt delivery, not refuse on principle
- **Fix**: instead of a `DisabledNotifier` that pretends to be a notifier, handle the "disabled" concept at the configuration level — simply don't include disabled channels in the notifier slice

**Exercise 4 — Shape area with honest interfaces:**

Build a shape system that avoids the classic Square/Rectangle trap:

- Define a `Shape` interface with `Area() float64` and `Perimeter() float64`
- Implement `Rectangle` (has `Width`, `Height`), `Circle` (has `Radius`), and `Square` (has `Side`)
- `Square` is **not** a special case of `Rectangle` — it's its own type with its own fields
- Build an `AreaReport` struct with a method `PrintReport(shapes []Shape)` that prints each shape's area and perimeter
- **Verify LSP**: all three shapes work correctly in `PrintReport` without any type-specific logic
- Write contract tests: for any `Shape`, `Area()` must return a positive number (given positive dimensions), and `Perimeter()` must return a positive number
- **Discussion**: why would making `Square` embed `Rectangle` and override `SetWidth`/`SetHeight` be an LSP violation? Write a comment in your code explaining this in your own words
