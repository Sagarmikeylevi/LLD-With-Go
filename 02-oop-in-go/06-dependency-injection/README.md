# Topic 06: Dependency Injection

## What it is

Dependency Injection (DI) means **a component receives the things it depends on from the outside, rather than creating them itself**. Instead of a struct internally constructing its collaborators, the caller provides them — typically through the constructor.

Without DI:

```go
type OrderService struct {
    db *PostgresDB  // creates its own dependency internally
}

func NewOrderService() *OrderService {
    return &OrderService{
        db: connectToPostgres("localhost:5432"), // hardcoded, hidden
    }
}
```

With DI:

```go
type OrderService struct {
    store OrderStore  // receives its dependency from outside
}

func NewOrderService(store OrderStore) *OrderService {
    return &OrderService{store: store}
}
```

The difference is who decides. Without DI, `OrderService` decides it needs Postgres. With DI, the caller decides — maybe it's Postgres in production, an in-memory map in tests, or a Redis cache in staging. `OrderService` doesn't know and doesn't care.

DI is not a framework. It's not a library. It's a **wiring pattern** — you pass dependencies in instead of letting structs go find or build them.

## When to use it

Use DI whenever a struct depends on something that could reasonably change, be swapped, or needs to be controlled in tests:

- **External services** — databases, caches, message queues, third-party APIs
- **Cross-cutting concerns** — logging, metrics, notification sending
- **Strategy/policy objects** — pricing strategies, validation rules, sorting algorithms
- **Anything you need to mock in tests** — if a struct creates its own HTTP client internally, you can't test it without hitting the network

Don't use DI for everything. A `Point` struct doesn't need its `X` and `Y` coordinates injected. Pure data and simple value types create their own state directly — there's nothing to swap. **DI is for behavioral dependencies, not data.**

## The Go way

### Constructor injection — the primary pattern

In Go, the overwhelmingly common DI pattern is **constructor injection**: dependencies are parameters to the `NewXxx` function. This is what idiomatic Go code looks like:

```go
type Notifier interface {
    Send(to, message string) error
}

type PaymentProcessor interface {
    Charge(amount float64) (string, error) // returns transaction ID
    Refund(txID string) error
}

type OrderService struct {
    payments PaymentProcessor
    notifier Notifier
}

func NewOrderService(p PaymentProcessor, n Notifier) *OrderService {
    return &OrderService{
        payments: p,
        notifier: n,
    }
}
```

The caller — typically `main()` or a setup function — constructs the concrete implementations and wires them together:

```go
func main() {
    stripeProcessor := stripe.NewProcessor(apiKey)
    emailNotifier := email.NewNotifier(smtpConfig)

    orderService := NewOrderService(stripeProcessor, emailNotifier)
    // ...
}
```

This is the entire DI pattern in Go. No annotations, no XML config, no magic. Just functions calling functions.

### Interfaces make DI possible

DI works best when dependencies are expressed as **interfaces** rather than concrete types. An interface in Go is a set of method signatures — any type with matching methods satisfies it implicitly, without an `implements` keyword:

```go
// The OrderService depends on this interface, not on StripeProcessor directly
type PaymentProcessor interface {
    Charge(amount float64) (string, error)
    Refund(txID string) error
}

// StripeProcessor satisfies PaymentProcessor automatically
type StripeProcessor struct { /* ... */ }
func (s *StripeProcessor) Charge(amount float64) (string, error) { /* ... */ }
func (s *StripeProcessor) Refund(txID string) error             { /* ... */ }
```

Because `OrderService` depends on `PaymentProcessor` (an interface), you can swap the implementation without changing `OrderService`. This is the entire point.

### Where to define interfaces — at the consumer

A common Go convention: **define the interface where it's used, not where it's implemented**. The consumer knows what it needs; the implementor just provides methods:

```go
// package order — this package USES the dependency
type PaymentProcessor interface {
    Charge(amount float64) (string, error)
    Refund(txID string) error
}

type OrderService struct {
    payments PaymentProcessor
}
```

```go
// package stripe — this package IMPLEMENTS the dependency
// Notice: no interface defined here. It just has the right methods.
type Processor struct { apiKey string }

func (p *Processor) Charge(amount float64) (string, error) { /* ... */ }
func (p *Processor) Refund(txID string) error              { /* ... */ }
```

The `stripe` package doesn't need to know `order.PaymentProcessor` exists. Go's implicit interface satisfaction handles the match. This keeps packages decoupled — the consumer owns its requirements.

