# Topic 02: Factory Pattern

## What it is

The Factory pattern **centralizes object creation behind a function or interface**, so the caller never needs to know which concrete type it's getting — just the interface it works through.

The core idea: when creating an object requires a decision ("which type do I build?"), don't scatter that decision across the codebase. Put it in one place — the factory — and let callers ask for a product by type, not by constructor.

There are two common forms:

- **Simple Factory** — a single function that takes a type key and returns a product. Not a GoF pattern, but the most common form in real Go code.
- **Factory Method** — a creator interface where each concrete creator knows how to build one product. Callers work through the creator interface.

For LLD interviews, the **Simple Factory** is what interviewers usually mean when they say "factory pattern". The Factory Method is worth knowing because it appears in more complex systems.

## The problem it solves

You have a system that needs to create different types of a thing depending on runtime input. Without a factory, creation logic bleeds into the caller:

```go
func ProcessNotification(notifType string, message string) {
    if notifType == "email" {
        n := &EmailNotification{SMTPHost: "smtp.example.com", Port: 587}
        n.Send(message)
    } else if notifType == "sms" {
        n := &SMSNotification{APIKey: "abc123", Provider: "twilio"}
        n.Send(message)
    } else if notifType == "push" {
        n := &PushNotification{AppID: "myapp", Platform: "ios"}
        n.Send(message)
    }
}
```

Every place that needs a notification now carries this `if/else`. Add Slack notifications — you update every caller. This violates OCP and SRP: `ProcessNotification` knows too much about construction, and adding a new type requires editing existing code.

The problem: **construction logic is coupled to usage logic**.

## How it solves it

### Simple Factory

Extract the construction decision into a single factory function. Callers ask for a product by type key and receive the interface:

```go
// The product interface — all notifications share this contract
type Notifier interface {
    Send(message string) error
}

// Concrete products
type EmailNotification struct {
    toAddress string
}

func (e *EmailNotification) Send(message string) error {
    fmt.Printf("Email to %s: %s\n", e.toAddress, message)
    return nil
}

type SMSNotification struct {
    phoneNumber string
}

func (s *SMSNotification) Send(message string) error {
    fmt.Printf("SMS to %s: %s\n", s.phoneNumber, message)
    return nil
}

type PushNotification struct {
    deviceToken string
}

func (p *PushNotification) Send(message string) error {
    fmt.Printf("Push to device %s: %s\n", p.deviceToken, message)
    return nil
}

// The factory — one place that knows about construction
func NewNotifier(notifType, target string) (Notifier, error) {
    switch notifType {
    case "email":
        return &EmailNotification{toAddress: target}, nil
    case "sms":
        return &SMSNotification{phoneNumber: target}, nil
    case "push":
        return &PushNotification{deviceToken: target}, nil
    default:
        return nil, fmt.Errorf("unknown notification type: %s", notifType)
    }
}
```

The caller is now clean — it only works through the `Notifier` interface:

```go
func ProcessNotification(notifType, target, message string) error {
    n, err := NewNotifier(notifType, target)
    if err != nil {
        return err
    }
    return n.Send(message)
}
```

Adding Slack notifications means adding one struct and one `case` in `NewNotifier`. Nothing else changes.

---

### Factory Method

When each product type needs its own creation logic — or you want to let callers extend the factory without editing it — use the Factory Method. Here, a creator interface defines *how* to build, and each concrete creator builds one type:

```go
// Creator interface
type NotifierFactory interface {
    Create(target string) Notifier
}

// Concrete creators — one per product type
type EmailFactory struct{}

func (f EmailFactory) Create(target string) Notifier {
    return &EmailNotification{toAddress: target}
}

type SMSFactory struct{}

func (f SMSFactory) Create(target string) Notifier {
    return &SMSNotification{phoneNumber: target}
}
```

The caller holds a `NotifierFactory` and never knows which product type it creates:

```go
func SendAlert(factory NotifierFactory, target, message string) error {
    n := factory.Create(target)
    return n.Send(message)
}

// At the composition root:
SendAlert(EmailFactory{}, "user@example.com", "Your order shipped")
SendAlert(SMSFactory{}, "+1234567890", "Your order shipped")
```

Adding a new product type means adding a new struct pair (`PushNotification` + `PushFactory`). The `SendAlert` function never changes.

## The structure

### Simple Factory

