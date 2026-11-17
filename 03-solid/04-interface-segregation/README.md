# Interface Segregation Principle (ISP)

## What it is

**No client should be forced to depend on methods it does not use.**

If a struct only needs to read data, don't hand it an interface that also demands write, delete, and admin methods. When an interface grows fat, every implementer is forced to carry methods it doesn't care about — and every caller is coupled to capabilities it never asked for.

---

## The distinction that matters

ISP is not "interfaces should have one method." It's **"interfaces should have no method that any of its real consumers don't need."** An interface with three methods is fine if every consumer uses all three. An interface with two methods is too big if some consumers only use one.

---

## The problem ISP solves

Imagine you're building a document management system. You start with one interface because "a document store does all these things":

```go
type DocumentStore interface {
    Save(doc Document) error
    FindByID(id string) (Document, error)
    Delete(id string) error
    ListAll() ([]Document, error)
    ExportToPDF(id string) ([]byte, error)
    SendEmail(id string, to string) error
}
```

Now every struct that implements `DocumentStore` must provide all six methods — even if it only exists to do one job.

**The search service** only calls `FindByID` and `ListAll`. It never saves, deletes, exports, or emails. But it depends on the full `DocumentStore` interface, so:

- If `ExportToPDF` signature changes, the search service's code must recompile even though it never uses export.
- Testing the search service requires mocking six methods, five of which are irrelevant.
- Any new struct that wants to be a valid `DocumentStore` must implement all six methods, even if it's a read-only cache.

**A read-only cache** is forced to write stubs:

```go
type ReadCache struct { /* ... */ }

func (r *ReadCache) Save(doc Document) error    { return errors.New("not supported") }
func (r *ReadCache) Delete(id string) error     { return errors.New("not supported") }
func (r *ReadCache) ExportToPDF(id string) ([]byte, error) { return nil, errors.New("not supported") }
func (r *ReadCache) SendEmail(id string, to string) error  { return nil, errors.New("not supported") }

// These are the only real methods:
func (r *ReadCache) FindByID(id string) (Document, error) { /* actual logic */ }
func (r *ReadCache) ListAll() ([]Document, error)         { /* actual logic */ }
```

Those four stub methods are **lies**. They exist only to satisfy the compiler, not because `ReadCache` can do those things. The interface is forcing implementers to pretend.

---

## What ISP looks like in Go

Split the fat interface into small, focused ones based on what consumers actually need:

```go
type Reader interface {
    FindByID(id string) (Document, error)
    ListAll() ([]Document, error)
}

type Writer interface {
    Save(doc Document) error
    Delete(id string) error
}

type Exporter interface {
    ExportToPDF(id string) ([]byte, error)
}

type Notifier interface {
    SendEmail(id string, to string) error
}
```

Now each consumer declares exactly what it needs:

```go
// Search service only needs to read
type SearchService struct {
    store Reader
}

// Admin service needs to read and write
type AdminService struct {
    store ReadWriter
}

// Report service needs to read and export
type ReportService struct {
    reader   Reader
    exporter Exporter
}
```

If you have a consumer that genuinely needs both reading and writing, compose the small interfaces:

```go
type ReadWriter interface {
    Reader
    Writer
}
```

The full implementation can still satisfy all of them:

```go
type FullDocStore struct { /* ... */ }

// Implements Reader, Writer, Exporter, and Notifier
func (f *FullDocStore) FindByID(id string) (Document, error) { /* ... */ }
func (f *FullDocStore) ListAll() ([]Document, error)         { /* ... */ }
func (f *FullDocStore) Save(doc Document) error              { /* ... */ }
func (f *FullDocStore) Delete(id string) error               { /* ... */ }
func (f *FullDocStore) ExportToPDF(id string) ([]byte, error){ /* ... */ }
func (f *FullDocStore) SendEmail(id string, to string) error { /* ... */ }
```

`FullDocStore` satisfies `Reader`, `Writer`, `ReadWriter`, `Exporter`, and `Notifier` — all implicitly, no declaration needed. But now `ReadCache` only needs to implement `Reader`. No stubs. No lies.

