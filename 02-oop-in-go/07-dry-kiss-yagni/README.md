# Topic 07: DRY, KISS, and YAGNI

These three principles are not design patterns — they're **thinking disciplines** that guide every design decision you make. They're simple to state, hard to apply well, and constantly in tension with each other.

## DRY — Don't Repeat Yourself

### What it is

DRY means **every piece of knowledge should have a single, unambiguous representation in the system**. When the same logic, rule, or decision exists in two places, changing one without the other creates a bug. DRY eliminates that category of bug entirely.

The original definition (from *The Pragmatic Programmer*) is often misunderstood. DRY is about **knowledge duplication**, not code duplication. Two identical-looking code blocks are not necessarily a DRY violation. Two different-looking code blocks can be.

### When code duplication IS a DRY violation

If two pieces of code represent the **same business rule** and must always change together, that's a DRY violation:

```go
// DRY violation — the discount rule lives in two places
func CalculateOrderDiscount(total float64) float64 {
    if total > 500 {
        return total * 0.10
    }
    return 0
}

func DisplayOrderSummary(total float64) string {
    discount := 0.0
    if total > 500 {
        discount = total * 0.10  // same rule, duplicated
    }
    return fmt.Sprintf("Total: %.2f, Discount: %.2f", total, discount)
}
```

When the discount threshold changes from 500 to 300, you must find and update both. Miss one, and the displayed discount won't match the actual charge.

Fix: extract the shared knowledge into one place:

```go
func CalculateDiscount(total float64) float64 {
    if total > 500 {
        return total * 0.10
    }
    return 0
}

func DisplayOrderSummary(total float64) string {
    discount := CalculateDiscount(total) // single source of truth
    return fmt.Sprintf("Total: %.2f, Discount: %.2f", total, discount)
}
```

### When code duplication is NOT a DRY violation

If two pieces of code look similar but represent **different concepts** that happen to coincide today, they're not duplicates — they're independent:

```go
// These look identical but represent DIFFERENT rules
func ValidateUserAge(age int) error {
    if age < 18 {
        return errors.New("user must be at least 18")
    }
    return nil
}

func ValidateDriverAge(age int) error {
    if age < 18 {
        return errors.New("driver must be at least 18")
    }
    return nil
}
```

The legal age for user registration and the minimum age for drivers happen to both be 18 today. But they're governed by different rules and will change independently. Merging them into `ValidateAge` creates a false coupling — when driver age changes to 21, user age shouldn't.

**The test:** ask "if I change one, must the other change too?" If yes → DRY violation. If no → independent code that happens to look alike.

### DRY beyond code

DRY applies to all forms of knowledge, not just code:

| Duplicated knowledge | Risk | Fix |
|---|---|---|
| Business rule in code AND in a SQL check constraint | They drift apart | Single source — either in code or in the DB, not both |
| Configuration hardcoded in multiple files | Change one, miss another | Central config, read from one place |
| Struct field validation in constructor AND in each method | Rules get inconsistent | Validate once (constructor), trust the invariant after |
| Same error message string in 5 places | Change wording → hunt for all 5 | Define error variables: `var ErrInsufficientBalance = errors.New(...)` |

### The cost of bad DRY

Aggressively de-duplicating code that isn't truly duplicated knowledge creates **premature abstraction** — the most common DRY mistake. You extract a shared function, then one caller needs a special case, then another, and the "shared" function grows into a tangled mess of parameters and conditionals:

```go
// Over-DRY'd — trying to share code between unrelated use cases
func CalculateFee(amount float64, feeType string, isPremium bool, region string) float64 {
    switch feeType {
    case "order":
        if isPremium { return 0 }
        if region == "EU" { return amount * 0.02 }
        return amount * 0.03
    case "refund":
        return amount * 0.01
    case "subscription":
        if isPremium { return amount * 0.005 }
        return amount * 0.01
    }
    return 0
}
```

Three separate fee calculations were forced into one function because they all "calculate a fee." The result is harder to read, harder to test, and harder to change than three separate functions. **A little duplication is far cheaper than the wrong abstraction.**

## KISS — Keep It Simple, Stupid

### What it is

KISS means **choose the simplest approach that solves the actual problem**. Not the most clever, not the most extensible, not the most elegant — the simplest. Complexity is a cost, and every bit you add must be justified by a real requirement.

### Simplicity in Go

Go was designed with KISS in mind. The language itself avoids features that other languages pile on — no generics inheritance, no operator overloading, no implicit conversions, no exceptions. This is intentional. Go pushes you toward straightforward code.

