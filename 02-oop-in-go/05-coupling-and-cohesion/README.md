# Topic 05: Coupling and Cohesion

## What it is

Coupling and cohesion are two measures of how well your code is organized. They answer different questions:

- **Coupling** — how much does one module depend on another? (Lower is better)
- **Cohesion** — how well do the pieces inside one module belong together? (Higher is better)

The goal: **low coupling, high cohesion**. Each module does one thing well (cohesive) and knows as little as possible about other modules (loosely coupled).

These aren't Go-specific concepts — they apply to any language. But Go's package system, interfaces, and lack of inheritance make certain coupling/cohesion patterns natural to achieve and others easy to spot.

## Coupling

### What it means

Coupling is the degree of interdependence between two modules. When module A changes, does module B break? If yes, they're tightly coupled.

### Levels of coupling (worst to best)

| Level | Description | Example |
|---|---|---|
| **Content coupling** | One module directly accesses another's internal data | Package A reads package B's unexported fields (not possible in Go — the compiler prevents it) |
| **Common coupling** | Multiple modules share global mutable state | A global `var DB *sql.DB` that 10 packages import and use directly |
| **Control coupling** | One module passes a flag that controls another's behavior | `func Process(data []byte, useJSON bool)` — the caller controls internal logic |
| **Stamp coupling** | A module receives a large struct but only uses part of it | `func SendEmail(user *User)` when it only needs the email address |
| **Data coupling** | Modules share only the data they need | `func SendEmail(address string)` — only what's required |
| **Message coupling** | Modules communicate through a defined interface | `func Notify(n Notifier, msg string)` — the caller only knows the contract |

Data coupling and message coupling are the targets. Everything above them is a smell.

### Tight coupling — what it looks like

```go
// OrderService knows exactly how PaymentGateway works internally
type OrderService struct {
    gateway *StripeGateway  // concrete type — tightly coupled to Stripe
}

func (o *OrderService) PlaceOrder(order *Order) error {
    // Knows Stripe's specific API: authentication, charge creation, error format
    token, err := o.gateway.Authenticate(o.gateway.APIKey)
    if err != nil {
        return err
    }
    charge, err := o.gateway.CreateCharge(token, order.Total(), "usd")
    if err != nil {
        return err
    }
    if charge.Status != "succeeded" {
        return fmt.Errorf("charge failed: %s", charge.FailureMessage)
    }
    return nil
}
```

Problems:
1. Switching from Stripe to PayPal means rewriting `OrderService`
2. Testing requires a real Stripe connection or a complex mock of Stripe's internals
3. `OrderService` knows about API keys, tokens, charge objects, status strings — none of which are its responsibility

### Loose coupling — what it looks like

```go
// OrderService only knows the contract — not the implementation
type PaymentProcessor interface {
    Pay(amount float64) error
}

type OrderService struct {
    payment PaymentProcessor  // interface — loosely coupled
}

func (o *OrderService) PlaceOrder(order *Order) error {
    if err := o.payment.Pay(order.Total()); err != nil {
        return fmt.Errorf("payment failed: %w", err)
    }
    return nil
}
```

Now:
1. Switch to PayPal by creating a new struct that satisfies `PaymentProcessor` — `OrderService` doesn't change
2. Test with a simple in-memory fake — no external dependencies
3. `OrderService` knows nothing about API keys, tokens, or charge objects

The difference: **the interface is the boundary**. Everything behind it is someone else's problem.

### Common sources of tight coupling in Go

**1. Depending on concrete types instead of interfaces:**

```go
// Tight — depends on the specific implementation
func NewService(db *PostgresDB) *Service { ... }

// Loose — depends on what it needs
type Store interface {
    Save(key string, value []byte) error
    Load(key string) ([]byte, error)
}
func NewService(store Store) *Service { ... }
```

**2. Import cycles:**

If package A imports package B and package B imports package A, they're inseparable. Go's compiler rejects import cycles — this is the compiler enforcing low coupling. If you hit a cycle, it means your package boundaries are wrong.

Fix: extract the shared type or interface into a third package, or restructure so the dependency flows one way.

**3. Global state:**

```go
// Tight — every package that imports this shares mutable state
var DB *sql.DB

func init() {
    DB, _ = sql.Open("postgres", os.Getenv("DATABASE_URL"))
}
```

Any package can read or modify `DB`. Changes to initialization affect everything. Testing is difficult because tests share the global.

Fix: pass dependencies explicitly through constructors.

