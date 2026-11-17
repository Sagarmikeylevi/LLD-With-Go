# Topic 02: Open/Closed Principle (OCP)

## What it is

The Open/Closed Principle states: **a module should be open for extension but closed for modification**. You should be able to add new behavior to a system without changing the existing code that already works.

"Open for extension" means new functionality can be plugged in. "Closed for modification" means the existing, tested code doesn't need to be edited to accommodate that new functionality. The mechanism for achieving this in Go is **interfaces** — you define a contract, existing code depends on that contract, and new behavior is added by writing a new type that satisfies it.

OCP is not about never touching existing code again. Bug fixes, performance improvements, and genuine corrections are fine. The principle targets **feature additions** — when a new requirement arrives (support a new payment method, add a new notification channel, handle a new file format), you shouldn't need to crack open a working function and weave new `if/else` or `switch` branches into it.

## The problem OCP solves

Consider a discount calculator for an e-commerce system:

```go
type DiscountCalculator struct{}

func (d *DiscountCalculator) Calculate(customerType string, amount float64) float64 {
    switch customerType {
    case "regular":
        return amount * 0.05
    case "premium":
        return amount * 0.10
    case "vip":
        return amount * 0.20
    default:
        return 0
    }
}
```

This works for three customer types. Now the business adds a "corporate" tier with a 25% discount. You open `Calculate`, add a new case, and redeploy. Next month they add "student" with a 15% discount. You open it again. Every new customer type means:

1. **Modifying tested code** — the `switch` statement grows, and a typo in the new case can break existing cases
2. **Redeploying the entire module** — even though the "regular" and "premium" logic hasn't changed
3. **Merge conflicts** — if two developers add different customer types at the same time, they're both editing the same function
4. **Testing burden** — you have to re-test all existing cases every time you add a new one, because they share a function

The root cause: the `DiscountCalculator` is **closed for extension** — the only way to add behavior is to modify its internals.

## What OCP looks like in Go

Define an interface for the behavior that varies, then let each variant implement it:

```go
// The contract — any discount strategy must satisfy this
type DiscountStrategy interface {
    Calculate(amount float64) float64
}
```

```go
// Each customer type is its own implementation
type RegularDiscount struct{}

func (r *RegularDiscount) Calculate(amount float64) float64 {
    return amount * 0.05
}

type PremiumDiscount struct{}

func (p *PremiumDiscount) Calculate(amount float64) float64 {
    return amount * 0.10
}

type VIPDiscount struct{}

func (v *VIPDiscount) Calculate(amount float64) float64 {
    return amount * 0.20
}
```

```go
// The calculator depends on the interface, not concrete types
type DiscountCalculator struct {
    strategy DiscountStrategy
}

func (d *DiscountCalculator) Apply(amount float64) float64 {
    return d.strategy.Calculate(amount)
}
```

Now when "corporate" arrives, you write a new struct:

```go
type CorporateDiscount struct{}

func (c *CorporateDiscount) Calculate(amount float64) float64 {
    return amount * 0.25
}
```

**Zero modifications to `DiscountCalculator`, `RegularDiscount`, `PremiumDiscount`, or `VIPDiscount`.** The existing code is closed for modification. The system is open for extension — you extended it by adding a new type, not by editing an existing one.

## The interface is the hinge

OCP in Go revolves around interfaces. The interface is the **stable boundary** between the code that uses a behavior and the code that provides it.

```
┌──────────────────────┐         ┌─────────────────────┐
│   Existing code      │         │   New behavior       │
│   (closed for mod)   │────────▶│   (open for ext)     │
│                      │  uses   │                      │
│   Depends on the     │ ◀────── │   Implements the     │
│   interface only     │         │   interface           │
└──────────────────────┘         └─────────────────────┘
```

The existing code never imports, references, or knows about the new type. It only knows the interface. This is what makes it safe from modification — there's nothing to change because it never mentioned the concrete type in the first place.

## A more complete example: notification system

Suppose you have a system that sends notifications:

```go
// Without OCP — closed for extension
type Notifier struct{}

func (n *Notifier) Send(channel string, message string) error {
    switch channel {
    case "email":
        // send email
        fmt.Println("Email:", message)
        return nil
    case "sms":
        // send SMS
        fmt.Println("SMS:", message)
        return nil
    default:
        return fmt.Errorf("unknown channel: %s", channel)
    }
}
```

Every new channel (push notification, Slack, webhook) forces you to edit `Send`. With OCP:

```go
// The contract
type NotificationChannel interface {
    Send(message string) error
}
```