### The wiring happens in `main()`

With DI, someone has to create all the concrete types and plug them together. In Go, that's `main()` (or a `setup`/`wire` function it calls). This is sometimes called the **composition root**:

```go
func main() {
    // 1. Create leaf dependencies (no dependencies of their own)
    logger := log.NewConsoleLogger()
    db := postgres.Connect(os.Getenv("DB_URL"))

    // 2. Create mid-level dependencies
    userRepo := postgres.NewUserRepository(db)
    emailSender := email.NewSender(os.Getenv("SMTP_HOST"))

    // 3. Create top-level services
    userService := user.NewService(userRepo, emailSender, logger)
    orderService := order.NewService(userService, logger)

    // 4. Start the app
    server := api.NewServer(userService, orderService)
    server.Run(":8080")
}
```

This is explicit, readable, and debuggable. You can see every dependency relationship by reading `main()`. If something is missing, the compiler tells you.

### Method injection — for per-call dependencies

Sometimes a dependency varies per call rather than per instance. Pass it as a method parameter:

```go
type ReportGenerator struct {
    store DataStore
}

// The formatter changes per call — inject it into the method
func (r *ReportGenerator) Generate(data []Record, formatter Formatter) ([]byte, error) {
    processed := r.store.Aggregate(data)
    return formatter.Format(processed)
}
```

Use constructor injection for dependencies that live for the struct's lifetime. Use method injection for dependencies that change per operation.

### Functional injection — when an interface is overkill

If a dependency is a single behavior (one function), you can inject a function instead of defining an interface:

```go
type UserService struct {
    hashPassword func(plain string) (string, error)
    store        UserStore
}

func NewUserService(store UserStore, hasher func(string) (string, error)) *UserService {
    return &UserService{store: store, hashPassword: hasher}
}
```

In production, pass `bcrypt.Hash`. In tests, pass a dummy that returns the input unchanged. This avoids creating a one-method interface when a function signature will do.

Use this sparingly. If the dependency has more than one method or represents a coherent concept, an interface is clearer.

### The options pattern — when dependencies get numerous

When a constructor has many optional dependencies (logger, metrics, timeouts), the functional options pattern keeps the API clean:

```go
type Server struct {
    handler http.Handler
    logger  Logger
    timeout time.Duration
}

type Option func(*Server)

func WithLogger(l Logger) Option {
    return func(s *Server) { s.logger = l }
}

func WithTimeout(d time.Duration) Option {
    return func(s *Server) { s.timeout = d }
}

func NewServer(handler http.Handler, opts ...Option) *Server {
    s := &Server{
        handler: handler,
        logger:  defaultLogger{},   // sensible default
        timeout: 30 * time.Second,  // sensible default
    }
    for _, opt := range opts {
        opt(s)
    }
    return s
}
```

Required dependencies are explicit parameters. Optional dependencies come through options. This is a common pattern in Go libraries.

## DI and testability

The biggest practical payoff of DI is **testability**. When a struct receives its dependencies, tests can provide fakes:

```go
// A fake that records calls — no network, no database
type fakeNotifier struct {
    sent []string
}

func (f *fakeNotifier) Send(to, message string) error {
    f.sent = append(f.sent, to+":"+message)
    return nil
}

func TestOrderService_PlaceOrder_NotifiesBuyer(t *testing.T) {
    notifier := &fakeNotifier{}
    payments := &fakePayments{} // similar fake
    svc := NewOrderService(payments, notifier)

    svc.PlaceOrder("user@example.com", 99.99)

    if len(notifier.sent) != 1 {
        t.Fatalf("expected 1 notification, got %d", len(notifier.sent))
    }
}
```

Without DI, `OrderService` would create a real `StripeProcessor` and a real `EmailNotifier` internally — making this test impossible without hitting Stripe's API and sending a real email. DI makes the struct testable by making its dependencies replaceable.

## DI vs service locator

A **service locator** is the anti-pattern alternative: instead of receiving dependencies, a struct asks a global registry for them:

```go
// Service locator — DON'T do this
func NewOrderService() *OrderService {
    return &OrderService{
        payments: serviceLocator.Get("PaymentProcessor").(PaymentProcessor),
        notifier: serviceLocator.Get("Notifier").(Notifier),
    }
}
```

This is worse than DI in every way:
- Dependencies are **hidden** — you can't see them from the constructor signature
- Tests must set up a global registry instead of just passing fakes
- Type safety is lost (runtime assertions instead of compile-time checks)
- Coupling to the locator spreads everywhere