**4. Stamp coupling — passing more than needed:**

```go
// Stamp coupling — receives a whole User but only needs the email
func SendWelcomeEmail(user *User) error {
    return sendEmail(user.Email, "Welcome!")
}

// Data coupling — receives exactly what it needs
func SendWelcomeEmail(email string) error {
    return sendEmail(email, "Welcome!")
}
```

Passing `*User` means `SendWelcomeEmail` is coupled to the `User` struct — if `User` changes packages or fields, this function is affected even though it only needs one string.

**5. Control coupling — boolean flags that change behavior:**

```go
// Control coupling — caller controls internal branching
func FormatOutput(data []byte, asJSON bool) string {
    if asJSON {
        // JSON formatting logic
    } else {
        // XML formatting logic
    }
}

// Better — separate functions or polymorphism
type Formatter interface {
    Format(data []byte) string
}

type JSONFormatter struct{}
func (j JSONFormatter) Format(data []byte) string { ... }

type XMLFormatter struct{}
func (x XMLFormatter) Format(data []byte) string { ... }
```

## Cohesion

### What it means

Cohesion is how strongly related the responsibilities within a single module are. A highly cohesive module does **one thing** and everything in it serves that purpose. A low-cohesion module is a grab bag of unrelated functionality.

### Levels of cohesion (worst to best)

| Level | Description | Example |
|---|---|---|
| **Coincidental** | Unrelated things grouped together | A `utils` package with string formatting, date parsing, and HTTP helpers |
| **Logical** | Things grouped because they're the same "kind" | A `handlers` package with every HTTP handler in the entire app |
| **Temporal** | Things grouped because they happen at the same time | An `init` package that sets up database, logger, cache, and config |
| **Procedural** | Things grouped because they're steps in a process | A `checkout` package with validation, payment, inventory, and email |
| **Communicational** | Things grouped because they operate on the same data | A `user` package with CRUD, authentication, and profile picture upload |
| **Functional** | Everything in the module contributes to a single, well-defined task | A `pricing` package that only calculates prices |

Functional cohesion is the target. If you can describe what your package does in one sentence without using "and," it's probably cohesive.

### Low cohesion — the `utils` package

```text
utils/
    string_helpers.go     // TrimSpaces, ToSnakeCase
    date_helpers.go       // ParseDate, FormatDate
    http_helpers.go       // BuildURL, ParseQueryParams
    math_helpers.go       // RoundToDecimal, Clamp
    validation_helpers.go // IsEmail, IsPhoneNumber
```

Nothing in this package is related to anything else. It exists because the developer didn't know where to put things. `utils` is a code smell in any language — in Go especially, because Go packages are meant to be cohesive units with clear names.

### High cohesion — focused packages

```text
pricing/
    strategy.go       // PricingStrategy interface
    hourly.go         // HourlyPricing implementation
    flat.go           // FlatPricing implementation
    peak.go           // PeakPricing implementation
    calculator.go     // CalculateFee function
    calculator_test.go

notification/
    notifier.go       // Notifier interface
    email.go          // EmailNotifier
    sms.go            // SMSNotifier
    service.go        // NotificationService (broadcasts to multiple)
    service_test.go
```

Each package has one job. Everything in `pricing` is about calculating prices. Everything in `notification` is about sending notifications. That's high cohesion.

### Signs of low cohesion

- **Package name is generic:** `utils`, `helpers`, `common`, `misc`, `shared`
- **Files in the package are unrelated:** `user.go` and `email.go` and `config.go` in the same package
- **Hard to name:** if you struggle to name a package in one word, it probably does too much
- **Changes for unrelated reasons:** if a change to pricing logic requires modifying the same package as a change to notification logic, they shouldn't be together

### Signs of high cohesion

- **Package name is specific:** `pricing`, `notification`, `booking`, `vehicle`
- **Every file serves the package's purpose:** all files in `pricing` are about pricing
- **One reason to change:** the pricing package changes only when pricing rules change
- **Easy to describe:** "the pricing package calculates fees" — one sentence, no "and"

## The relationship between coupling and cohesion

They're inversely correlated in practice:

- **Low cohesion → high coupling.** When a package does many things, other packages depend on it for many reasons. A `utils` package is imported everywhere — changing it risks breaking everything.
- **High cohesion → low coupling.** When each package has a focused responsibility and exposes a clean interface, other packages depend on a small, stable surface.

