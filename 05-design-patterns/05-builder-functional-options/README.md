# Topic 05: Builder Pattern & Functional Options

## What it is

The Builder pattern **separates the construction of a complex object from its representation**. Instead of one giant constructor with many parameters, construction is broken into discrete, named steps. The result is readable, flexible object creation where only the parts you care about need to be set.

In Go, the idiomatic form of this pattern is **Functional Options** — a technique where each optional field is configured by passing a small function. It is Go's answer to optional named parameters and is now the standard approach in production Go libraries.

This pattern shows up wherever you build objects with many optional fields: HTTP servers, gRPC clients, database connection pools, logger configs, test fixtures, and query builders.

## The problem it solves

You have a struct with many fields — some required, most optional — and you need a clean way to construct it.

### Approach 1: Telescoping constructors

```go
func NewServer(host string, port int) *Server
func NewServerWithTimeout(host string, port int, timeout time.Duration) *Server
func NewServerWithTimeoutAndMaxConns(host string, port int, timeout time.Duration, maxConns int) *Server
```

This explodes as fields grow. Adding one new option means adding more constructor variants, and callers must remember argument order: `NewServer("localhost", 8080, 30*time.Second, 100)` — what does `100` mean?

### Approach 2: A config struct

```go
type ServerConfig struct {
    Host     string
    Port     int
    Timeout  time.Duration
    MaxConns int
}

func NewServer(cfg ServerConfig) *Server
```

Better, but now callers must always construct the config even when they only want to change one field. Defaults are invisible — you have to read `NewServer` to know what a zero-value config does. The config type also leaks into every call site.

### The core problem

**There is no way to express "use the defaults, but change just this one thing" without boilerplate.**

## How it solves it

### Functional Options (Go-idiomatic)

Define an `Option` type as a function that mutates the object being built:

```go
type Option func(*Server)
```

Each configurable field gets its own option constructor:

```go
func WithPort(port int) Option {
    return func(s *Server) {
        s.port = port
    }
}

func WithTimeout(d time.Duration) Option {
    return func(s *Server) {
        s.timeout = d
    }
}

func WithMaxConns(n int) Option {
    return func(s *Server) {
        s.maxConns = n
    }
}
```

The constructor sets sensible defaults, then applies each option in order:

```go
type Server struct {
    host     string
    port     int
    timeout  time.Duration
    maxConns int
}

func NewServer(host string, opts ...Option) *Server {
    s := &Server{
        host:     host,
        port:     8080,              // default
        timeout:  30 * time.Second,  // default
        maxConns: 100,               // default
    }
    for _, opt := range opts {
        opt(s)
    }
    return s
}
```

The caller only specifies what differs from the default:

```go
// Minimal — accept all defaults
srv := NewServer("localhost")

// Override one field
srv := NewServer("localhost", WithPort(9090))

// Override several — each is named and readable
srv := NewServer("localhost",
    WithPort(9090),
    WithTimeout(60*time.Second),
    WithMaxConns(500),
)
```

Adding a new option (say, `WithTLSEnabled`) means adding one new function. No existing constructors change. No existing call sites break.

### Classic Builder (for comparison)

The classic Builder pattern uses a separate builder struct with method chaining. In Go this is less common than functional options, but it appears when construction has validation logic or multi-step dependencies:

```go
type ServerBuilder struct {
    host     string
    port     int
    timeout  time.Duration
    maxConns int
    err      error  // accumulate validation errors
}

func NewServerBuilder(host string) *ServerBuilder {
    return &ServerBuilder{host: host, port: 8080, timeout: 30 * time.Second, maxConns: 100}
}

func (b *ServerBuilder) WithPort(port int) *ServerBuilder {
    if port < 1 || port > 65535 {
        b.err = fmt.Errorf("invalid port: %d", port)
        return b
    }
    b.port = port
    return b
}

func (b *ServerBuilder) WithTimeout(d time.Duration) *ServerBuilder {
    b.timeout = d
    return b
}

func (b *ServerBuilder) Build() (*Server, error) {
    if b.err != nil {
        return nil, b.err
    }
    return &Server{host: b.host, port: b.port, timeout: b.timeout, maxConns: b.maxConns}, nil
}
```

```go
srv, err := NewServerBuilder("localhost").
    WithPort(9090).
    WithTimeout(60 * time.Second).
    Build()
```

**Functional options vs. classic Builder:**

| | Functional Options | Classic Builder |
|---|---|---|
| Validation | Option functions can validate; errors are tricky to surface | `Build()` can return an error cleanly |
| Call site | `NewServer(host, WithPort(9))` | `NewServerBuilder(host).WithPort(9).Build()` |
| Go standard library style | Used by `grpc`, `zap`, `net/http` | Less common in Go, more common in Java |
| Multi-step construction | Not suited for ordered steps | Natural fit |

For most Go LLD work, **functional options are the expected approach**. Use classic Builder only when `Build()` needs to validate a combination of fields or when construction has explicit ordered phases.

## The structure

```
  ┌────────────────────────────────────────┐
  │             Product                    │
  │  - host     string                     │
  │  - port     int         ◄── unexported │
  │  - timeout  time.Duration              │
  │  - maxConns int                        │
  └────────────────────────────────────────┘
                   ▲
                   │  constructed by
  ┌────────────────────────────────────────┐
  │   func NewProduct(req, opts ...Option) │
  │                                        │
  │   1. set defaults                      │
  │   2. for _, opt := range opts { opt(p) }
  └────────────────────────────────────────┘
                   ▲
                   │  applied by
  ┌──────────────────────────────────────────────────┐
  │   type Option func(*Product)                     │
  │                                                  │
  │   func WithPort(port int) Option {               │
  │       return func(p *Product) { p.port = port }  │
  │   }                                              │
  │                                                  │
  │   func WithTimeout(d time.Duration) Option { … } │
  └──────────────────────────────────────────────────┘
```

