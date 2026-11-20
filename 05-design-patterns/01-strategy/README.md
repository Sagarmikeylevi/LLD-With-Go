# Topic 01: Strategy Pattern

## What it is

The Strategy pattern defines a **family of algorithms, encapsulates each one, and makes them interchangeable**. The caller selects which algorithm to use at runtime without changing the code that uses it.

The core idea: extract the part that varies (the algorithm) behind an interface. Swap implementations freely. The context — the struct that uses the algorithm — never needs to change.

This is the most common pattern in LLD interviews. It shows up everywhere: payment methods, sorting strategies, pricing rules, discount calculation, route selection. If you learn one pattern, learn this one.

## The problem it solves

You have a system where one step in a process can be done in multiple ways, and the choice of which way may change at runtime or vary by context.

Consider an order system that applies discounts:

```go
func (o *OrderService) CalculateDiscount(order Order, customerType string) float64 {
    if customerType == "regular" {
        return order.Total * 0.05
    } else if customerType == "premium" {
        return order.Total * 0.15
    } else if customerType == "vip" {
        return order.Total * 0.25
    }
    return 0
}
```

This violates OCP — every new discount type means editing this function. It also violates SRP — the order service now knows about every discount algorithm. And it's untestable in isolation: you can't test the VIP discount logic without constructing an `OrderService`.

The problem: **the algorithm (discount calculation) is hardcoded into the caller**.

## What it looks like in Go

Define an interface for the algorithm:

```go
type DiscountStrategy interface {
    Calculate(total float64) float64
}
```

Implement each variant as its own struct:

```go
type NoDiscount struct{}

func (n NoDiscount) Calculate(total float64) float64 {
    return 0
}

type PercentageDiscount struct {
    Percent float64
}

func (p PercentageDiscount) Calculate(total float64) float64 {
    return total * (p.Percent / 100)
}

type FlatDiscount struct {
    Amount float64
}

func (f FlatDiscount) Calculate(total float64) float64 {
    if f.Amount > total {
        return total
    }
    return f.Amount
}
```

The context holds the strategy as an interface:

```go
type OrderService struct {
    discount DiscountStrategy
}

func NewOrderService(discount DiscountStrategy) *OrderService {
    return &OrderService{discount: discount}
}

func (o *OrderService) FinalPrice(total float64) float64 {
    return total - o.discount.Calculate(total)
}
```

The caller decides which strategy to use:

```go
// Regular customer — 5% off
svc := NewOrderService(PercentageDiscount{Percent: 5})
fmt.Println(svc.FinalPrice(100)) // 95

// VIP customer — flat $20 off
svc = NewOrderService(FlatDiscount{Amount: 20})
fmt.Println(svc.FinalPrice(100)) // 80

// No discount
svc = NewOrderService(NoDiscount{})
fmt.Println(svc.FinalPrice(100)) // 100
```

Adding a new discount type — say, "buy 2 get 1 free" — means adding a new struct that implements `DiscountStrategy`. Nothing else changes.

## Strategy vs a plain function

In Go, you can also pass a function instead of an interface when the strategy is stateless and simple:

```go
type DiscountFunc func(total float64) float64

type OrderService struct {
    discount DiscountFunc
}
```

Use a function when:
- The strategy has no state
- There is only one method in the interface
- You want less boilerplate

Use an interface when:
- The strategy carries configuration (like `PercentageDiscount{Percent: 5}`)
- You need to store or pass multiple strategies together
- You want to identify the strategy type at runtime

For LLD interviews, **the interface form is expected** because it's explicit, extensible, and demonstrably a named pattern.

## How to spot where Strategy applies

Ask: "Is there a step in this process that can be done in more than one way?"

If yes, that step is a candidate for Strategy.

| Problem | Variable step | Strategy interface |
|---|---|---|
| Parking lot | Pricing (hourly, daily, flat) | `PricingStrategy` |
| Payment system | Payment method (card, UPI, wallet) | `PaymentStrategy` |
| Sorting system | Sort algorithm (quicksort, mergesort) | `SortStrategy` |
| Navigation app | Route type (fastest, shortest, scenic) | `RouteStrategy` |
| Logger | Output destination (file, console, remote) | `LogStrategy` |
| Splitwise | Split type (equal, percentage, exact) | `SplitStrategy` |

