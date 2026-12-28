# Topic 03: Observer Pattern

## What it is

The Observer pattern defines a **one-to-many dependency between objects so that when one object changes state, all its dependents are notified and updated automatically**.

The core idea: a **subject** (also called publisher) maintains a list of **observers** (also called subscribers). When something notable happens inside the subject, it loops through that list and calls a notification method on each observer. The subject never needs to know what any observer does with the notification — it just broadcasts.

This pattern shows up everywhere: event systems, real-time dashboards, notification pipelines, audit logging, reactive UIs. If you have one thing that changes and multiple things that need to react, the Observer pattern is the tool.

## The problem it solves

You have a component that changes state, and multiple other components need to react to that change. Without Observer, the publisher reaches out to each consumer directly:

```go
func (o *OrderService) PlaceOrder(order Order) {
    o.repo.Save(order)

    // Now notify everyone who cares
    emailService.SendConfirmation(order.UserEmail, order)
    inventoryService.DeductStock(order.Items)
    analyticsService.TrackOrderEvent(order)
    pushService.Notify(order.UserID, "Your order was placed!")
}
```

This creates four problems:

1. **Tight coupling** — `OrderService` now imports and depends on four unrelated services
2. **OCP violation** — adding a "loyalty points" service means editing `PlaceOrder`
3. **SRP violation** — `OrderService` is responsible for order logic *and* for knowing who cares about orders
4. **Untestable** — testing order placement requires stubbing four external services

The problem: **the publisher is coupled to its consumers**.

## How it solves it

Define an interface for anything that wants to be notified:

```go
type OrderObserver interface {
    OnOrderPlaced(order Order)
}
```

The subject maintains a list of observers and exposes methods to manage that list:

```go
type OrderService struct {
    repo      OrderRepository
    observers []OrderObserver
}

func (o *OrderService) Subscribe(observer OrderObserver) {
    o.observers = append(o.observers, observer)
}

func (o *OrderService) Unsubscribe(observer OrderObserver) {
    updated := make([]OrderObserver, 0, len(o.observers))
    for _, obs := range o.observers {
        if obs != observer {
            updated = append(updated, obs)
        }
    }
    o.observers = updated
}

func (o *OrderService) notify(order Order) {
    for _, obs := range o.observers {
        obs.OnOrderPlaced(order)
    }
}

func (o *OrderService) PlaceOrder(order Order) {
    o.repo.Save(order)
    o.notify(order)   // broadcast — OrderService doesn't know or care who's listening
}
```

Each consumer implements the observer interface independently:

```go
type EmailNotifier struct {
    smtp SMTPClient
}

func (e *EmailNotifier) OnOrderPlaced(order Order) {
    e.smtp.Send(order.UserEmail, "Your order has been placed!")
}

type InventoryService struct {
    stock map[string]int
}

func (i *InventoryService) OnOrderPlaced(order Order) {
    for _, item := range order.Items {
        i.stock[item.SKU] -= item.Qty
    }
}

type AnalyticsService struct{}

func (a *AnalyticsService) OnOrderPlaced(order Order) {
    fmt.Printf("ANALYTICS: order %s tracked\n", order.ID)
}
```

At the composition root, wire them together:

```go
orderSvc := NewOrderService(repo)
orderSvc.Subscribe(&EmailNotifier{smtp: smtpClient})
orderSvc.Subscribe(&InventoryService{stock: stockMap})
orderSvc.Subscribe(&AnalyticsService{})

// PlaceOrder now notifies all three — OrderService knows nothing about any of them
orderSvc.PlaceOrder(order)
```

Adding a loyalty points service means creating one new struct and one `Subscribe` call. `PlaceOrder` and all existing observers stay untouched.

### Push vs pull

There are two styles of notification:

**Push** (shown above) — the subject passes the full event data to each observer. Observers get everything they need immediately but are coupled to the event shape.

```go
type OrderObserver interface {
    OnOrderPlaced(order Order)   // subject pushes the data
}
```

**Pull** — the subject passes only a reference to itself (or nothing). Observers call back to fetch only what they need.

```go
type OrderObserver interface {
    OnOrderPlaced(subject *OrderService)   // observer pulls what it needs
}

func (e *EmailNotifier) OnOrderPlaced(subject *OrderService) {
    latest := subject.GetLatestOrder()
    e.smtp.Send(latest.UserEmail, "Your order has been placed!")
}
```

**Use push** when: observers always need the same event data and you want them fully decoupled from the subject type.

**Use pull** when: different observers need different subsets of data, or the event data is expensive to compute for everyone upfront.

For LLD interviews, **push is the default** — it's simpler and more commonly expected.

## The structure

```
  ┌───────────────────────────────────┐
  │             Subject               │
  │  - observers []Observer           │
  │  + Subscribe(o Observer)          │
  │  + Unsubscribe(o Observer)        │
  │  + notify()          ─────────────┼──► calls Update() on each observer
  │  + DoWork()                       │
  └───────────────────────────────────┘
                    │
                    │ notifies
                    ▼
  ┌──────────────────────────┐
  │      <<interface>>       │
  │        Observer          │
  │  + Update(event Event)   │   ← notification contract
  └──────────────────────────┘
                    ▲
       ┌────────────┼────────────┐
       │            │            │
  ┌─────────┐ ┌─────────┐ ┌─────────┐
  │ConcreteA│ │ConcreteB│ │ConcreteC│   ← one per consumer
  └─────────┘ └─────────┘ └─────────┘
```