KISS in Go means:

**Use `if err != nil` — don't build error-handling frameworks:**

```go
// KISS — straightforward, readable
result, err := doThing()
if err != nil {
    return fmt.Errorf("doing thing: %w", err)
}

// Over-engineered — adds abstraction for no benefit
result := Must(doThing())  // panics on error — "clever" but fragile
```

**Use concrete types until you need an interface:**

```go
// KISS — no interface needed yet
type UserStore struct {
    db *sql.DB
}

// Over-engineered — interface with one implementation
type UserStoreInterface interface {
    FindByID(id string) (*User, error)
    Save(user *User) error
}
```

If there's only one implementation, the interface adds indirection without value. Go makes it cheap to extract an interface later — any type that already has the right methods will satisfy the new interface without code changes.

**Use a switch instead of a pattern when there are three cases:**

```go
// KISS — clear and direct
func (t TicketType) Price() float64 {
    switch t {
    case Standard:
        return 100
    case Premium:
        return 250
    case VIP:
        return 500
    default:
        return 0
    }
}

// Over-engineered for 3 cases
type PricingStrategy interface {
    Price() float64
}
type StandardPricing struct{}
type PremiumPricing struct{}
type VIPPricing struct{}
// ... three structs, three files, one interface, a factory — for three constants
```

The strategy pattern is a great tool — when there are many strategies or they contain complex logic. For three constant values, a switch is the right answer.

### How to tell if you've violated KISS

Ask yourself:

1. **Can a new team member understand this in under a minute?** If it requires a whiteboard explanation, it's too complex.
2. **Am I solving a problem I actually have?** Or one I imagine having later?
3. **Would deleting this abstraction and inlining the code make things clearer?** If yes, delete it.
4. **Am I using a pattern because it fits, or because I know it?** Knowing the strategy pattern doesn't mean everything is a strategy.

### KISS doesn't mean sloppy

Simplicity is not the same as cutting corners. KISS code is:
- **Well-named** — clear variable and function names eliminate the need for comments
- **Well-structured** — each function does one thing
- **Properly error-handled** — simple doesn't mean ignoring errors
- **Tested** — simple code is easy to test, so there's no excuse not to

KISS means don't add complexity beyond what the problem requires. It doesn't mean skip the fundamentals.

## YAGNI — You Aren't Gonna Need It

### What it is

YAGNI means **don't build it until you actually need it**. Not "might need it someday," not "it would be nice to have," not "the architecture should support it" — until there's a real, current requirement.

Every feature, abstraction, and extension point you build has ongoing cost: code to maintain, tests to write, complexity to navigate, bugs to fix. If you build it and never use it, you've paid all those costs for nothing.

### YAGNI in practice

**Don't add configuration for things that aren't configurable yet:**

```go
// YAGNI violation — no one asked for configurable retry
type Client struct {
    maxRetries    int
    retryDelay    time.Duration
    retryBackoff  float64
    retryJitter   bool
}

// YAGNI — just retry 3 times, which is all we need today
func (c *Client) fetchWithRetry(url string) (*Response, error) {
    var lastErr error
    for i := 0; i < 3; i++ {
        resp, err := c.fetch(url)
        if err == nil {
            return resp, nil
        }
        lastErr = err
        time.Sleep(time.Second)
    }
    return nil, fmt.Errorf("after 3 retries: %w", lastErr)
}
```

When someone actually needs configurable retries, you'll add it then — with real requirements guiding the API. Building it now means guessing, and guesses are usually wrong.

**Don't build plugin systems before the second plugin:**

```go
// YAGNI violation — elaborate plugin architecture for one "plugin"
type PluginRegistry struct {
    plugins map[string]Plugin
}
type Plugin interface {
    Name() string
    Init() error
    Execute(ctx Context) (Result, error)
    Shutdown() error
}

// YAGNI — you have one email sender. Just write it.
type EmailSender struct { /* ... */ }
func (e *EmailSender) Send(to, subject, body string) error { /* ... */ }
```

**Don't pre-build adapters for databases you're not using:**

```go
// YAGNI violation — supporting three databases when you only use Postgres
type DatabaseAdapter interface {
    Connect() error
    Query(sql string) (Rows, error)
}
type PostgresAdapter struct { /* ... */ }
type MySQLAdapter struct { /* ... */ }    // no one uses MySQL here
type SQLiteAdapter struct { /* ... */ }   // no one uses SQLite here

// YAGNI — you use Postgres. Build Postgres.
type DB struct {
    conn *pgx.Conn
}
```