```text
Bad:
┌─────────────────────────────┐
│  utils (low cohesion)       │ ← imported by everything
│  - pricing logic            │
│  - notification helpers     │
│  - validation rules         │
│  - date formatting          │
└─────────────────────────────┘

Good:
┌───────────┐  ┌──────────────┐  ┌────────────┐
│  pricing  │  │ notification │  │ validation │   ← each imported only
│           │  │              │  │            │     by what needs it
└───────────┘  └──────────────┘  └────────────┘
```

## Measuring coupling in Go: the import graph

A practical way to assess coupling: look at your import statements.

- **A package with 15 imports** is probably doing too much (low cohesion) or depending on too many things (high coupling)
- **A package imported by every other package** is a coupling magnet — every change is risky
- **Circular import attempts** (rejected by the compiler) mean your package boundaries are wrong

Go's compiler refusing circular imports is a feature — it forces a directed, acyclic dependency graph. If you can't avoid a cycle, extract the shared types into a separate package.

## Applying to LLD designs

When designing a system like a parking lot:

```text
High cohesion packages:
  vehicle/     → Vehicle interface, Car, Bike, Truck
  spot/        → Spot struct, SpotSize, allocation logic
  pricing/     → PricingStrategy, HourlyPricing, FlatPricing
  ticket/      → Ticket struct, issue/validate logic
  parkinglot/  → ParkingLot orchestrator

Low coupling between them:
  parkinglot depends on vehicle (interface), spot, pricing (interface), ticket
  pricing depends on nothing — it receives base rate and duration
  vehicle depends on nothing — it defines types
  spot depends on vehicle (interface) — needs to know vehicle size
```

Each package is cohesive (one job) and loosely coupled (depends on interfaces, not concrete types). Adding a new pricing strategy means adding a file to `pricing/` — nothing else changes.

## Common mistakes

| Mistake | Why it's wrong | Fix |
|---|---|---|
| `utils` / `helpers` / `common` packages | Coincidental cohesion — unrelated things grouped together | Move each piece to the package that needs it, or create focused packages |
| Giant packages with 20+ files | Low cohesion — too many responsibilities | Split by responsibility into focused packages |
| Depending on concrete types | Tight coupling — changes to implementation propagate | Depend on interfaces at package boundaries |
| Global mutable state | Hidden coupling — any package can affect any other | Pass dependencies through constructors |
| Passing entire structs when you need one field | Stamp coupling — unnecessary dependency on the full struct | Pass only the data the function needs |
| Import cycles | Circular coupling — packages can't exist independently | Extract shared types into a third package |

## Key takeaways

| Concept | Meaning |
|---|---|
| Coupling | How much one module depends on another — lower is better |
| Cohesion | How well things inside one module belong together — higher is better |
| Interface boundaries | Primary tool for reducing coupling in Go |
| Focused packages | Primary tool for increasing cohesion in Go |
| No import cycles | Go compiler enforces acyclic dependencies |
| No `utils` packages | Coincidental cohesion — break into focused packages |
| Pass what you need | Avoid stamp coupling — pass values, not whole structs |
| Global state | Hidden coupling — prefer explicit dependency injection |

## Exercises

**Exercise 1 — Refactor a tightly coupled design:**

Start with this tightly coupled order system and refactor it:

Given code (all in one package, concrete dependencies):
- `OrderService` directly creates a `StripePayment` and calls Stripe-specific methods
- `OrderService` directly calls `SMTPMailer.SendEmail()` with SMTP-specific config
- `OrderService` directly writes to a `PostgresDB` with SQL queries
- All types live in a single `service` package

Refactor to:
- Define `PaymentProcessor`, `Notifier`, and `OrderStore` interfaces
- `OrderService` depends only on these interfaces (injected through constructor)
- Split into separate packages: `order/`, `payment/`, `notification/`, `store/`
- Write tests for `OrderService` using simple in-memory fakes that satisfy the interfaces

**Exercise 2 — Design a cohesive package structure:**

Design (and implement) the package structure for a **Library Management System**:

- A library has books, members, and loans (a member borrows a book)
- Books have an ISBN, title, author, and available copies
- Members have an ID, name, and a list of active loans
- A loan records which member borrowed which book and the due date
- Business rules: a member can borrow max 3 books, a book can't be loaned if no copies are available, overdue loans can be flagged

Design the package structure so that:
- Each package is cohesive (one responsibility, easy to name)
- Packages depend on interfaces, not concrete types, where possible
- No package does two unrelated things
- Write the interfaces, structs, and constructors — implement the borrow/return logic with tests
