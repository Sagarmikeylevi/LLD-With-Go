# Topic 03: Polymorphism

## What it is

Polymorphism means **"same call, different behavior"** — you call the same method on different types and each type responds in its own way. A `Shape` interface with an `Area()` method returns different results for `Circle` vs `Rectangle`. Same method signature, different logic.

In classical OOP, polymorphism comes in multiple forms: method overriding, method overloading, operator overloading. Go has **none of those**. Go has exactly one form of polymorphism: **interface-based (subtype) polymorphism**. A function accepts an interface, and any type satisfying that interface can be passed in — each executing its own implementation. This simplicity is a feature.

## Why it matters in LLD

Polymorphism solves a specific design problem: **how to handle variation without conditionals**.

### Without polymorphism — the `if/else` disaster

```go
func CalculatePrice(vehicleType string, duration time.Duration) float64 {
    if vehicleType == "car" {
        return duration.Hours() * 10
    } else if vehicleType == "bike" {
        return duration.Hours() * 5
    } else if vehicleType == "truck" {
        return duration.Hours() * 20
    }
    return 0
}
```

Problems with this:
1. **Adding a new vehicle type** means editing this function — and every other function that switches on vehicle type
2. **Multiple dimensions of variation** (vehicle type x pricing model x time of day) create nested `if/else` nightmares
3. **Testing** requires testing every branch in every function that has these switches
4. **Violates Open/Closed Principle** — you modify existing code instead of extending

### With polymorphism — variation through types

```go
type Vehicle interface {
    Type() string
    BaseRate() float64
}

type Car struct{}
func (c Car) Type() string       { return "car" }
func (c Car) BaseRate() float64  { return 10.0 }

type Bike struct{}
func (b Bike) Type() string      { return "bike" }
func (b Bike) BaseRate() float64 { return 5.0 }

// No if/else — the vehicle knows its own rate
func CalculatePrice(v Vehicle, duration time.Duration) float64 {
    return v.BaseRate() * duration.Hours()
}
```

Adding a `Truck` type? Create a new struct, implement `Type()` and `BaseRate()`. `CalculatePrice` doesn't change. Nothing existing changes.

## How it works in Go

Go interfaces are satisfied **implicitly**. There is no `implements` keyword. If a struct has all the methods an interface requires, it satisfies that interface automatically:

```go
type PricingStrategy interface {
    Calculate(baseRate float64, duration time.Duration) float64
}

// FlatRate satisfies PricingStrategy — it has Calculate with the right signature
type FlatRate struct{ rate float64 }
func (f FlatRate) Calculate(_ float64, _ time.Duration) float64 {
    return f.rate
}

// HourlyRate also satisfies PricingStrategy
type HourlyRate struct{}
func (h HourlyRate) Calculate(baseRate float64, d time.Duration) float64 {
    return baseRate * d.Hours()
}
```

Any function accepting `PricingStrategy` works with both `FlatRate` and `HourlyRate` — and with any future type that implements `Calculate`.

## Polymorphism patterns in LLD

### Pattern 1: Strategy via interface

The most common use in LLD. Different algorithms behind the same interface:

```go
type PricingStrategy interface {
    Calculate(baseRate float64, duration time.Duration) float64
}

type FlatRate struct{ rate float64 }
func (f FlatRate) Calculate(_ float64, _ time.Duration) float64 {
    return f.rate
}

type HourlyRate struct{}
func (h HourlyRate) Calculate(baseRate float64, d time.Duration) float64 {
    return baseRate * d.Hours()
}

type PeakRate struct{ multiplier float64 }
func (p PeakRate) Calculate(baseRate float64, d time.Duration) float64 {
    return baseRate * d.Hours() * p.multiplier
}
```

The parking lot holds a `PricingStrategy` and calls `Calculate`. It doesn't know which one it has. You can swap strategies at runtime.

### Pattern 2: Polymorphic collections

A slice of interface values — each element has the same interface but different behavior:

```go
type Notifier interface {
    Send(userID, message string) error
}

// A notification service that broadcasts through multiple channels
type AlertService struct {
    notifiers []Notifier
}

func (a *AlertService) Broadcast(userID, msg string) {
    for _, n := range a.notifiers {
        n.Send(userID, msg)  // each notifier does its own thing
    }
}
```

One loop handles email, SMS, push — anything. Adding a new notification channel means creating a new struct that satisfies `Notifier` and appending it to the slice.

### Pattern 3: Polymorphic fields

A struct holds an interface field, and behavior changes based on what's injected:

```go
type ParkingLot struct {
    pricing PricingStrategy  // could be FlatRate, HourlyRate, PeakRate
    floors  []*Floor
}

func NewParkingLot(floors []*Floor, pricing PricingStrategy) *ParkingLot {
    return &ParkingLot{floors: floors, pricing: pricing}
}
```

The same `ParkingLot` struct behaves differently based on what pricing strategy was injected. The struct is the same; the behavior varies. That's polymorphism through composition.

### Pattern 4: Factory + polymorphism

Factories produce different types behind a common interface:

```go
func NewVehicle(vehicleType string) (Vehicle, error) {
    switch vehicleType {
    case "car":
        return &Car{}, nil
    case "bike":
        return &Bike{}, nil
    case "truck":
        return &Truck{}, nil
    default:
        return nil, fmt.Errorf("unknown vehicle type: %s", vehicleType)
    }
}
```