```
  ┌─────────────────────────────┐
  │      NewNotifier(type)       │   ← factory function (the decision point)
  └─────────────────────────────┘
               │
               │ returns
               ▼
  ┌──────────────────────────┐
  │      <<interface>>       │
  │        Notifier          │
  │      + Send() error      │
  └──────────────────────────┘
               ▲
    ┌──────────┼──────────┐
    │          │          │
┌───────┐ ┌───────┐ ┌──────┐
│ Email │ │  SMS  │ │ Push │   ← concrete products
└───────┘ └───────┘ └──────┘
```

### Factory Method

```
  ┌──────────────────────────┐
  │     <<interface>>        │
  │    NotifierFactory       │
  │  + Create() Notifier     │   ← creator interface
  └──────────────────────────┘
               ▲
    ┌──────────┼──────────┐
    │          │          │
┌────────┐ ┌────────┐ ┌────────┐
│ Email  │ │  SMS   │ │  Push  │   ← concrete creators
│Factory │ │Factory │ │Factory │
└────────┘ └────────┘ └────────┘
    │          │          │
    │  creates │  creates │  creates
    ▼          ▼          ▼
┌───────┐ ┌───────┐ ┌──────┐
│ Email │ │  SMS  │ │ Push │       ← concrete products
└───────┘ └───────┘ └──────┘
               ▲
  all implement <<interface>> Notifier
```

**Roles:**
- **Product interface** — the contract all created objects must satisfy
- **Concrete products** — the actual types being created
- **Factory / Creator** — the function or interface that makes the creation decision
- **Concrete creators** (Factory Method only) — one per product type

## When to use

Use a factory when:

| Signal | Example |
|---|---|
| Object creation requires a type decision based on runtime input | "Create a logger for this environment: dev, staging, prod" |
| Construction is complex enough that you don't want it inline | Multiple fields, config lookups, validation on creation |
| You want to swap implementations without changing callers | Tests inject a fake, production gets the real one |
| Multiple places in the codebase need to create the same set of types | Centralising prevents divergence |

**Simple Factory** when: you have a fixed set of types and construction is straightforward.

**Factory Method** when: you need callers to supply their own creators, or you want adding a new type to require zero changes to existing code (open/closed at the creator level too).

## Common mistakes

| Mistake | Why it's a problem | Fix |
|---|---|---|
| Factory returns a concrete type, not an interface | Caller is now coupled to the implementation — defeats the purpose | Always return the product interface |
| Putting business logic in the factory | Factory becomes a god function | Factory only constructs; logic belongs in the product |
| Using Factory Method when Simple Factory is enough | Unnecessary indirection | Start with a simple factory function; add the creator interface only when you need callers to extend it |
| Not handling unknown types | Silent nil dereference or panic | Always return an error for unrecognized type keys |
| One giant factory that builds unrelated things | Hard to maintain; violates SRP | One factory per product family |

## Exercises

**Exercise 1 — Vehicle factory:**

Build a vehicle creation system using the Simple Factory:

- `Vehicle` interface with two methods: `Drive() string` and `FuelType() string`
- Three concrete types:
  - `Car` — `Drive` returns `"Driving a car"`, `FuelType` returns `"petrol"`
  - `Truck` — `Drive` returns `"Driving a truck"`, `FuelType` returns `"diesel"`
  - `Bicycle` — `Drive` returns `"Riding a bicycle"`, `FuelType` returns `"none"`
- `NewVehicle(vehicleType string) (Vehicle, error)` factory function — returns an error for unknown types
- Write tests that verify:
  - Each type returns the correct `Drive` and `FuelType` values
  - An unknown type returns a non-nil error and a nil vehicle

**Exercise 2 — Logger factory with Factory Method:**

Build a logging system using the Factory Method pattern:

- `Logger` interface: `Log(level, message string)`
- Two concrete loggers:
  - `ConsoleLogger` — prints `[LEVEL] message` to stdout
  - `FileLogger` — has a `filename string`; `Log` appends `[LEVEL] message` to that file
- `LoggerFactory` creator interface: `CreateLogger() Logger`
- `ConsoleLoggerFactory` and `FileLoggerFactory` as concrete creators
  - `FileLoggerFactory` holds the `filename` it passes to `FileLogger`
- A `AppService` struct that holds a `LoggerFactory` and calls `CreateLogger` on first use
- Write tests that verify:
  - `ConsoleLoggerFactory` produces a logger that logs without error
  - `FileLoggerFactory` produces a logger that writes to the correct file
  - Swapping the factory in `AppService` changes which logger is used