```go
// Implementations
type EmailChannel struct {
    To string
}

func (e *EmailChannel) Send(message string) error {
    fmt.Printf("Email to %s: %s\n", e.To, message)
    return nil
}

type SMSChannel struct {
    PhoneNumber string
}

func (s *SMSChannel) Send(message string) error {
    fmt.Printf("SMS to %s: %s\n", s.PhoneNumber, message)
    return nil
}
```

```go
// The notifier works with any channel — current or future
type Notifier struct {
    channels []NotificationChannel
}

func (n *Notifier) NotifyAll(message string) error {
    for _, ch := range n.channels {
        if err := ch.Send(message); err != nil {
            return err
        }
    }
    return nil
}
```

Adding Slack support? Write a `SlackChannel` struct that implements `NotificationChannel`. The `Notifier` struct, `EmailChannel`, and `SMSChannel` remain untouched.

## How to identify OCP violations

**1. Switch statements or if/else chains on a "type" field**

```go
switch paymentType {
case "credit_card": ...
case "paypal": ...
case "crypto": ...
}
```

If every new variant adds a new case to this switch, the function violates OCP. The fix: define an interface for the behavior, make each variant a separate type.

**2. Functions that take a string or enum to decide what to do**

```go
func Export(format string, data []byte) error {
    if format == "json" { ... }
    if format == "xml" { ... }
    if format == "csv" { ... }
}
```

The `format` parameter is a signal that the function is routing to different behaviors internally. Each behavior should be its own type behind an interface.

**3. "Every time we add X, we also have to modify Y"**

If adding a new payment method always requires editing `PaymentProcessor`, adding a new report format always requires editing `ReportGenerator`, or adding a new validation rule always requires editing `Validator` — these are OCP violations. The pattern is: **a change that should be additive forces a modification.**

**4. A file's git history shows repeated edits for the same structural reason**

If `processor.go` has ten commits like "add support for X", "add support for Y", "add support for Z" — where each commit adds a case to the same switch — the code is begging for an interface.

## OCP through function types

Go's first-class functions provide a lightweight alternative to interfaces when the contract is a single method:

```go
// Instead of an interface with one method...
type Formatter func(data []byte) (string, error)

// Each format is just a function
func FormatJSON(data []byte) (string, error) {
    return string(data), nil // simplified
}

func FormatCSV(data []byte) (string, error) {
    return "csv output", nil // simplified
}

// The consumer accepts the function type
func Export(data []byte, format Formatter) (string, error) {
    return format(data)
}
```

This is idiomatic Go for simple cases. Use an interface when the implementations need their own state (fields), or when the contract has multiple methods.

## When OCP doesn't apply

Not every `switch` statement is a violation. OCP targets **axes of change that repeat** — places where new variants are regularly added. Some distinctions:

| Situation | OCP needed? | Why |
|---|---|---|
| Payment methods (new ones added quarterly) | Yes | The variants grow over time; each addition shouldn't touch existing code |
| Boolean flag (`if enabled { ... }`) | No | There are only two states; this won't grow |
| HTTP method routing (`GET`, `POST`, etc.) | No | HTTP methods are a fixed, known set |
| Business rule that has three cases and hasn't changed in two years | Probably not | Stability suggests the cases are complete |
| Export formats (new ones requested regularly) | Yes | Clear pattern of growth; interface it |

The question: **will new variants of this behavior arrive in the future?** If yes, design for extension. If the set is fixed and stable, a simple `switch` is fine.

## Common mistakes

| Mistake | Why it's wrong | Fix |
|---|---|---|
| Premature abstraction — making everything an interface on day one | Adds complexity before you know what varies; you might pick the wrong abstraction boundary | Wait until you see the **second** variant, then extract the interface |
| Leaking concrete types through the interface | If the interface method returns `*EmailResult`, other implementations are forced into email's shape | Interface methods should use general types that all implementations can produce |
| Switch inside a factory is fine | A `switch` that **creates** the right implementation is not a violation — it's exactly where selection logic belongs | Don't confuse routing-to-create with routing-to-behave; factories are allowed to know about concrete types |
| Massive interfaces | An interface with 10 methods is hard for new types to implement, limiting extensibility | Keep interfaces small — one to three methods; split larger contracts |
| Ignoring OCP for genuinely stable code | Refactoring a stable three-case switch into an interface adds moving parts for no benefit | Apply OCP where variants **actually grow**; leave stable code alone |
| Confusing OCP with "never edit code" | OCP is about feature additions, not bug fixes or refactors | You can still fix bugs and improve existing code |