The `switch` lives in **one place** — the factory. Everywhere else, code works with the `Vehicle` interface and never switches on type. This is the right place for a type switch: at the boundary where external input becomes a typed value.

## The "one switch" rule

This is a practical rule for LLD designs:

> **A type switch on a polymorphic type should appear in exactly one place: the factory that creates it.**

If you see `switch vehicle.Type()` scattered across your codebase — in pricing, in parking, in display logic — polymorphism isn't being used properly. Each of those switches should be a method on the interface that each type implements differently.

**Smell:** You wrote a new type and had to edit 5 existing functions to add a case for it.

**Fix:** Those 5 functions should call an interface method. The new type implements the method. Existing code doesn't change.

## Polymorphism vs type assertions

Type assertions (`v.(*Car)`) go in the **opposite** direction of polymorphism — they unbox the abstraction and grab the concrete type. That's sometimes necessary, but it's a design smell in domain logic:

```go
// Bad — why do you have an interface if you're checking the concrete type?
func ParkVehicle(v Vehicle, spot *Spot) error {
    switch v.(type) {
    case *Car:
        if spot.Size() < Medium {
            return errors.New("spot too small for car")
        }
    case *Truck:
        if spot.Size() < Large {
            return errors.New("spot too small for truck")
        }
    }
    // ...
}

// Good — let the vehicle know its own requirements
type Vehicle interface {
    Type() string
    MinSpotSize() SpotSize
}

func ParkVehicle(v Vehicle, spot *Spot) error {
    if spot.Size() < v.MinSpotSize() {
        return fmt.Errorf("spot too small for %s", v.Type())
    }
    // ...
}
```

The second version: add a `Bus` type, implement `MinSpotSize()`, done. No existing code changes.

## When polymorphism is wrong

Not every variation needs an interface:

- **One or two simple cases** — a plain `if` is fine. Don't create an interface hierarchy for `isAdmin` vs `isUser`.
- **The variation is in data, not behavior** — if every vehicle does the same logic with different numbers (rate, size), a single struct with config fields might be simpler than 5 types.

```go
// Maybe overkill — three types that only differ by a number
type Car struct{}
func (c Car) BaseRate() float64 { return 10 }

type Bike struct{}
func (b Bike) BaseRate() float64 { return 5 }

// Simpler — one type, different values
type Vehicle struct {
    typeName string
    baseRate float64
    minSpot  SpotSize
}
```

Use polymorphism when types have **different logic**, not just different data.

## Common mistakes

| Mistake | Why it's wrong | Fix |
|---|---|---|
| Type switches scattered across the codebase | Defeats the purpose of polymorphism | Move behavior into interface methods, switch only in factories |
| Interface with one implementation | Abstraction without benefit | Start concrete, add interface when second type arrives |
| Checking concrete type in domain logic | Couples code to specific implementations | Add a method to the interface that each type implements |
| Using polymorphism for data-only variation | Unnecessary type explosion | Use one struct with configurable fields |
| Fat interfaces | Hard to implement, hard to mock | Keep interfaces to 1-3 methods per responsibility |

## Key takeaways

| Concept | In practice |
|---|---|
| Same call, different behavior | Interface methods dispatched to the right implementation |
| Implicit satisfaction | No `implements` keyword — matching methods are enough |
| Eliminates conditionals | Replace scattered `if/switch` on type with interface methods |
| The "one switch" rule | Type switches belong in factories, nowhere else |
| Strategy pattern | Different algorithms behind one interface |
| Polymorphic collections | `[]Interface` — one loop handles all types |
| Polymorphic fields | Struct behavior changes based on injected interface |
| When NOT to use | Data-only variation, trivial 2-case logic |

## Exercises

**Exercise 1 — Vehicle pricing without conditionals:**

Build a parking pricing system where polymorphism eliminates all type switches in the pricing logic:

- Define a `Vehicle` interface: `Type() string`, `BaseRate() float64`, `MinSpotSize() SpotSize` (define `SpotSize` as an `int` type with constants `Small`, `Medium`, `Large`)
- Implement three vehicle types: `Car`, `Bike`, `Truck` — each with different rates and spot requirements
- Define a `PricingStrategy` interface: `Calculate(baseRate float64, duration time.Duration) float64`
- Implement two strategies: `HourlyPricing` and `FlatPricing`
- Write a `CalculateFee(v Vehicle, d time.Duration, s PricingStrategy) float64` function — no `if/else` on vehicle type anywhere
- Write a test that proves adding a new vehicle type requires zero changes to `CalculateFee` or any strategy

**Exercise 2 — Payment processor:**

Design a payment system using polymorphism:

- Define a `PaymentMethod` interface: `Pay(amount float64) error`, `Name() string`
- Implement `CreditCard`, `UPI`, and `Wallet` — each with its own validation rules (e.g., wallet checks sufficient balance, credit card validates card number length)
- Create a `Checkout` struct that accepts a `PaymentMethod` and has a method `Process(amount float64) error`
- `Checkout` should work identically regardless of which payment method is injected
- Write table-driven tests for each payment method's validation, and one test proving `Checkout` is polymorphic (same code path, different payment types)
