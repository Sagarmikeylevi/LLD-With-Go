# Dependency Inversion Principle (DIP)

## What it is

**High-level modules should not depend on low-level modules. Both should depend on abstractions.**

And the second half: **Abstractions should not depend on details. Details should depend on abstractions.**

In plain terms: your business logic should never import or mention a specific database, a specific API client, or a specific file format. Instead, it should talk to an interface — and the concrete implementation gets plugged in from the outside.

---

## The distinction that matters

DIP is not "use interfaces everywhere." It's **"the important code should own the abstraction, and the unimportant code should conform to it."** The direction of dependency matters. Business rules define what they need; infrastructure adapts to serve them.

---

## The problem DIP solves

You're building an order processing system. The `OrderService` needs to save orders and send confirmation emails:

```go
type OrderService struct {
    db    *PostgresDB
    mailer *SMTPMailer
}

func (s *OrderService) PlaceOrder(order Order) error {
    if err := s.db.Insert("orders", order); err != nil {
        return err
    }
    s.mailer.Send(order.Email, "Order Confirmed", "Your order was placed.")
    return nil
}
```

This looks simple, but the dependency arrows point the wrong way:

```
OrderService (high-level business logic)
    │
    ├──▶ PostgresDB   (low-level infrastructure detail)
    └──▶ SMTPMailer    (low-level infrastructure detail)
```

**What breaks:**

- **Testing**: You can't test `PlaceOrder` without a running Postgres database and an SMTP server. Unit tests become integration tests.
- **Swapping**: Migrating from Postgres to MySQL means editing `OrderService`. Switching from SMTP to SendGrid means editing `OrderService`. The business logic changes because infrastructure changed.
- **Reuse**: You can't use `OrderService` in a different context (say, a CLI tool that uses SQLite and logs emails to a file) without rewriting it.
- **Compile-time coupling**: `OrderService` imports the `postgres` and `smtp` packages. Changes in those packages force `OrderService` to recompile, even if the business logic didn't change.

The high-level module (`OrderService`) is a prisoner of the low-level modules (`PostgresDB`, `SMTPMailer`).

---

## What DIP looks like in Go

Flip the dependency arrows. Make `OrderService` depend on abstractions that *it* defines:

```go
// These interfaces live near OrderService, not near the implementations
type OrderRepository interface {
    Save(order Order) error
}

type OrderNotifier interface {
    Notify(to string, subject string, body string) error
}

type OrderService struct {
    repo     OrderRepository
    notifier OrderNotifier
}

func (s *OrderService) PlaceOrder(order Order) error {
    if err := s.repo.Save(order); err != nil {
        return err
    }
    return s.notifier.Notify(order.Email, "Order Confirmed", "Your order was placed.")
}
```

Now the concrete implementations conform to the interfaces:

```go
// postgres package
type PostgresRepo struct { db *sql.DB }

func (r *PostgresRepo) Save(order Order) error {
    _, err := r.db.Exec("INSERT INTO orders ...", order.ID, order.Total)
    return err
}

// email package
type SMTPNotifier struct { host string; port int }

func (n *SMTPNotifier) Notify(to, subject, body string) error {
    // send via SMTP
    return nil
}
```

The dependency arrows are now inverted:

```
OrderService (high-level)
    │
    ├──▶ OrderRepository  (abstraction — owned by OrderService's package)
    │         ▲
    │         │
    │    PostgresRepo (low-level, conforms to the abstraction)
    │
    └──▶ OrderNotifier    (abstraction — owned by OrderService's package)
              ▲
              │
         SMTPNotifier (low-level, conforms to the abstraction)
```

The high-level module defines what it needs. The low-level modules adapt to serve it. Neither knows about the other. The abstractions sit in the middle, owned by the business logic.

---

## Wiring it together: the main function

If the business logic doesn't know about Postgres and the Postgres adapter doesn't know about the business logic, who connects them? The **composition root** — typically `main()`:

```go
func main() {
    db, _ := sql.Open("postgres", "connection-string")
    repo := &postgres.PostgresRepo{DB: db}
    notifier := &email.SMTPNotifier{Host: "smtp.example.com", Port: 587}

    service := &order.OrderService{
        Repo:     repo,
        Notifier: notifier,
    }

    service.PlaceOrder(Order{Email: "user@example.com", Total: 99.99})
}
```

`main()` is the only place that knows about concrete types. It's the **dirty** part of the codebase — it imports everything and wires them together. Every other package stays clean, depending only on interfaces.

This is sometimes called **dependency injection** — passing dependencies in from the outside rather than creating them internally. DIP is the *principle* (depend on abstractions); dependency injection is the *technique* (pass the abstractions in).

---

## Constructor functions make wiring explicit

Rather than exporting struct fields, use constructor functions to make dependencies obvious:

```go
func NewOrderService(repo OrderRepository, notifier OrderNotifier) *OrderService {
    return &OrderService{
        repo:     repo,
        notifier: notifier,
    }
}
```

