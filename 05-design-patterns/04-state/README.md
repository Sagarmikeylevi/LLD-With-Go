# Topic 04: State Pattern

## What it is

The State pattern allows an object to **alter its behavior when its internal state changes**. Rather than using large `if/else` or `switch` blocks that check a status field on every operation, each state's behavior is encapsulated in its own struct. The object appears to change its class as it transitions between states.

The core idea: define an interface for all state-dependent operations. Implement that interface once per concrete state. The **context** — the struct that *has* a state — holds a reference to the current state object and delegates all state-sensitive work to it. Transitioning means swapping the current state object.

This pattern shows up in order pipelines, document approval workflows, vending machines, game characters, protocol handlers, ATMs, and anywhere an object moves through a defined lifecycle.

## The problem it solves

You have an object whose behavior depends on what phase it is currently in. Without State, you end up checking that phase in every method:

```go
func (o *Order) Confirm() error {
    if o.status == "pending" {
        o.status = "confirmed"
        return nil
    } else if o.status == "confirmed" {
        return errors.New("order already confirmed")
    } else if o.status == "shipped" {
        return errors.New("order already shipped")
    } else if o.status == "cancelled" {
        return errors.New("cannot confirm a cancelled order")
    }
    return errors.New("unknown status")
}

func (o *Order) Cancel() error {
    if o.status == "pending" {
        o.status = "cancelled"
        return nil
    } else if o.status == "confirmed" {
        o.status = "cancelled"
        return nil
    } else if o.status == "shipped" {
        return errors.New("cannot cancel a shipped order")
    } else if o.status == "cancelled" {
        return errors.New("order already cancelled")
    }
    return errors.New("unknown status")
}

func (o *Order) Ship() error {
    // another full if/else block checking every status...
}
```

This creates four problems:

1. **Duplicated conditionals** — every method re-checks the same statuses; adding a new status means updating every method
2. **SRP violation** — `Order` is responsible for domain logic *and* for encoding every legal transition per status in every method
3. **OCP violation** — adding a `"processing"` status requires editing `Confirm`, `Ship`, `Cancel`, and any future method
4. **State logic is scattered** — to understand what a confirmed order can do, you have to scan every method on the struct

The problem: **state-specific behavior is spread across all methods rather than organized by state**.

## How it solves it

Define an interface for all state-dependent operations:

```go
type OrderState interface {
    Confirm(o *Order) error
    Ship(o *Order)    error
    Deliver(o *Order) error
    Cancel(o *Order)  error
}
```

Each concrete state implements that interface and encodes only *its own* valid transitions:

```go
type PendingState struct{}

func (p *PendingState) Confirm(o *Order) error {
    o.SetState(&ConfirmedState{})
    return nil
}

func (p *PendingState) Ship(o *Order) error {
    return errors.New("cannot ship a pending order")
}

func (p *PendingState) Deliver(o *Order) error {
    return errors.New("cannot deliver a pending order")
}

func (p *PendingState) Cancel(o *Order) error {
    o.SetState(&CancelledState{})
    return nil
}
```

```go
type ConfirmedState struct{}

func (c *ConfirmedState) Confirm(o *Order) error {
    return errors.New("order already confirmed")
}

func (c *ConfirmedState) Ship(o *Order) error {
    o.SetState(&ShippedState{})
    return nil
}

func (c *ConfirmedState) Deliver(o *Order) error {
    return errors.New("cannot deliver before shipping")
}

func (c *ConfirmedState) Cancel(o *Order) error {
    o.SetState(&CancelledState{})
    return nil
}
```

The `Order` context holds the current state and delegates every call to it:

```go
type Order struct {
    id    string
    state OrderState
}

func NewOrder(id string) *Order {
    return &Order{id: id, state: &PendingState{}}
}

func (o *Order) SetState(s OrderState) { o.state = s }

func (o *Order) Confirm() error  { return o.state.Confirm(o) }
func (o *Order) Ship() error     { return o.state.Ship(o) }
func (o *Order) Deliver() error  { return o.state.Deliver(o) }
func (o *Order) Cancel() error   { return o.state.Cancel(o) }
```

All logic for what a shipped order can do now lives in one place:

```go
type ShippedState struct{}

func (s *ShippedState) Confirm(o *Order) error { return errors.New("order already confirmed") }
func (s *ShippedState) Ship(o *Order) error    { return errors.New("order already shipped") }
func (s *ShippedState) Deliver(o *Order) error {
    o.SetState(&DeliveredState{})
    return nil
}
func (s *ShippedState) Cancel(o *Order) error  { return errors.New("cannot cancel a shipped order") }
```

Adding a `ProcessingState` between confirmed and shipped means:
1. Create a new `ProcessingState` struct
2. Update `ConfirmedState.Ship` to transition to `ProcessingState` instead
3. Nothing else changes

### Who owns the transition?

In the example above, state structs call `o.SetState(...)` themselves — the **state** owns the transition. This is the most common approach: each state fully encodes what happens next, keeping transition logic close to the state that initiates it.

Alternatively, the **context** can own transitions: a state signals that it wants to transition (e.g., by returning a constant), and the context decides the next state from a table. This is useful when transition rules come from configuration or need to be changed without modifying state structs.

For LLD interviews, **state-driven transitions are the default** — they are simpler and self-contained.

## The structure

```
  ┌────────────────────────────────────┐
  │             Context                │
  │  - state State                     │   ← holds the current state
  │  + SetState(s State)               │
  │  + Action1()  ─────────────────────┼──► delegates to state.Action1(ctx)
  │  + Action2()  ─────────────────────┼──► delegates to state.Action2(ctx)
  └────────────────────────────────────┘
                    │
                    │ delegates to
                    ▼
  ┌──────────────────────────────────┐
  │          <<interface>>           │
  │             State                │
  │  + Action1(ctx *Context) error   │   ← one method per context operation
  │  + Action2(ctx *Context) error   │     that behaves differently by state
  └──────────────────────────────────┘
                    ▲
       ┌────────────┼────────────┐
       │            │            │
  ┌──────────┐ ┌──────────┐ ┌──────────┐
  │ StateA   │ │ StateB   │ │ StateC   │   ← one struct per distinct phase
  └──────────┘ └──────────┘ └──────────┘
     calls ctx.SetState(&StateB{}) to transition
```

**Roles:**
- **Context** — the object that "has" a state; exposes the public API; delegates all state-sensitive work to the current state object; exposes `SetState` so concrete states can trigger transitions
- **State interface** — declares one method per context operation that behaves differently depending on the current phase
- **Concrete states** — each struct handles one phase's logic; calls `ctx.SetState(...)` to move to the next state

## When to use

Ask: "Does this object have a lifecycle — a set of phases where the same actions mean different things?"

If yes, and multiple methods all have conditional logic checking the same phase field, State is the right tool.

| Signal | Example |
|---|---|
| The same action has different outcomes depending on the current phase | `Order.Cancel()` behaves differently when pending vs. shipped |
| Multiple methods repeat `if status == "X" … else if status == "Y"` | `Confirm`, `Ship`, and `Cancel` all branch on the same status |
| Adding a new phase requires editing many methods | Adding a `"processing"` status touches every method on the struct |
| Each phase has a focused set of legal operations | A vending machine in idle state only accepts coins — all other actions are invalid |

| Problem | Context | States |
|---|---|---|
| Order lifecycle | `Order` | `Pending`, `Confirmed`, `Shipped`, `Delivered`, `Cancelled` |
| Vending machine | `VendingMachine` | `Idle`, `HasCoin`, `Dispensing`, `OutOfStock` |
| Traffic light | `TrafficLight` | `Red`, `Yellow`, `Green` |
| Document workflow | `Document` | `Draft`, `UnderReview`, `Approved`, `Rejected`, `Published` |
| ATM machine | `ATM` | `Idle`, `HasCard`, `Authenticated`, `Dispensing` |
| Ride-hailing trip | `Trip` | `Requested`, `DriverAssigned`, `InProgress`, `Completed`, `Cancelled` |

## Common mistakes

