# Topic 01: Single Responsibility Principle (SRP)

## What it is

The Single Responsibility Principle states: **a struct should have only one reason to change**. "Reason to change" means one actor, one concern, one axis of modification. If a struct handles user validation *and* sends emails *and* writes to a database, it has three reasons to change — and three ways to break.

SRP is not about "do one thing." A `UserService` with `Register`, `Authenticate`, and `Deactivate` methods has one responsibility — managing user lifecycle — even though it has multiple methods. The question is: **if a requirement changes, how many unrelated areas of this struct are affected?**

A struct that violates SRP becomes a magnet for changes. Every new feature or fix touches it, increasing the risk that a change to email formatting breaks password validation because they share the same struct, the same file, and the same tests.

## The problem SRP solves

Consider a struct that generates reports:

```go
type ReportService struct {
    db *sql.DB
}

func (r *ReportService) GatherData(query string) ([]Row, error) {
    // runs SQL queries, aggregates rows
}

func (r *ReportService) FormatAsHTML(rows []Row) string {
    // builds an HTML table from the data
}

func (r *ReportService) FormatAsPDF(rows []Row) ([]byte, error) {
    // renders rows into a PDF document
}

func (r *ReportService) SendEmail(to string, body []byte) error {
    // connects to SMTP, sends the report
}
```

This struct has **three responsibilities**:
1. **Data access** — querying the database
2. **Formatting** — converting data to HTML or PDF
3. **Delivery** — sending emails

If the database schema changes, you modify `ReportService`. If the PDF library changes, you modify `ReportService`. If you switch from SMTP to a third-party email API, you modify `ReportService`. Three independent reasons to change, all tangled in one place.

Each change risks breaking something unrelated. A developer fixing the PDF layout might accidentally change the SQL query's error handling. A developer adding CSV formatting has to understand the email code just to find where to add their method.

## What SRP looks like in Go

Split the struct by responsibility. Each struct owns one concern:

```go
// Responsibility 1: fetching data
type DataFetcher struct {
    db *sql.DB
}

func (d *DataFetcher) Fetch(query string) ([]Row, error) {
    // runs SQL, returns rows
}
```

```go
// Responsibility 2: formatting
type HTMLFormatter struct{}

func (h *HTMLFormatter) Format(rows []Row) string {
    // builds HTML table
}

type PDFFormatter struct{}

func (p *PDFFormatter) Format(rows []Row) ([]byte, error) {
    // renders PDF
}
```

```go
// Responsibility 3: delivery
type EmailSender struct {
    smtpHost string
    smtpPort int
}

func (e *EmailSender) Send(to string, body []byte) error {
    // sends via SMTP
}
```

Now each struct has **one reason to change**. Switching the PDF library? Only `PDFFormatter` changes. Moving from SMTP to SendGrid? Only `EmailSender` changes. The data fetching code is untouched in both cases.

A coordinator — a function, a thin service, or `main()` itself — wires them together:

```go
func GenerateAndSendReport(
    fetcher *DataFetcher,
    formatter *PDFFormatter,
    sender *EmailSender,
    query string,
    recipient string,
) error {
    rows, err := fetcher.Fetch(query)
    if err != nil {
        return err
    }
    pdf, err := formatter.Format(rows)
    if err != nil {
        return err
    }
    return sender.Send(recipient, pdf)
}
```

The coordinator itself has one responsibility: **orchestration**. It doesn't know how data is fetched, how PDFs are built, or how emails are sent.

## How to identify violations

Ask these questions about a struct:

**1. "Who would ask for changes to this struct?"**

If the answer is "the DBA for data queries, the UX team for formatting, and the ops team for email delivery" — that's three actors. Three reasons to change. SRP violation.

**2. "Can I describe what this struct does without using 'and'?"**

- "It manages user accounts" — fine
- "It manages user accounts **and** sends notifications **and** generates invoices" — SRP violation

**3. "If I change one method, could I accidentally break an unrelated method?"**

If methods share internal state in ways that make changes risky across unrelated behaviors, the struct is doing too much.

**4. "Does this struct have fields that are only used by some of its methods?"**

If a struct has an `smtpHost` field that only `SendEmail` uses and a `db` field that only `GatherData` uses, those are separate responsibilities sharing a struct for no reason.

## Granularity — how far to split

SRP does not mean "one method per struct." Over-splitting creates a different problem: dozens of tiny structs that are meaningless on their own and require heavy wiring to accomplish anything.

**Too coarse** — one struct does everything:

```go
type App struct { /* handles users, orders, payments, emails, logging */ }
```

**Too fine** — every method is its own struct:

```go
type UserCreator struct{}
type UserFinder struct{}
type UserUpdater struct{}
type UserDeleter struct{}
```

**Right level** — cohesive grouping by concern:

```go
type UserRepository struct{}   // all user persistence operations
type UserValidator struct{}    // all user validation rules
type UserNotifier struct{}     // all user notification delivery
```

The heuristic: **methods that share the same data and change for the same reasons belong together**. A `UserRepository` with `Create`, `FindByID`, `Update`, and `Delete` has one responsibility — user persistence — even though it has four methods. They change together when the storage mechanism changes.

## SRP and packages

