# Topic 02: Abstraction

## What it is

Abstraction means **exposing only what something does, hiding how it does it**. The caller sees a simplified surface — "pay for this order," "send this notification" — and doesn't know or care about the internals.

Encapsulation hides *data*. Abstraction hides *complexity*. They work together but are different concepts:

| | Encapsulation | Abstraction |
|---|---|---|
| Hides | Internal state (fields) | Implementation details (how methods work) |
| Mechanism in Go | Unexported fields | Interfaces + well-named methods |
| Question it answers | "Who can touch this data?" | "What does the caller need to know?" |

## When to use it

Every time you design a component that another piece of code will use — whether that's another package, another developer, or future-you. Ask: **"If I were calling this, what's the minimum I'd need to know?"** Everything else is an implementation detail.

Real examples where abstraction matters in LLD:

- **Payment processing** — the order service calls `processor.Pay(amount)`. It doesn't know if that's Stripe, PayPal, or cash. That's abstraction.
- **Notification system** — the booking service calls `notifier.Notify(user, message)`. Email? SMS? Push? Doesn't matter.
- **Pricing strategy** — the parking lot calls `strategy.Calculate(vehicle, duration)`. Flat rate? Hourly? Peak pricing? The lot doesn't know.
- **Storage** — the service calls `store.Save(entity)`. In-memory map? Database? File? The service doesn't care.

## The Go way

### Interfaces ARE abstraction

In Java, abstraction means abstract classes and interfaces. In Go, there are no abstract classes. **Interfaces are the only abstraction tool**, and they're a very good one.

An interface in Go is a set of method signatures. Any type that has all those methods satisfies the interface **implicitly** — no `implements` keyword needed:

```go
// This is an abstraction — it says WHAT, not HOW
type PaymentProcessor interface {
    Pay(amount float64) error
    Refund(transactionID string, amount float64) error
}
```

Anyone calling `PaymentProcessor` knows exactly two things: they can pay and they can refund. The 500 lines of Stripe API integration behind it? Hidden.

Any struct with `Pay` and `Refund` methods of the right signatures automatically satisfies this interface — it doesn't need to declare that it does.

### Abstraction through method naming

Abstraction isn't only about interfaces. The names you give your methods create abstraction too:

```go
// Poor abstraction — leaks the "how"
func (db *SQLStore) ExecuteSQLInsert(table string, columns []string, values []any) error

// Good abstraction — expresses the "what"
func (s *BookingStore) SaveBooking(b *Booking) error
```

The first forces callers to know it's SQL. The second works whether the underlying storage is SQL, MongoDB, or an in-memory map. Even without an interface, the method name itself is an abstraction.

### Levels of abstraction

In an LLD design, code should read top-down at consistent levels of abstraction. A high-level method should call other well-named methods, not mix high-level logic with low-level details:

```go
// Mixed levels — hard to follow
func (h *Hotel) BookRoom(guest *Guest, roomType RoomType, checkIn, checkOut time.Time) (*Booking, error) {
    var found *Room
    for _, r := range h.rooms {
        if r.roomType == roomType && !r.occupied {
            found = r
            break
        }
    }
    if found == nil {
        return nil, fmt.Errorf("no available %s room", roomType)
    }
    booking := &Booking{guest: guest, room: found}
    h.bookings = append(h.bookings, booking)
    return booking, nil
}

// Consistent level — each step is one clear idea
func (h *Hotel) BookRoom(guest *Guest, roomType RoomType, checkIn, checkOut time.Time) (*Booking, error) {
    room, err := h.findAvailableRoom(roomType)
    if err != nil {
        return nil, err
    }
    return h.createBooking(guest, room, checkIn, checkOut)
}
```

The second version reads like a sentence: "find an available room, then create a booking." The *how* of finding a room is pushed down into `findAvailableRoom` — abstracted away.

### "Accept interfaces, return structs"

This Go proverb is abstraction in action:

```go
// Function accepts an abstraction (interface)
// Returns a concrete type (struct)
func NewOrderService(p PaymentProcessor, n Notifier) *OrderService {
    return &OrderService{payment: p, notifier: n}
}
```

- **Accept interfaces:** the caller decides what implementation to provide — the function doesn't care. This is abstraction for the function.
- **Return structs:** the caller gets a concrete, useful type — no unnecessary wrapping. Don't abstract the output when there's only one implementation.

### Don't abstract too early

Abstraction has a cost: indirection. Every interface is a layer between the caller and the real code. If there's only one implementation and no plan for a second, you don't need an interface yet.