### YAGNI vs good design

YAGNI doesn't mean write inflexible code. It means **don't build flexibility you don't yet need**. There's a difference:

| Good design (do this) | Premature flexibility (don't) |
|---|---|
| Define an interface because you have two payment providers now | Define an interface because you "might" have two later |
| Use a config file because ops needs to change settings without redeployment | Make every constant configurable "just in case" |
| Extract a function because it makes the current code clearer | Extract a function "for reuse" when there's only one call site |

Good design serves today's requirements cleanly. Premature flexibility serves imaginary requirements at real cost.

### YAGNI in LLD interviews

LLD interviews are a special case. The interviewer often says things like "the system should support multiple vehicle types" or "we might add more notification channels." These are **stated requirements** — implement them. YAGNI applies to things **nobody asked for**, not to explicit requirements.

If the interviewer says "support multiple payment methods," define the interface and implement two. If they don't mention payment methods, don't build a payment plugin system.

## How the three principles interact

DRY, KISS, and YAGNI aren't always in agreement. Understanding their tension is the real skill:

### DRY vs KISS

Aggressively eliminating duplication can make code more complex:

```go
// Two handlers with similar validation
func CreateUser(name, email string) error {
    if name == "" { return errors.New("name required") }
    if email == "" { return errors.New("email required") }
    // ... create user
}

func CreateAdmin(name, email string) error {
    if name == "" { return errors.New("name required") }
    if email == "" { return errors.New("email required") }
    // ... create admin (different logic)
}
```

A DRY purist extracts `validateNameAndEmail`. But if the validation is trivial and the two functions serve different purposes, the extraction adds a function, a file jump, and cognitive overhead for saving two lines. **KISS wins here** — keep it inline.

Rule of thumb: tolerate duplication until the **third** occurrence, or until the duplicated logic is complex enough that a bug in one copy wouldn't obviously be caught.

### DRY vs YAGNI

Sometimes avoiding duplication tempts you to build an abstraction for a future case:

"These two functions both query users. I should build a generic query builder so we never duplicate query logic."

YAGNI says: you have two queries. Write two queries. When you have five and they share clear structure, extract the common part then — with real examples guiding the design.

### KISS vs YAGNI

These two are natural allies. KISS says "do the simple thing." YAGNI says "do only what's needed." Together: **do the simplest thing that solves the actual problem.**

When they conflict, it's usually because "simple" is ambiguous. A quick hack is simple to write but complex to maintain. A clean solution takes longer but stays simple over time. KISS means **simple to understand and maintain**, not simple to type.

## A decision framework

When designing a struct, function, or package in an LLD problem, run through these checks in order:

1. **Is this needed right now?** (YAGNI) — If no, stop. Don't build it.
2. **What's the simplest way to build it?** (KISS) — Start with the most straightforward approach.
3. **Does this duplicate existing knowledge?** (DRY) — If yes, extract it. If the code just looks similar but represents different concepts, leave it.

## Common mistakes

| Mistake | Principle violated | Fix |
|---|---|---|
| Extracting a helper after two occurrences of similar-looking code that serve different purposes | DRY misapplied (it's not knowledge duplication) | Wait for three occurrences, or until they truly represent the same rule |
| Building an interface with one implementation "for flexibility" | YAGNI | Use the concrete type; extract interface when the second implementation arrives |
| One monster function because "it's simpler than multiple functions" | KISS misapplied | Break into well-named functions at consistent abstraction levels |
| A generic `ProcessEntity` function with type switches | DRY misapplied + KISS violation | Separate functions: `ProcessOrder`, `ProcessPayment` — clearer, independent |
| Adding feature flags, config options, and admin toggles for features no one asked for | YAGNI | Build exactly what's required. Add configurability when someone needs it |
| Copying code verbatim across 5 handlers, each enforcing the same business rule | DRY violation | Extract the shared rule into one function |
| A "clever" one-liner that saves 3 lines but takes a minute to parse | KISS violation | Write the obvious 4-line version |

## Key takeaways

| Principle | Core idea | Go expression |
|---|---|---|
| DRY | One source of truth for each piece of knowledge | Extract shared business rules into functions; define error variables once; central config |
| KISS | Simplest solution that works | Concrete types over premature interfaces; `switch` over strategy pattern for small cases; `if err != nil` over error frameworks |
| YAGNI | Build only what's needed now | No speculative interfaces, no unused adapters, no config for things that don't change |
| DRY ≠ no duplicate code | Identical code serving different concepts is fine | Two validators that happen to check `>= 18` for different legal reasons are independent |
| KISS ≠ sloppy | Simple means clear and maintainable, not quick and dirty | Well-named functions, proper error handling, tested code |
| YAGNI ≠ rigid | Don't build it early, but don't make it impossible to add later | Go's implicit interfaces make it cheap to add abstractions when needed |

## Exercises

**Exercise 1 — Spot the violations:**

Here's a small parking fee system. Identify which principles (DRY, KISS, YAGNI) are violated and refactor:

```go
package parking

import "fmt"

type FeeCalculator struct {
    hourlyRate     float64
    dailyRate      float64
    weeklyRate     float64
    monthlyRate    float64
    currencySymbol string
    currencyCode   string
    taxRate        float64
    surchargeRate  float64
    discountRate   float64
    pluginManager  *PluginManager  // for future extensions
}

type PluginManager struct {
    plugins map[string]interface{}
}

func (f *FeeCalculator) CalculateHourlyFee(hours int) string {
    fee := float64(hours) * f.hourlyRate
    tax := fee * f.taxRate
    total := fee + tax
    return fmt.Sprintf("%s%.2f", f.currencySymbol, total)
}

func (f *FeeCalculator) CalculateDailyFee(days int) string {
    fee := float64(days) * f.dailyRate
    tax := fee * f.taxRate
    total := fee + tax
    return fmt.Sprintf("%s%.2f", f.currencySymbol, total)
}

func (f *FeeCalculator) CalculateWeeklyFee(weeks int) string {
    fee := float64(weeks) * f.weeklyRate
    tax := fee * f.taxRate
    total := fee + tax
    return fmt.Sprintf("%s%.2f", f.currencySymbol, total)
}

func (f *FeeCalculator) CalculateMonthlyFee(months int) string {
    fee := float64(months) * f.monthlyRate
    tax := fee * f.taxRate
    total := fee + tax
    return fmt.Sprintf("%s%.2f", f.currencySymbol, total)
}
```

Refactor this code. Think about: what's real duplication (same knowledge) vs what might look like duplication but isn't? What fields are YAGNI? What could be simpler?

**Exercise 2 — Design a notification dispatcher:**

Build a notification dispatcher that follows all three principles:

- The dispatcher sends order confirmations. Today, it sends via email only.
- Requirements say: "email notification on order placement." Nothing else.
- Create an `OrderNotifier` struct with a method `NotifyOrderPlaced(email, orderID string) error` (prints to stdout for now)
- Create an `OrderService` struct that uses `OrderNotifier` to notify after placing an order
- Write tests for `OrderService` that verify notifications were sent

The key challenge: apply YAGNI (don't build interfaces/abstractions you don't need yet) while keeping the code clean (KISS) and avoiding duplicated logic (DRY). After you're done, answer: how hard would it be to add SMS notifications later? Did YAGNI cost you anything?

**Exercise 3 — Refactor with the rule of three:**

Start with this code that has three handlers with similar but not identical validation:

```go
func RegisterUser(name, email, password string) error {
    if name == "" {
        return errors.New("name is required")
    }
    if len(name) > 100 {
        return errors.New("name too long")
    }
    if email == "" {
        return errors.New("email is required")
    }
    if !strings.Contains(email, "@") {
        return errors.New("invalid email")
    }
    if len(password) < 8 {
        return errors.New("password must be at least 8 characters")
    }
    // ... register logic
    return nil
}

func UpdateProfile(name, email string) error {
    if name == "" {
        return errors.New("name is required")
    }
    if len(name) > 100 {
        return errors.New("name too long")
    }
    if email == "" {
        return errors.New("email is required")
    }
    if !strings.Contains(email, "@") {
        return errors.New("invalid email")
    }
    // ... update logic
    return nil
}

func InviteUser(email string) error {
    if email == "" {
        return errors.New("email is required")
    }
    if !strings.Contains(email, "@") {
        return errors.New("invalid email")
    }
    // ... invite logic
    return nil
}
```

Decide what to extract and what to leave. Name validation appears twice — is that worth extracting? Email validation appears three times — what about that? Password validation appears once — extract it or leave it? Write the refactored version and tests for the validation helpers you create. Justify each decision in terms of DRY, KISS, and YAGNI.