In Go, SRP applies at the **package** level too. A well-designed package has a single, clear purpose:

```
/order
    service.go      // order business logic
    repository.go   // order persistence
    validator.go    // order validation rules
```

Each file within the package has a focused role, and the package as a whole owns the "order" domain. If you find a package doing unrelated things — say, an `order` package that also handles inventory management — that's a package-level SRP violation.

## Common mistakes

| Mistake | Why it's wrong | Fix |
|---|---|---|
| God struct — one struct with 20+ methods spanning multiple concerns | Every change touches it; every test loads it; merge conflicts everywhere | Split by responsibility — group methods by what changes together |
| Over-splitting — one struct per method | Creates indirection overhead and wiring complexity with no cohesion benefit | Group methods that share data and change for the same reason |
| Mixing I/O with business logic | Business rules become untestable without real databases/networks | Separate the "what to do" (logic) from the "how to do it" (I/O) |
| Utility grab-bag packages (`utils`, `helpers`, `common`) | No coherent responsibility — it's a dumping ground | Move each function to the package where it belongs |
| "It's just one more method" creep | Responsibilities accumulate gradually until the struct is a monolith | Before adding a method, ask: does this belong to this struct's one responsibility? |
| Confusing SRP with "do one thing" | Leads to absurdly small structs — `AddressLineOneValidator` | SRP is about one *reason to change*, not one operation |

## Key takeaways

| Concept | What it means |
|---|---|
| One reason to change | If two unrelated requirements would both modify this struct, it has too many responsibilities |
| Responsibility = axis of change | Group things that change together, separate things that change for different reasons |
| Not "one method per struct" | A struct with multiple methods is fine if they all serve the same cohesive concern |
| Actors identify responsibility | Different stakeholders (DBA, UX, ops) requesting changes to the same struct = SRP violation |
| Separation enables testability | A struct doing only data formatting can be tested without a database or network |
| Applies at multiple levels | SRP applies to structs, files, packages, and even functions |
| Coordinator pattern | After splitting, a thin orchestrator wires focused structs together |

## Exercises

**Exercise 1 — Split a bloated order service:**

Build and then refactor an `OrderService` that violates SRP:

- Start with a single `OrderService` struct that does everything: validates order data (item count > 0, total > 0), calculates the total (sum of item prices with a 10% tax), persists the order to an in-memory store (`map[string]Order`), and sends a confirmation (prints to stdout)
- `Order` struct: `ID`, `CustomerID` (strings), `Items` (slice of `OrderItem`), `Total` (float64), `Status` (string)
- `OrderItem` struct: `Name` (string), `Price` (float64), `Quantity` (int)
- Method: `PlaceOrder(order Order) error` — validates, calculates total, saves, confirms
- Identify the distinct responsibilities, then refactor into separate structs: `OrderValidator`, `PriceCalculator`, `OrderRepository` (in-memory), and `OrderNotifier`
- Create a `PlaceOrder` function or thin coordinator that wires the four structs together
- Verify: if the tax calculation changes from 10% to 15%, you should only modify `PriceCalculator` — nothing else

**Exercise 2 — User registration pipeline:**

Build a user registration system with clean responsibility separation from the start:

- `User` struct: `ID`, `Email`, `HashedPassword` (strings), `CreatedAt` (string or `time.Time`)
- `RegistrationValidator` — checks email is non-empty and contains "@", password is at least 8 characters
- `PasswordHasher` — takes a plain text password, returns a "hashed" version (for simplicity, just reverse the string or prefix it with `"hashed:"` — this isn't real security, it's a design exercise)
- `UserStore` — saves and retrieves users from a `map[string]User`
- `WelcomeMailer` — prints a welcome message to stdout with the user's email
- `RegistrationService` — accepts all four as dependencies, has a `Register(id, email, password string) error` method that calls each in sequence
- Write tests for `RegistrationService` — since each dependency is a separate struct, you can test the pipeline by passing real implementations that use in-memory storage and stdout printing
- Bonus: what happens if you later need to add an `AuditLogger` that logs every registration? How many existing structs need to change?

**Exercise 3 — Identify and fix SRP violations:**

Given this struct, identify the SRP violations and refactor:

```go
type InventoryManager struct {
    items    map[string]int
    alertLog []string
}

func (im *InventoryManager) AddStock(itemID string, qty int) { /* adds qty to items map */ }
func (im *InventoryManager) RemoveStock(itemID string, qty int) error { /* removes qty, errors if insufficient */ }
func (im *InventoryManager) GetStock(itemID string) int { /* returns current quantity */ }
func (im *InventoryManager) CheckLowStock(threshold int) []string { /* returns items below threshold */ }
func (im *InventoryManager) FormatStockReport() string { /* builds a text report of all inventory */ }
func (im *InventoryManager) SendAlertEmail(to string, items []string) error { /* sends low-stock alert email */ }
func (im *InventoryManager) LogAlert(message string) { /* appends to alertLog */ }
```

- How many responsibilities does `InventoryManager` have? List them
- Refactor into separate structs, each with a single responsibility
- Write a function that coordinates the check-and-alert workflow using the refactored structs
- Verify: can you change the report format without touching stock management logic?