In Go, there's no reason for a service locator. Constructor injection is simple enough.

## Common mistakes

| Mistake | Why it's wrong | Fix |
|---|---|---|
| Struct creates its own dependencies internally | Can't swap, can't test, hidden coupling | Accept dependencies as constructor parameters |
| Depending on concrete types instead of interfaces | Locked to one implementation, can't mock | Define a small interface at the consumer side |
| Defining huge interfaces for injection | Forces fakes to implement 10 methods | Keep interfaces small — 1-3 methods |
| Injecting everything, even simple values | Overengineering — not every `int` needs to be injected | Only inject behavioral dependencies that could change or need mocking |
| Using a DI framework/container in Go | Adds magic, hides wiring, not idiomatic | Wire manually in `main()` — it's explicit and the compiler checks it |
| Global variables as dependencies | Hidden state, hard to test, race conditions | Pass dependencies through constructors |
| Defining the interface in the implementor's package | Creates unnecessary coupling from consumer to implementor | Define interface where it's consumed |

## Key takeaways

| Concept | How Go does it |
|---|---|
| Primary DI mechanism | Constructor injection — pass dependencies to `NewXxx` |
| Dependency type | Interface (behavioral) — not concrete struct |
| Interface ownership | Defined at the consumer, not the implementor |
| Wiring location | `main()` or a setup function (composition root) |
| Per-call dependency | Method parameter injection |
| Single-function dependency | Inject a `func` instead of a one-method interface |
| Many optional dependencies | Functional options pattern (`WithLogger`, `WithTimeout`) |
| Testing payoff | Inject fakes/stubs — no real DB, no real API |
| No frameworks needed | Manual wiring in `main()` is idiomatic Go |

## Exercises

**Exercise 1 — Ride service with injected dependencies:**

Build a simplified ride-hailing service that uses DI:

- Define a `FareCalculator` interface with: `Calculate(distanceKm float64) float64`
- Define a `RideNotifier` interface with: `NotifyDriver(driverID, message string) error` and `NotifyRider(riderID, message string) error`
- Implement `StandardFareCalculator` (base fare of 50 + 10 per km) and `SurgeFareCalculator` (takes a multiplier, applies it to the standard calculation)
- Implement a `ConsoleNotifier` that prints to stdout
- Create a `RideService` struct that accepts both interfaces via constructor injection
- `RideService` should have a method `RequestRide(riderID, driverID string, distanceKm float64) (float64, error)` — calculates fare and notifies both parties
- In `main()`, wire everything together — create the service once with standard pricing, once with surge pricing, and request rides with each
- Verify: can you swap `SurgeFareCalculator` for `StandardFareCalculator` without changing `RideService`?

**Exercise 2 — Testable user service:**

Build a user service that's fully testable through DI:

- Define a `UserRepository` interface: `Save(user User) error`, `FindByID(id string) (User, error)`, `Delete(id string) error`
- Define a `PasswordHasher` interface: `Hash(password string) (string, error)`, `Verify(hashed, plain string) error`
- `User` struct: `ID`, `Email`, `HashedPassword` (all strings)
- Implement `InMemoryUserRepository` (backed by a `map[string]User`)
- Implement `PlainTextHasher` for testing (just returns the password as-is — never do this in production, but it makes tests simple)
- Create `UserService` with constructor: `NewUserService(repo UserRepository, hasher PasswordHasher) *UserService`
- Methods on `UserService`: `Register(id, email, password string) error` (hashes password, saves user), `Authenticate(id, password string) error` (finds user, verifies password)
- Write table-driven tests for `UserService` — test successful registration, duplicate user, successful auth, wrong password, user not found
- The key: your tests use `InMemoryUserRepository` and `PlainTextHasher` — no database, no bcrypt, fast and deterministic

**Exercise 3 — Functional options:**

Extend Exercise 2 with optional dependencies:

- Add a `Logger` interface: `Log(message string)`
- Add a `ConsoleLogger` implementation
- Modify `UserService` to accept optional dependencies via the options pattern: `NewUserService(repo UserRepository, hasher PasswordHasher, opts ...Option)`
- Options: `WithLogger(Logger)` — if no logger is provided, use a no-op logger that does nothing
- The `Register` and `Authenticate` methods should log each operation if a logger is configured
- Existing tests from Exercise 2 should still pass without modification (they don't pass a logger, so the no-op default kicks in)
- Write one new test that passes a fake logger and verifies the right messages were logged
