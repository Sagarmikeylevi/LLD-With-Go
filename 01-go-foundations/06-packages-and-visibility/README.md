# Topic 06: Packages and Visibility

## What it is

Go uses **packages** as the unit of code organization and **visibility** (exported vs unexported) as its access control mechanism. There are no classes, no `public`/`private`/`protected` keywords. Instead, one simple rule governs everything: **an identifier that starts with an uppercase letter is exported; lowercase is unexported**. Combined with good package design, this gives you encapsulation that is both powerful and impossible to get wrong accidentally.

## Packages — the basics

A package is a directory of `.go` files that share the same `package` declaration. Every `.go` file in a directory must declare the same package name.

```text
parking/
    lot.go        // package parking
    slot.go       // package parking
    vehicle.go    // package parking
```

All files in a package can see each other's unexported identifiers — there are no file-level boundaries within a package. The boundary is the **package**, not the file.

### `package main` and `func main()`

The entry point of a Go program is `func main()` inside `package main`. You can only have one `main` package per executable. Everything else is a library package.

### Importing packages

```go
import (
    "fmt"                          // standard library
    "time"                         // standard library
    "github.com/user/repo/parking" // your own package
)
```

You reference exported identifiers with the package name as a prefix: `parking.NewLot()`, `fmt.Println()`.

## Visibility — the uppercase/lowercase rule

This is the entire visibility system in Go:

```go
package account

type Account struct {       // exported — visible outside package
    ID      string          // exported field
    balance float64         // unexported — only visible within package account
}

func NewAccount(id string) *Account {   // exported — this is a constructor
    return &Account{ID: id, balance: 0}
}

func (a *Account) Deposit(amount float64) {  // exported method
    a.balance += amount
}

func (a *Account) Balance() float64 {  // exported — controlled read access
    return a.balance
}

func (a *Account) validate() bool {  // unexported — internal helper
    return a.balance >= 0
}
```

From another package:

```go
package main

import "github.com/user/repo/account"

func main() {
    acc := account.NewAccount("A001")
    acc.Deposit(500)
    fmt.Println(acc.Balance()) // 500
    fmt.Println(acc.ID)        // "A001" — exported field, accessible

    // These won't compile:
    // fmt.Println(acc.balance)   // unexported field
    // acc.validate()             // unexported method
}
```

### What can be exported

The rule applies to everything at package level:

| Identifier | Exported | Unexported |
|---|---|---|
| Type | `type Slot struct` | `type slot struct` |
| Function | `func NewSlot()` | `func newSlot()` |
| Method | `func (s *Slot) Park()` | `func (s *Slot) park()` |
| Field | `ID string` | `id string` |
| Constant | `MaxSlots = 100` | `maxSlots = 100` |
| Variable | `var DefaultTimeout` | `var defaultTimeout` |
| Interface | `type Parker interface` | `type parker interface` |

### Struct fields and JSON

Unexported fields have a practical consequence — they don't serialize by default:

```go
type User struct {
    Name  string  `json:"name"`    // exported — included in JSON
    email string                    // unexported — invisible to encoding/json
}
```

The `encoding/json` package (and most reflection-based packages) can only see exported fields. If you need JSON serialization but want to control write access, export the field and control it through constructor/methods.

## The constructor pattern

Go has no constructors. The convention is a `New` function that returns an initialized value:

```go
package slot

type Type int

const (
    TypeUnknown Type = iota
    Small
    Medium
    Large
)

type Slot struct {
    id       string   // unexported — set once, never changed
    slotType Type     // unexported — set once
    occupied bool     // unexported — managed internally
}

// NewSlot is the only way to create a valid Slot from outside this package
func NewSlot(id string, t Type) *Slot {
    return &Slot{
        id:       id,
        slotType: t,
        occupied: false,
    }
}

func (s *Slot) ID() string    { return s.id }
func (s *Slot) Type() Type    { return s.slotType }
func (s *Slot) IsOccupied() bool { return s.occupied }

func (s *Slot) Occupy() error {
    if s.occupied {
        return fmt.Errorf("slot %s already occupied", s.id)
    }
    s.occupied = true
    return nil
}

func (s *Slot) Vacate() {
    s.occupied = false
}
```