---

## The consumer defines the interface, not the provider

In many languages, the class declares which interfaces it implements. In Go, satisfaction is implicit — a struct implements an interface if it has the right methods, without saying so.

This means **interfaces belong to the consumer, not the provider.** The package that *calls* the methods should define the interface describing what it needs. The package that *has* the struct doesn't even need to know the interface exists.

```
┌─────────────────────┐       ┌──────────────────────┐
│   search package    │       │   storage package     │
│                     │       │                       │
│  type Reader interface      │  type PostgresStore struct   │
│      FindByID(...)  │       │      FindByID(...)    │
│      ListAll(...)   │──────▶│      ListAll(...)     │
│                     │       │      Save(...)        │
│  (defines what it   │       │      Delete(...)      │
│   needs)            │       │                       │
└─────────────────────┘       └──────────────────────┘
```

The `search` package defines a `Reader` with two methods. The `storage` package has a `PostgresStore` with four methods. `PostgresStore` satisfies `Reader` without importing the `search` package or knowing about it. This is ISP by design.

---

## How to identify ISP violations

Ask these questions about any interface:

| Question | If yes… |
|---|---|
| **Does any implementer stub out methods with panics, empty bodies, or "not supported" errors?** | The interface is forcing it to lie. Split it. |
| **Does any consumer receive an interface but only call some of its methods?** | The consumer is coupled to capabilities it doesn't use. Narrow the interface. |
| **When you add a new method to the interface, do unrelated implementers break?** | The interface bundles unrelated concerns. Separate them. |
| **Is mocking painful because you must provide five methods but only one matters to the test?** | The test is telling you the interface is too wide. Listen to it. |

---

## The standard library follows ISP

Go's standard library is built on small, segregated interfaces. This is not an accident.

```go
// io package — each interface is 1-2 methods
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

type Closer interface {
    Close() error
}
```

When a function only reads, it takes `io.Reader`. When it only writes, it takes `io.Writer`. When it needs both, there's a composed interface:

```go
type ReadWriter interface {
    Reader
    Writer
}
```

`os.File` implements `Reader`, `Writer`, `Closer`, `ReadWriter`, `ReadCloser`, `WriteCloser`, and `ReadWriteCloser` — all without declaring any of them. Consumers pick the narrowest interface that covers what they need.

This is why Go functions like `fmt.Fprintf` take `io.Writer` instead of `*os.File`. They don't care *what* writes — a file, a buffer, an HTTP response, a hash. They just need something that can `Write`.

---

## Interface composition: building up, not paring down

ISP says start small and compose upward, not start big and hope no one notices the parts they don't need.

```go
// Small, focused interfaces
type Saver interface {
    Save(item Item) error
}

type Finder interface {
    FindByID(id string) (Item, error)
}

type Deleter interface {
    Delete(id string) error
}

// Compose when a consumer genuinely needs more
type Repository interface {
    Saver
    Finder
    Deleter
}
```

The rule: **compose interfaces at the point of consumption.** If only one function in your codebase needs `Saver + Finder + Deleter`, define `Repository` near that function, not in a shared package "just in case."

---

## When ISP doesn't apply

| Situation | Why it's fine |
|---|---|
| **Every consumer uses every method** | The interface isn't fat — every method earns its place. Don't split for the sake of splitting. |
| **The interface is a well-known standard** (`http.Handler`, `sort.Interface`) | These are stable, small contracts. They've already been segregated. |
| **You have one implementer and one consumer** | There's no "other client" to be burdened. Splitting adds indirection without benefit. Revisit when a second consumer appears. |
| **The methods are tightly coupled** (e.g., `Begin`, `Commit`, `Rollback` on a transaction) | Splitting these would break their semantic contract. They belong together because they describe one coherent behavior. |

---

## Common mistakes