**Roles:**
- **Product** — the struct being built; unexported fields force construction through `New...`
- **Constructor** — sets defaults, then applies all options in order
- **Option** — a `func(*Product)` returned by each `WithXxx` helper; closed over its value

## When to use

Ask: "Does this struct have more than two or three optional fields, or do I want defaults to be clearly visible in the constructor?"

If yes, Functional Options will make the call site self-documenting and keep the constructor stable as fields grow.

| Signal | Example |
|---|---|
| Struct has many optional fields with sensible defaults | HTTP server with port, timeout, TLS, compression, logging |
| You want to avoid breaking existing callers when adding new options | Library code — new `WithXxx` function doesn't change existing signatures |
| You want named, readable construction at the call site | `NewClient(url, WithRetries(3))` vs `NewClient(url, 3, 0, false, nil)` |
| Options need validation but you still want a clean API | Validate inside the option function or accumulate errors in classic Builder |

| Problem | Product | Option examples |
|---|---|---|
| HTTP server | `Server` | `WithPort`, `WithTimeout`, `WithTLS` |
| Logger | `Logger` | `WithLevel`, `WithOutput`, `WithFormat` |
| Database pool | `Pool` | `WithMaxConns`, `WithIdleTimeout`, `WithDSN` |
| gRPC client | `Client` | `WithBlock`, `WithInsecure`, `WithCredentials` |
| Test fixture | `User` | `WithRole`, `WithEmail`, `WithPlan` |

## Common mistakes

| Mistake | Why it's a problem | Fix |
|---|---|---|
| Exporting the product's fields instead of using options | Callers bypass defaults and set fields directly — defaults become invisible | Keep product fields unexported; expose getters if read-back is needed |
| Making `Option` a method instead of a type | `s.SetPort(9090)` looks like mutation, not construction; loses the fluent call-site style | Keep `Option` as a standalone `func(*Product)` returned by `WithXxx` |
| Forgetting to set defaults before applying options | Zero values silently win; `port: 0` is valid Go but not a valid port | Always initialize the product to its defaults in the constructor before looping over options |
| Putting validation logic in every option | Validation scattered in many small functions is hard to reason about as a whole | Validate in `Build()` (classic Builder) or add a `Validate() error` method on the product |
| One option per field, all options always required | If callers must always pass the same five options, they are not really optional — make them required constructor parameters | Required fields go in the constructor signature; optional fields become `WithXxx` options |
| Using functional options when there are only 1–2 fields | Overkill; a plain constructor is simpler | Add functional options only when the number of optional fields grows beyond 2–3 |

## Exercises

**Exercise 1 — HTTP server config:**

Build an HTTP server configuration using functional options:

- `Server` struct with unexported fields: `host string`, `port int`, `timeout time.Duration`, `maxConns int`, `readOnly bool`
- Constructor: `NewServer(host string, opts ...Option) *Server`
  - Defaults: `port = 8080`, `timeout = 30s`, `maxConns = 100`, `readOnly = false`
- Options: `WithPort(int)`, `WithTimeout(time.Duration)`, `WithMaxConns(int)`, `WithReadOnly()`
- Getters: `Port() int`, `Timeout() time.Duration`, `MaxConns() int`, `IsReadOnly() bool`
- Write tests that verify:
  - A server built with no options has the correct defaults
  - Each option overrides only its field and leaves others at their defaults
  - Chaining multiple options applies all of them

**Exercise 2 — Logger builder:**

Build a configurable logger using the classic Builder pattern (with validation at `Build()`):

- `Logger` struct with unexported fields: `level string`, `output io.Writer`, `prefix string`
- `LoggerBuilder` struct with the same fields plus an `err error` field for accumulated validation errors
- `NewLoggerBuilder() *LoggerBuilder` — sets defaults: `level = "info"`, `output = os.Stdout`, `prefix = ""`
- Methods on `*LoggerBuilder`:
  - `WithLevel(level string) *LoggerBuilder` — valid values: `"debug"`, `"info"`, `"warn"`, `"error"`; set `b.err` if invalid
  - `WithOutput(w io.Writer) *LoggerBuilder`
  - `WithPrefix(prefix string) *LoggerBuilder`
  - `Build() (*Logger, error)` — returns the accumulated error if any
- `Logger` method: `Log(msg string)` — prints `[PREFIX][LEVEL] msg` to the output writer
- Write tests that verify:
  - `Build()` returns an error when an invalid level is set
  - A logger with a custom prefix and level formats output correctly
  - Setting output to a `bytes.Buffer` lets tests capture log output

**Exercise 3 — Query builder:**

Build a SQL-like query builder using functional options:

- `Query` struct with unexported fields: `table string`, `conditions []string`, `limit int`, `offset int`, `orderBy string`
- Constructor: `NewQuery(table string, opts ...QueryOption) *Query`
  - Defaults: `limit = 50`, `offset = 0`, no conditions, no order
- Options: `WithCondition(condition string)`, `WithLimit(int)`, `WithOffset(int)`, `WithOrderBy(column string)`
  - `WithCondition` appends to the conditions slice (can be called multiple times)
- Method: `Build() string` — returns a string like:
  `SELECT * FROM users WHERE age > 18 AND active = true ORDER BY name LIMIT 10 OFFSET 20`
  - Omit `WHERE` clause if no conditions; omit `ORDER BY` if not set
- Write tests that verify:
  - A query with no options produces `SELECT * FROM <table> LIMIT 50`
  - Multiple `WithCondition` calls all appear in the WHERE clause
  - `Build()` assembles all parts in the correct SQL order