**Why this matters in LLD:** The constructor is your validation gate. By making fields unexported and providing a `New` function, you guarantee that every `Slot` in your system was created in a valid state. No one can write `slot.occupied = true` from outside — they must go through `Occupy()`, which enforces your business rules.

## Package naming conventions

Go has strong opinions about package names:

| Rule | Good | Bad |
|---|---|---|
| Short, lowercase, one word | `parking`, `slot`, `order` | `parkingLot`, `Slot`, `order_service` |
| No underscores or mixedCaps | `httputil` | `http_util`, `httpUtil` |
| Noun, not verb | `payment` | `pay` |
| Don't stutter with exports | `slot.New()` | `slot.NewSlot()` |
| No `util`, `common`, `helper` | `stringconv`, `httputil` | `util`, `helpers`, `common` |

The "don't stutter" rule: since you always prefix with the package name, `slot.NewSlot()` says "slot" twice. Prefer `slot.New()`. Similarly, `payment.PaymentMethod` stutters — use `payment.Method`.

**Exception:** when the type name would be too generic without the prefix. `payment.Method` is fine. But in a package like `model`, you'd want `model.PaymentMethod` because `model.Method` is ambiguous.

## Package organization in LLD

In LLD problems, package design directly maps to your domain boundaries. Here's how a parking lot problem might be organized:

```text
parking-lot/
├── main.go                    // package main — wires everything together
├── vehicle/
│   └── vehicle.go             // package vehicle — Vehicle type, VehicleType enum
├── slot/
│   └── slot.go                // package slot — Slot type, SlotType enum
├── parking/
│   ├── lot.go                 // package parking — ParkingLot struct
│   └── floor.go               // package parking — Floor struct
├── pricing/
│   └── strategy.go            // package pricing — pricing strategies
└── ticket/
    └── ticket.go              // package ticket — Ticket type
```

Each package owns one concept. `vehicle` doesn't know about `slot`. `slot` doesn't know about `pricing`. `parking` ties them together.

### When to use one package vs many

For LLD interview problems, you'll often keep things simple:

```text
# Simple approach — fine for interviews
parking/
├── main.go
├── vehicle.go
├── slot.go
├── lot.go
├── ticket.go
└── pricing.go
```

All in one package. This is valid when:
- The codebase is small (< 500 lines)
- Types are tightly related
- You're in a timed interview