**Roles:**
- **Subject** — holds the observer list; calls `notify` when its state changes; exposes `Subscribe`/`Unsubscribe`
- **Observer interface** — the notification contract all consumers implement
- **Concrete observers** — react to notifications in their own way; know nothing about other observers or the subject's internals

## When to use

Ask: "Does a change in one component need to trigger reactions in several other components?"

If yes, and those components shouldn't be hardcoded into the first one, Observer is the right tool.

| Signal | Example |
|---|---|
| One event needs to fan out to multiple independent consumers | Order placed → email, inventory, analytics |
| The set of consumers is not fixed at compile time | Plugins, subscriptions, dynamic dashboards |
| You want consumers to be added/removed without changing the publisher | Feature flagging a new observer |
| Consumers need to be tested in isolation from the publisher | Test `EmailNotifier` without constructing `OrderService` |

| Problem | Subject | Observer interface |
|---|---|---|
| Order system | `OrderService` | `OrderObserver` |
| Stock market feed | `StockTicker` | `StockObserver` |
| Ride-hailing trip updates | `TripService` | `TripEventListener` |
| User account events | `UserService` | `UserEventHandler` |
| Sensor monitoring | `TemperatureSensor` | `SensorObserver` |

## Common mistakes

| Mistake | Why it's a problem | Fix |
|---|---|---|
| Subject calls observers synchronously in hot paths | A slow observer blocks the subject and all subsequent observers | For performance-sensitive paths, dispatch notifications in goroutines or via a channel; document the trade-off |
| No `Unsubscribe` method | Observers that are no longer needed stay in the list forever — memory leak and spurious calls | Always provide both `Subscribe` and `Unsubscribe` |
| Subject exposes its observer slice directly | External code can mutate the list unsafely | Keep the slice private; manage it only through `Subscribe`/`Unsubscribe` |
| Observer holds a strong reference back to the subject | Circular dependency; makes it hard to garbage-collect either | Observer should depend only on the event data, not on the subject type |
| One giant `Update(eventType string, data interface{})` method | Type-unsafe; observers must cast `data` and handle irrelevant event types | Use a typed event struct, or define separate observer interfaces per event type |
| Panic inside one observer crashes the whole notification loop | One bad observer kills all subsequent ones | Recover panics inside the notify loop, or handle errors per observer |

## Exercises

**Exercise 1 — Stock price alerts:**

Build a stock price monitoring system:

- `StockObserver` interface with one method: `OnPriceChange(ticker string, newPrice float64)`
- `StockTicker` struct — has `ticker string` and `price float64`; holds a list of observers
  - `Subscribe(o StockObserver)` and `Unsubscribe(o StockObserver)`
  - `SetPrice(price float64)` — updates the price and notifies all observers
- Two concrete observers:
  - `AlertObserver` — has `threshold float64`; prints `"ALERT: <ticker> crossed <threshold> at <price>"` only when the new price exceeds the threshold
  - `LogObserver` — prints every price change: `"LOG: <ticker> = <price>"`
- Write tests that verify:
  - `LogObserver` is called on every `SetPrice`
  - `AlertObserver` fires only when the threshold is crossed
  - After `Unsubscribe`, an observer no longer receives notifications

**Exercise 2 — Event bus:**

Build a simple typed event bus:

- Define two event types: `UserSignedUp{UserID string, Email string}` and `OrderPlaced{OrderID string, UserID string, Total float64}`
- `EventBus` struct — holds separate observer lists for each event type
  - `SubscribeSignUp(h func(UserSignedUp))`
  - `SubscribeOrder(h func(OrderPlaced))`
  - `PublishSignUp(e UserSignedUp)` and `PublishOrder(e OrderPlaced)`
- Register two handlers for `UserSignedUp`: one that prints a welcome message, one that prints an analytics log
- Register one handler for `OrderPlaced`: prints an invoice summary
- Write tests that verify:
  - Publishing `UserSignedUp` calls both handlers
  - Publishing `OrderPlaced` calls only the order handler, not the signup handlers

**Exercise 3 — Notification center:**

Build an order notification system that mirrors the README example:

- `Order` struct — `ID string`, `UserEmail string`, `Items []OrderItem` where `OrderItem` has `SKU string` and `Qty int`
- `OrderObserver` interface: `OnOrderPlaced(order Order)`
- `OrderService` — holds a list of observers; `Subscribe`, `Unsubscribe`, and `PlaceOrder(order Order)`
- Three concrete observers:
  - `EmailNotifier` — prints `"Email sent to <email>: Order <ID> confirmed"`
  - `InventoryObserver` — holds `stock map[string]int`; deducts quantities on each order
  - `AuditLogger` — holds `[]string`; appends a log entry for every order placed
- Write tests that verify:
  - All three observers are called when `PlaceOrder` is invoked
  - `InventoryObserver` correctly deducts stock after the order
  - `AuditLogger` accumulates one entry per order
  - Unsubscribing `AuditLogger` stops it from receiving further orders