If you see an `if/else` or `switch` that selects between algorithms, that's Strategy waiting to be extracted.

## The structure

```
         ┌──────────────────┐
         │   <<interface>>  │
         │  SomeStrategy    │
         │  + Execute()     │
         └──────────────────┘
                  ▲
       ┌──────────┼──────────┐
       │          │          │
  ┌────────┐ ┌────────┐ ┌────────┐
  │ConcreteA│ │ConcreteB│ │ConcreteC│
  └────────┘ └────────┘ └────────┘

  ┌──────────────────────────┐
  │        Context           │
  │  - strategy SomeStrategy │
  │  + DoWork()              │
  └──────────────────────────┘
```

- **Strategy interface** — declares the algorithm contract
- **Concrete strategies** — implement the interface, one per variant
- **Context** — holds a strategy, delegates the variable step to it

## Common mistakes

| Mistake | Why it's a problem | Fix |
|---|---|---|
| Making strategy methods accept too many parameters | Strategies become tightly coupled to the context's internals | Pass only what the algorithm needs; extract a small input type if needed |
| Using strategy when there's only one variant | Unnecessary abstraction — YAGNI | Add the interface when the second variant appears |
| Putting strategy selection logic in the context | Context ends up with the same `if/else` you were trying to remove | Move selection to the caller or a factory |
| Stateful strategies shared across goroutines | Race conditions if strategy holds mutable state | Make strategies stateless, or document that they are not safe for concurrent use |
| Naming the interface after a specific algorithm | `SortStrategy` is fine; `QuickSortStrategy` as an interface name is not | Name the interface after the role, not the implementation |

## Key takeaways

| Concept | What it means |
|---|---|
| Encapsulate what varies | The algorithm changes; the context stays the same |
| Program to an interface | Context depends on `DiscountStrategy`, not `PercentageDiscount` |
| Open for extension, closed for modification | New strategy = new struct, no edits to existing code |
| Replaces conditionals | An `if/else` or `switch` on algorithm type is a Strategy smell |
| Composable | A context can hold multiple strategies for different steps |

## Exercises

**Exercise 1 — Payment processor:**

Build a payment processing system with the Strategy pattern:

- `PaymentStrategy` interface with a single method: `Pay(amount float64) error`
- Three concrete strategies:
  - `CreditCardPayment` — has `cardNumber string`; `Pay` prints "Paid $X via credit card ending in XXXX" (last 4 digits)
  - `UPIPayment` — has `upiID string`; `Pay` prints "Paid $X via UPI to <upiID>"
  - `WalletPayment` — has `balance float64`; `Pay` deducts from balance, returns an error if balance is insufficient
- `Checkout` struct — has `strategy PaymentStrategy`; has a `ProcessPayment(amount float64) error` method
- Write a test that verifies:
  - `WalletPayment` returns an error when balance is too low
  - `WalletPayment` succeeds and deducts the correct balance when funds are sufficient
  - `Checkout` delegates to whichever strategy it holds

**Exercise 2 — Sorting context:**

Build a sorting context that sorts `[]int` using a swappable strategy:

- `SortStrategy` interface: `Sort(data []int) []int`
- Two implementations:
  - `BubbleSort` — implement bubble sort
  - `InsertionSort` — implement insertion sort
- `Sorter` struct — holds a `SortStrategy`, has a `Sort(data []int) []int` method
- Write tests that verify both strategies produce a correctly sorted slice
- Bonus: make `Sorter` accept a `[]int` and return a new sorted slice rather than sorting in place, so the original is not mutated

**Exercise 3 — Discount engine:**

Build on the discount example from this README:

- Keep `DiscountStrategy` interface and the three implementations (`NoDiscount`, `PercentageDiscount`, `FlatDiscount`)
- Add a fourth: `BuyXGetYFree` — has `buyQty int` and `freeQty int`; given a unit price and quantity, the discount is the value of the free items. `Calculate` takes the total but also needs quantity — think about how to handle this cleanly (hint: make `BuyXGetYFree` store the unit price and quantity, set at construction time)
- Add an `OrderService` that holds a `DiscountStrategy` and a `TaxStrategy` interface: `ApplyTax(total float64) float64`
- Implement `GSTTax{Rate float64}` and `NoTax{}`
- `FinalPrice(subtotal float64) float64` applies discount first, then tax
- Write a test with a table of cases covering all discount and tax combinations