## Key takeaways

| Concept | What it means |
|---|---|
| Open for extension | New behavior can be added by writing new code (new types, new implementations) |
| Closed for modification | Existing working code doesn't need to change when new behavior is added |
| Interfaces are the mechanism | In Go, the interface is the stable contract that enables extension without modification |
| Switch/if-else on type = smell | A growing switch that dispatches by variant type is the classic OCP violation |
| Function types work too | For single-method contracts, a `func` type is idiomatic Go and satisfies OCP |
| Don't abstract prematurely | Extract an interface when you see the **second** variant, not the first |
| Factories can use switch | A factory that selects which implementation to create is not an OCP violation |
| OCP targets growth axes | Apply it where new variants arrive regularly; leave stable, fixed sets alone |

## Exercises

**Exercise 1 — Shape area calculator:**

Build a system that calculates the total area of a collection of shapes:

- Define a `Shape` interface with an `Area() float64` method
- Implement three shapes: `Circle` (has `Radius`), `Rectangle` (has `Width`, `Height`), `Triangle` (has `Base`, `Height`)
- Build an `AreaCalculator` struct with a method `TotalArea(shapes []Shape) float64` that sums the area of all shapes
- Write `main()` to create a mix of shapes and print the total area
- **Verify OCP**: add a fourth shape — `Square` — without modifying `AreaCalculator`, `Circle`, `Rectangle`, or `Triangle`. You should only add new code
- **Anti-pattern to avoid**: do NOT use a `switch` on shape type inside `TotalArea` — that's the violation OCP prevents

**Exercise 2 — Payment processor:**

Build a payment processing system that handles multiple payment methods:

- Define a `PaymentMethod` interface with `Pay(amount float64) error` and `Name() string`
- Implement `CreditCard` (has `CardNumber`, `ExpiryDate` strings), `PayPal` (has `Email` string), and `BankTransfer` (has `AccountNumber`, `BankCode` strings)
- Each `Pay` method prints a message like `"Processing credit card payment of $50.00 on card ending 1234"`
- Build a `PaymentProcessor` struct that takes a `PaymentMethod` and has a `Process(amount float64) error` method
- Write `main()` demonstrating processing payments through different methods
- **Verify OCP**: add a `CryptoWallet` payment method (has `WalletAddress` string). Confirm that `PaymentProcessor` required zero modifications
- Bonus: add a `PaymentLogger` that wraps any `PaymentMethod` and logs before/after the payment — this is the **decorator pattern**, a natural companion to OCP

**Exercise 3 — Data exporter with multiple formats:**

Build a system that exports data to different file formats:

- Define a `Record` struct: `Name` (string), `Age` (int), `Email` (string)
- Define an `Exporter` interface with `Export(records []Record) (string, error)`
- Implement `JSONExporter` — returns records as a JSON string (use `encoding/json`)
- Implement `CSVExporter` — returns records as CSV lines (`Name,Age,Email` header, then one line per record)
- Build an `ExportService` struct with `ExportData(records []Record, exporter Exporter) (string, error)`
- Write `main()` with sample records, export them in both formats and print the output
- **Verify OCP**: add an `XMLExporter` (manually build the XML string, no need for `encoding/xml`). `ExportService`, `JSONExporter`, and `CSVExporter` should remain untouched
- **Anti-pattern comparison**: write a `BadExportService` with a `switch` on format string to show what the violation looks like — then compare how adding XML to each version differs

**Exercise 4 — Tax calculator by region:**

Build a tax calculation system where new regions can be added without modifying existing code:

- Define a `TaxCalculator` interface with `CalculateTax(amount float64) float64` and `Region() string`
- Implement three regions: `USTax` (flat 10%), `EUTax` (flat 20%), `IndiaTax` (18% GST)
- Build a `TaxRegistry` struct that stores a `map[string]TaxCalculator` — has methods `Register(calc TaxCalculator)` and `GetCalculator(region string) (TaxCalculator, error)`
- Build an `InvoiceService` struct that uses `TaxRegistry` to calculate tax for an invoice based on the customer's region
- `Invoice` struct: `CustomerRegion` (string), `Items` (slice of `InvoiceItem`), `Subtotal`, `Tax`, `Total` (all float64)
- `InvoiceItem` struct: `Description` (string), `Amount` (float64)
- Write `main()` — register the three tax calculators, create invoices for different regions, print them
- **Verify OCP**: add `JapanTax` (10% consumption tax). You should only add the new struct and register it — `TaxRegistry`, `InvoiceService`, and all existing tax calculators remain unchanged