```go
// Premature abstraction — one implementation, no reason for an interface
type Logger interface {
    Log(msg string)
}

type ConsoleLogger struct{}
func (c *ConsoleLogger) Log(msg string) { fmt.Println(msg) }

// Just use the struct directly until you need a second implementation
type ConsoleLogger struct{}
func (c *ConsoleLogger) Log(msg string) { fmt.Println(msg) }
```

Go's implicit interface satisfaction makes it cheap to introduce an interface later — any type that already has the right methods will satisfy the new interface without code changes. So wait until the second use case appears. This is YAGNI applied to abstraction.

**Exception:** In LLD interviews, you're designing for extensibility. If the problem says "support multiple payment methods" or "different notification channels," define the interface upfront — the requirement tells you multiple implementations are coming.

### The test for good abstraction

A well-abstracted interface passes this test: **"Can I describe what this does in one sentence without mentioning implementation details?"**

- `PaymentProcessor` — "processes payments and refunds." Pass.
- `Notifier` — "sends notifications to users." Pass.
- `SQLDatabaseConnectionPoolManager` — already leaking. Fail.

## Abstraction vs encapsulation in practice

Here's how they work together on one struct:

```go
// Encapsulation: fields are unexported (hidden data)
type ParkingLot struct {
    floors    []*Floor
    pricing   PricingStrategy   // Abstraction: interface, not concrete type
    notifier  Notifier          // Abstraction: interface, not concrete type
}

// Abstraction: caller sees "park a vehicle" — not which floor, which spot, how pricing works
func (p *ParkingLot) ParkVehicle(v Vehicle) (*Ticket, error) {
    spot, err := p.findSpot(v)        // abstracted away
    if err != nil {
        return nil, err
    }
    ticket := p.issueTicket(v, spot)  // abstracted away
    return ticket, nil
}
```

- **Encapsulation** protects `floors`, `pricing`, `notifier` from direct access
- **Abstraction** means `ParkVehicle` is all the caller needs — the floor scanning, spot matching, and ticket issuing are hidden behind well-named private methods and interfaces

## Common mistakes

| Mistake | Why it's wrong | Fix |
|---|---|---|
| Creating interfaces for every struct | Adds indirection with no benefit | Interface when you have 2+ implementations or need testability |
| Leaking implementation in method names | `RunSQLQuery`, `SendHTTPRequest` — caller now depends on the how | Name methods after what they do for the caller: `FindUser`, `Notify` |
| Mixing abstraction levels in one method | Half high-level, half low-level — hard to read | Extract low-level steps into private methods |
| Abstracting too early | Interface with one implementation forever | Start concrete, extract interface when the second use case arrives |
| Fat interfaces | `UserService` with 10 methods | Split by responsibility: `UserCreator`, `UserFinder`, `UserDeleter` |

## Key takeaways

| Concept | How Go does it |
|---|---|
| Abstraction tool | Interfaces (the only one — no abstract classes) |
| Implicit satisfaction | No `implements` — any matching type satisfies the interface |
| Method-level abstraction | Name methods after *what*, not *how* |
| Consistent abstraction levels | High-level methods call well-named helpers |
| Accept interfaces, return structs | Abstract inputs, concrete outputs |
| When to introduce an interface | When you have 2+ implementations, need mocking, or the LLD problem demands extensibility |
| Encapsulation + Abstraction | Unexported fields (encapsulation) behind intent-named methods and interfaces (abstraction) |

## Exercises

**Exercise 1 — Notification system:**

Design a notification system with proper abstraction:

- Define a `Notifier` interface with a single method: `Send(to, message string) error`
- Implement two concrete notifiers: `EmailNotifier` and `SMSNotifier` (they can just print to stdout)
- Create an `AlertService` struct that accepts a `Notifier` (abstraction — it doesn't know which one)
- `AlertService` has a method `SendAlert(userID, message string) error` that delegates to the notifier
- Write a `main.go` that creates the service with each notifier and sends alerts
- Focus on: is the `AlertService` abstracted from the notification channel? Could you add `PushNotifier` without changing `AlertService`?

**Exercise 2 — Storage abstraction:**

Build a simple key-value store with swappable storage:

- Define a `Store` interface: `Save(key string, value string) error`, `Get(key string) (string, error)`, `Delete(key string) error`
- Implement `InMemoryStore` (uses a map internally)
- Create a `CacheService` struct that uses `Store` to cache items, with a method `GetOrCompute(key string, compute func() string) string` — returns cached value if it exists, otherwise computes, stores, and returns
- Write tests for `CacheService` using `InMemoryStore` — test cache hit, cache miss, and delete behavior
- Then ask yourself: could you swap in a file-based store without touching `CacheService`? That's the test of good abstraction