This makes it impossible to create an `OrderService` without providing its dependencies. If someone forgets to pass the notifier, the compiler catches it — not a nil pointer panic at runtime.

---

## How to identify DIP violations

| Question | If yes… |
|---|---|
| **Does your business logic import a database driver, HTTP client, or file system package?** | It's coupled to infrastructure. Introduce an interface owned by the business layer. |
| **Can you test the business logic without standing up external services?** | If no, the dependencies are concrete, not abstract. |
| **When you swap infrastructure (e.g., Postgres to DynamoDB), do business logic files change?** | The high-level module depends on the low-level module directly. Invert it. |
| **Does a struct create its own dependencies internally with `NewXxx()` calls?** | It controls its own wiring. Move creation to the caller and inject instead. |
| **Does a package import a package from a "lower" architectural layer?** | The dependency arrow points downward, but DIP says both should point toward abstractions. |

---

## Creating dependencies internally vs. injecting them

**Violation — creating internally:**

```go
type OrderService struct{}

func (s *OrderService) PlaceOrder(order Order) error {
    db := NewPostgresDB("connection-string")   // creates its own dependency
    mailer := NewSMTPMailer("smtp.example.com") // creates its own dependency

    db.Insert("orders", order)
    mailer.Send(order.Email, "Confirmed", "Done")
    return nil
}
```

`OrderService` decides which database and mailer to use. You can't change them without editing this code. You can't test without real infrastructure.

**Fixed — injecting from outside:**

```go
type OrderService struct {
    repo     OrderRepository
    notifier OrderNotifier
}

func NewOrderService(repo OrderRepository, notifier OrderNotifier) *OrderService {
    return &OrderService{repo: repo, notifier: notifier}
}
```

Now the caller decides. In production, it's Postgres and SMTP. In tests, it's mocks. In a CLI tool, it's SQLite and stdout. `OrderService` doesn't care — it just talks to the interface.

---

## Testing becomes trivial

With DIP, unit testing the business logic requires no infrastructure:

```go
// Test doubles
type MockRepo struct {
    saved []Order
}

func (m *MockRepo) Save(order Order) error {
    m.saved = append(m.saved, order)
    return nil
}

type MockNotifier struct {
    sent []string
}

func (m *MockNotifier) Notify(to, subject, body string) error {
    m.sent = append(m.sent, to)
    return nil
}

func TestPlaceOrder(t *testing.T) {
    repo := &MockRepo{}
    notifier := &MockNotifier{}
    service := NewOrderService(repo, notifier)

    order := Order{Email: "test@example.com", Total: 42.00}
    err := service.PlaceOrder(order)

    if err != nil {
        t.Fatal(err)
    }
    if len(repo.saved) != 1 {
        t.Errorf("expected 1 saved order, got %d", len(repo.saved))
    }
    if len(notifier.sent) != 1 || notifier.sent[0] != "test@example.com" {
        t.Errorf("expected notification to test@example.com")
    }
}
```

No database. No SMTP server. No network. Fast, reliable, focused tests.

---

## The layered architecture pattern

DIP naturally produces a layered architecture where dependencies flow inward:

```
┌─────────────────────────────────────────┐
│              main() / CLI / HTTP        │  ◄── Composition root
│         (wires everything together)     │      (knows all concrete types)
├─────────────────────────────────────────┤
│           Business Logic Layer          │  ◄── Defines interfaces
│    (OrderService, PaymentService, ...)  │      (depends on nothing concrete)
├─────────────────────────────────────────┤
│          Infrastructure Layer           │  ◄── Implements interfaces
│   (PostgresRepo, SMTPNotifier, ...)    │      (conforms to abstractions)
└─────────────────────────────────────────┘

Dependency direction:  main → business logic ← infrastructure
                       (both point toward the business logic)
```

The business logic is the stable core. Infrastructure adapts around it. `main()` is the glue.

---

## When DIP doesn't apply

| Situation | Why it's fine |
|---|---|
| **Simple scripts or small CLI tools** | If the entire program is 100 lines, adding interfaces for every dependency is overhead that buys nothing. |
| **Stable, unlikely-to-change dependencies** | If you're using `fmt.Println` or `math.Sqrt`, wrapping them in an interface is pointless — they'll never be swapped. |
| **Standard library types used as values** | Depending on `time.Time`, `net.URL`, or `errors` is fine — these are value types, not infrastructure services. |
| **Within the same package** | DIP is about boundaries between packages/layers. Within a single package, direct calls between private functions are normal. |

---

## Common mistakes