Split into multiple packages when:
- Types have clear independent lifecycles
- You want to enforce boundaries (pricing shouldn't directly mutate slots)
- The codebase is growing beyond a single concern

## The `internal` package

Go has a special directory name: `internal`. Packages inside `internal/` can only be imported by code in the parent of `internal/`:

```text
myproject/
├── cmd/
│   └── server/
│       └── main.go          // CAN import myproject/internal/auth
├── internal/
│   └── auth/
│       └── auth.go          // only importable within myproject/
└── pkg/
    └── api/
        └── api.go           // CANNOT import myproject/internal/auth
```

This is Go's way of saying "this is truly private to this module." Use it for implementation details you don't want other modules depending on.

## `init()` functions

Every package can have an `init()` function that runs automatically when the package is first imported:

```go
package config

var defaults map[string]string

func init() {
    defaults = map[string]string{
        "port":    "8080",
        "timeout": "30s",
    }
}
```

`init()` runs before `main()`, in dependency order. Multiple `init()` functions in a package run in the order they appear within a file, and files are processed in alphabetical order.

**Use sparingly.** `init()` is implicit — it makes code harder to test and reason about. Prefer explicit initialization in most cases:

```go
// Prefer this
func NewConfig() *Config {
    return &Config{port: "8080", timeout: "30s"}
}

// Over this
func init() {
    globalConfig = &Config{port: "8080", timeout: "30s"}
}
```

## Circular dependencies

Go does **not** allow circular imports. If package `A` imports `B`, then `B` cannot import `A`. The compiler rejects it.

```text
# This won't compile
order/ imports payment/
payment/ imports order/    // circular dependency!
```

### How to break circular dependencies

**1. Extract a shared interface package:**

```text
# Before (circular)
order/ → payment/
payment/ → order/

# After — extract what both need into a shared package
types/     ← defines interfaces both use
order/     → types/
payment/   → types/
```

**2. Use interfaces at the boundary:**

```go
// package payment
type OrderProvider interface {
    Total() float64
    CustomerID() string
}

// Now payment doesn't import order — it depends on an interface
func Process(op OrderProvider, method Method) error { /* ... */ }
```

```go
// package order — Order satisfies payment.OrderProvider
type Order struct { /* ... */ }
func (o *Order) Total() float64    { return o.total }
func (o *Order) CustomerID() string { return o.customerID }
```

**3. Dependency inversion:** push the dependency up to `main` or a wiring package. `main` imports everything; nothing imports `main`.

This ties directly to the Dependency Inversion Principle you'll cover in SOLID — high-level modules shouldn't depend on low-level modules, both should depend on abstractions.

## Visibility in LLD — what to export

A good rule of thumb for LLD designs:

| Export | Don't export |
|---|---|
| Types that other packages create or use | Internal state fields |
| Constructor functions (`New...`) | Helper functions |
| Methods that represent the public API | Implementation details |
| Interfaces that define contracts | Concrete types behind a factory |
| Enums and constants for shared vocabulary | Intermediate computation |

Example — a notification system:

```go
package notification

// Exported: the interface other packages depend on
type Sender interface {
    Send(to string, message string) error
}

// Exported: constructor
func NewEmailSender(host string) Sender {
    return &emailSender{host: host}
}

// Unexported: the concrete type — callers only see the Sender interface
type emailSender struct {
    host   string
    client *smtpClient
}

// Exported: satisfies the interface
func (e *emailSender) Send(to string, message string) error {
    return e.deliver(to, message)
}

// Unexported: internal implementation
func (e *emailSender) deliver(to string, msg string) error {
    // SMTP implementation details
    return nil
}
```

Callers get a `Sender` interface. They don't know or care that it's an `emailSender`. You can swap in an `smsSender` without changing any calling code. This is the **factory pattern** powered by visibility.

## Key takeaways for LLD

| Concept | Why it matters |
|---|---|
| Uppercase = exported, lowercase = unexported | The entire access control system — no keywords to remember |
| Constructor pattern (`New...`) | Your validation gate — ensures objects are created in a valid state |
| Unexported fields + exported methods | Encapsulation — control how state is read and modified |
| Package = boundary | Each package owns one concept, enforced by the compiler |
| No circular imports | Forces clean dependency graphs — good architecture by constraint |
| Return interfaces, accept interfaces | Hide implementation details, enable substitution |
| Don't stutter | `slot.New()` not `slot.NewSlot()` — the package name is context |
| `internal/` for true privacy | When you need module-level encapsulation beyond package boundaries |

## Exercise

Write the code yourself, then paste it back for review.

**Hotel room booking system:** Model a hotel booking system that demonstrates package organization and visibility.

Put everything in a single package for now (you'll split it into multiple packages in OOP topics), but use visibility correctly:

- `RoomType` enum (Unknown, Standard, Deluxe, Suite) with `String()` and `IsValid()`
- `Room` struct with unexported fields (`id`, `roomType`, `pricePerNight`, `isAvailable`) and a `NewRoom` constructor that validates the room type and rejects non-positive prices. Exported getter methods for all fields.
- `Guest` struct with unexported fields (`id`, `name`, `email`) and a `NewGuest` constructor that rejects empty names. Exported getters.
- `Booking` struct with unexported fields (`id`, `guest`, `room`, `checkIn`, `checkOut`, `totalPrice`) and a `NewBooking` constructor that validates: room must be available, check-out must be after check-in. It should calculate `totalPrice` based on nights times price per night, and mark the room as unavailable. Exported getters.
- `Hotel` struct with unexported fields (`name`, `rooms`, `bookings`) and a `NewHotel` constructor. Methods:
  - `AddRoom(room *Room)` — adds a room
  - `AvailableRooms(roomType RoomType) []*Room` — returns available rooms of a given type
  - `BookRoom(guest *Guest, roomType RoomType, checkIn, checkOut time.Time) (*Booking, error)` — finds the first available room of the requested type and books it
  - `CancelBooking(bookingID string) error` — cancels a booking and makes the room available again
  - unexported helper `generateID() string` — generates a simple ID (can be a counter or random string)
- In `main()`, create a hotel with several rooms of different types, create guests, make bookings, try to overbook, cancel a booking and rebook — demonstrate the visibility rules in action

The key learning: no one outside this package can directly set `room.isAvailable = true` or modify `booking.totalPrice`. All state changes go through methods that enforce your business rules.