| Mistake | Why it's a problem | Fix |
|---|---|---|
| State structs reference each other directly | `PendingState` importing `ConfirmedState` creates a web of dependencies between concrete types | States should only call `ctx.SetState(...)` with a new instance; the context is the only shared touchpoint |
| Making all state structs package-level singletons | Breaks down the moment a state needs to carry data (e.g., how much money was inserted in a vending machine) | Use singletons only for stateless states; use fresh instances when the state carries data |
| Giant state interface with every possible operation | Adding any new context operation forces every state struct to change | Keep the interface focused on operations that genuinely vary by state; put state-independent behavior as direct methods on the context |
| Duplicating transition logic in the context | A `switch` block on state type in the context re-introduces the same problem the pattern was solving | Each concrete state knows where it transitions to — let it call `ctx.SetState` |
| Using State when a simple boolean flag is enough | Overkill for `isActive` with one or two branches in a single method | Use State only when there are three or more states or when multiple methods branch on the same phase field |

## Exercises

**Exercise 1 — Vending machine:**

Build a vending machine with the State pattern:

- `VendingMachineState` interface with methods: `InsertCoin(v *VendingMachine) error`, `SelectProduct(v *VendingMachine) error`, `Dispense(v *VendingMachine) error`
- `VendingMachine` context — holds `state VendingMachineState` and `stock int`; exposes `InsertCoin()`, `SelectProduct()`, `Dispense()`, `SetState(s VendingMachineState)`, and `Stock() int`
- Four concrete states:
  - `IdleState` — `InsertCoin` transitions to `HasCoinState`; all other actions return an error
  - `HasCoinState` — `SelectProduct` transitions to `DispensingState`; `InsertCoin` returns `"coin already inserted"`; `Dispense` returns an error
  - `DispensingState` — `Dispense` decrements stock and transitions back to `IdleState` (or to `OutOfStockState` if stock hits 0); other actions return an error
  - `OutOfStockState` — all actions return an `"out of stock"` error
- Write tests that verify:
  - A full happy-path flow: `InsertCoin → SelectProduct → Dispense` succeeds and decrements stock
  - `SelectProduct` without inserting a coin returns an error
  - After stock hits 0, further operations return out-of-stock errors
  - `InsertCoin` when already in `HasCoinState` returns an error

**Exercise 2 — Document approval workflow:**

Build a document review system:

- `DocumentState` interface with methods: `Submit(d *Document) error`, `Approve(d *Document) error`, `Reject(d *Document) error`, `Publish(d *Document) error`
- `Document` context — holds `state DocumentState` and `title string`; exposes those four methods plus `SetState(s DocumentState)` and `StateName() string`
- Five concrete states: `DraftState`, `UnderReviewState`, `ApprovedState`, `RejectedState`, `PublishedState`
  - `DraftState` — `Submit` transitions to `UnderReviewState`; all other actions return an error
  - `UnderReviewState` — `Approve` transitions to `ApprovedState`; `Reject` transitions to `RejectedState`; others return an error
  - `ApprovedState` — `Publish` prints `"Document published: <title>"` and transitions to `PublishedState`; others return an error
  - `RejectedState` — `Submit` transitions back to `UnderReviewState` (re-submission); others return an error
  - `PublishedState` — all actions return `"document is already published"`
- Write tests that verify:
  - The happy path: `Submit → Approve → Publish` ends in `PublishedState`
  - Rejection and re-submission: `Submit → Reject → Submit → Approve` works
  - Invalid transitions return errors (e.g., calling `Approve` on a `DraftState` document)

**Exercise 3 — Traffic light:**

Build a traffic light controller:

- `LightState` interface with one method: `Next(t *TrafficLight)`
- `TrafficLight` context — holds `state LightState`; exposes `Change()` and `CurrentColor() string`
- Three concrete states: `RedState`, `GreenState`, `YellowState`
  - `RedState.Next` transitions to `GreenState` and prints `"Green — go"`
  - `GreenState.Next` transitions to `YellowState` and prints `"Yellow — slow down"`
  - `YellowState.Next` transitions to `RedState` and prints `"Red — stop"`
- `TrafficLight` starts in `RedState`
- Write tests that verify:
  - Three consecutive `Change()` calls cycle through Red → Green → Yellow → Red
  - `CurrentColor()` returns the correct string at each step