| Mistake | Why it's wrong | Fix |
|---|---|---|
| Creating a "god interface" with 10+ methods because one struct can do it all | Forces every other implementer to carry dead methods and every consumer to depend on the full surface | Split by consumer need, not provider capability |
| Splitting every interface to exactly one method | Creates interface noise; consumers that need two related methods must now take two parameters | Group methods that are always used together by the same consumer |
| Defining all interfaces in one shared `types` package | The provider dictates the contract instead of the consumer; changes to the shared package ripple everywhere | Define interfaces where they're consumed |
| Adding methods to an existing interface "while you're in there" | Breaks every existing implementer that doesn't need the new method | Create a new interface; compose if needed |
| Using a concrete type when an interface would do | Couples the consumer to the full struct surface — every field, every method, every dependency | Accept the narrowest interface that covers the consumer's needs |
| Creating interfaces before you have two consumers | Premature abstraction; you don't yet know which methods will be grouped by real usage | Wait for the second consumer to reveal the natural interface boundary |

---

## Key takeaways

| Concept | Definition |
|---|---|
| **Interface Segregation** | No client should be forced to depend on methods it doesn't use |
| **Fat interface** | An interface with methods that some consumers don't need — forces stubs, increases coupling |
| **Consumer-defined interfaces** | In Go, the package that calls the methods should define the interface, not the package that provides the struct |
| **Implicit satisfaction** | Go structs implement interfaces without declaring them — this naturally supports ISP |
| **Composition over inheritance** | Build larger interfaces by embedding smaller ones, not by starting large and hoping for the best |
| **Stub methods are lies** | If an implementer returns "not supported" or panics, the interface contract is broken — split it |
| **Test pain = design signal** | If mocking an interface is painful because of unused methods, the interface is too wide |
| **Split by consumer, not provider** | Group methods based on which consumers use them together, not based on which struct can provide them |

---

## Exercises

### Exercise 1 — Printer system

You have a `Machine` interface used for office equipment:

```go
type Machine interface {
    Print(doc Document) error
    Scan(doc Document) (Image, error)
    Fax(doc Document, to string) error
    Staple(doc Document) error
}
```

A `SimplePrinter` can only print. A `ModernPrinter` can print and scan. An `OfficeMachine` can do everything.

- Identify the ISP violation
- Redesign the interfaces so that `SimplePrinter` doesn't have to stub `Scan`, `Fax`, and `Staple`
- Compose interfaces for `ModernPrinter` and `OfficeMachine`
- Write a function `PrintAll` that takes the narrowest possible interface
- **Verify ISP**: adding a new capability (e.g., `Collate`) should not touch `SimplePrinter` or `ModernPrinter`

### Exercise 2 — Worker system

Design a worker management system where:

- `HumanWorker` can work, eat lunch, attend meetings, and clock in/out
- `RobotWorker` can work and needs maintenance but doesn't eat lunch, attend meetings, or clock in/out
- `InternWorker` can work, eat lunch, but can't attend meetings or clock in/out

Start by writing the bad version (one fat `Worker` interface). Then refactor into segregated interfaces. Each struct should only implement interfaces whose methods it can honestly fulfill.

### Exercise 3 — Data pipeline

Build a data pipeline with these stages:

- `Source`: produces data (`Fetch() ([]Record, error)`)
- `Transformer`: modifies data (`Transform([]Record) ([]Record, error)`)
- `Validator`: checks data (`Validate([]Record) ([]error)`)
- `Sink`: consumes data (`Write([]Record) error`)

Some pipeline components are multi-role: a `DatabaseSource` can both fetch and write, a `CSVFile` can fetch, write, and validate.

- Define small interfaces per role
- Ensure a pipeline stage that only reads doesn't receive write capabilities
- Write a `RunPipeline` function that takes a `Source`, zero or more `Transformer`s, an optional `Validator`, and a `Sink`
- **Verify ISP**: add a new stage type (`Compressor`) without modifying any existing interfaces or implementations

### Exercise 4 — Notification channels

Design a notification system where channels have different capabilities:

- `EmailChannel`: can send, retry failed sends, and attach files
- `SMSChannel`: can send and retry but cannot attach files
- `PushChannel`: can send but cannot retry or attach

Write the fat interface first. Observe the stubs. Then refactor so each channel only commits to what it can do. Write a `Broadcast` function that sends through all channels using only the common capability.