| Mistake | Why it's wrong | Fix |
|---|---|---|
| Defining interfaces in the infrastructure package | The low-level module owns the abstraction, so the high-level module still depends downward | Define interfaces in the package that *uses* them (the business logic layer) |
| Wrapping every dependency in an interface "just in case" | Premature abstraction adds complexity without benefit — especially for stable dependencies | Only abstract at boundaries where you have (or foresee) multiple implementations or need testability |
| Creating a single `Service` interface that mirrors the struct's entire method set | That's not abstraction, that's a 1:1 copy. Consumers are still coupled to the full surface. | Define small interfaces based on what each consumer needs |
| Using a DI framework/container in Go | Go doesn't need runtime DI containers. Constructor injection with explicit wiring in `main()` is simpler and type-safe. | Wire dependencies manually in `main()` using constructor functions |
| Passing interfaces *and* concrete types to the same function | Mixed abstraction levels defeat the purpose — you're still coupled to the concrete type | Accept only interfaces in function signatures; pass concrete types only at the composition root |
| Injecting dependencies but also having global package-level variables | The global state backdoor lets code bypass the injected abstractions | Eliminate global mutable state; pass everything through constructors |

---

## Key takeaways

| Concept | Definition |
|---|---|
| **Dependency Inversion** | High-level modules define the abstractions; low-level modules implement them. Both depend on the abstraction, not on each other. |
| **Dependency direction** | In a healthy architecture, dependencies point toward business logic (inward), not toward infrastructure (outward) |
| **Dependency Injection** | The technique of passing dependencies from the outside (via constructors or function parameters) rather than creating them internally |
| **Composition root** | The single place (usually `main()`) that knows about all concrete types and wires them together |
| **Interface ownership** | The consumer defines the interface, not the provider. The business logic layer owns the abstractions. |
| **Testability** | When business logic depends on interfaces, tests can substitute lightweight mocks — no real database or network needed |
| **Stable core** | Business rules should be the most stable part of the codebase. Infrastructure can change without touching them. |
| **Constructor functions** | `NewXxx(deps...)` makes required dependencies explicit and catches missing dependencies at compile time |

---

## Exercises

### Exercise 1 — User registration service

Build a user registration system with:

- `UserService` that handles registration logic (validate email format, check for duplicates, hash password, save user, send welcome email)
- The service must depend only on interfaces, never concrete types

Define interfaces for:
- `UserStore` — saves and finds users
- `PasswordHasher` — hashes and verifies passwords
- `WelcomeMailer` — sends welcome emails

Write at least two concrete implementations:
- `InMemoryUserStore` and a `MapUserStore` (both satisfy `UserStore`)
- `BcryptHasher` (satisfies `PasswordHasher`)
- `ConsoleMailer` that prints to stdout (satisfies `WelcomeMailer`)

Wire everything in a `main()` composition root.

- **Verify DIP**: swap `InMemoryUserStore` for `MapUserStore` without changing `UserService`
- **Verify testability**: write a test for `UserService.Register` using mock implementations — no real hashing, no real storage

### Exercise 2 — Logging pipeline

Build a logging system where:

- `AppLogger` is the high-level module that business code calls (`Info`, `Error`, `Warn`)
- Log output can go to different destinations: console, file, or an in-memory buffer

Define a `LogWriter` interface owned by the logger package. Implement:
- `ConsoleWriter` — prints to stdout
- `FileWriter` — appends to a file
- `BufferWriter` — stores log lines in a slice (useful for testing)

Add a `MultiWriter` that fans out to multiple `LogWriter`s.

- **Verify DIP**: `AppLogger` must not import the package that contains `ConsoleWriter` or `FileWriter`
- **Verify composability**: wire a `MultiWriter` with console + file in `main()`

### Exercise 3 — Payment processing

Design a payment system where `CheckoutService` processes payments:

- Accept a `PaymentGateway` interface (`Charge(amount float64, token string) (TransactionID, error)`)
- Accept a `ReceiptSender` interface (`SendReceipt(email string, txID TransactionID) error`)

Implement:
- `StripeGateway` and `MockGateway`
- `EmailReceiptSender` and `ConsoleReceiptSender`

Write `main()` that uses `StripeGateway` + `EmailReceiptSender` in production mode and `MockGateway` + `ConsoleReceiptSender` in test mode (based on an environment variable or flag).

- **Verify DIP**: `CheckoutService` must have zero imports from the `stripe`, `email`, or `console` packages
- **Verify testability**: write a test that simulates a failed charge and asserts no receipt is sent

### Exercise 4 — Configuration loader

Build a config system where `AppConfig` loads application settings:

- Define a `ConfigSource` interface (`Load() (map[string]string, error)`)
- Implement `EnvSource` (reads from environment variables), `FileSource` (reads from a JSON file), and `MapSource` (reads from a hardcoded map — for tests)

`AppConfig` should accept multiple `ConfigSource`s and merge them with priority (later sources override earlier ones).

- **Verify DIP**: `AppConfig` doesn't know whether config comes from a file, environment, or hardcoded map
- **Verify extensibility**: add a `RemoteSource` (simulated — returns hardcoded values) without touching `AppConfig`
