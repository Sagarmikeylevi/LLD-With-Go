# Topic 07: Decorator Pattern

## What it is

The Decorator pattern **wraps an object with another object that implements the same interface, adding behavior before or after the core operation — without modifying the original**.

The core idea: define a small interface, have your real implementation satisfy it, then write thin wrapper structs that also satisfy the same interface. Each wrapper holds a reference to the next layer and delegates to it. You stack decorators like rings on a finger: each ring adds something, the finger underneath never changes.

In Go, this is especially natural because interfaces are implicit and small. Any struct that holds an interface value and implements that same interface is a decorator. No inheritance, no special syntax, no base class required.

This pattern shows up constantly: HTTP middleware chains, logging/metrics around services, caching layers, retry wrappers, authorization checks, compression/encryption on I/O streams.

## The problem it solves

You have a working component and you want to bolt on extra behavior — logging, caching, metrics, retries. Without Decorator, the options are painful:

```go
type UserStore struct {
    db *sql.DB
}

func (s *UserStore) GetUser(id string) (*User, error) {
    row := s.db.QueryRow("SELECT * FROM users WHERE id = $1", id)
    // ... scan row ...
    return user, nil
}
```

**Option 1 — edit `UserStore` directly:**

```go
func (s *UserStore) GetUser(id string) (*User, error) {
    log.Printf("GetUser called: id=%s", id)
    start := time.Now()

    row := s.db.QueryRow("SELECT * FROM users WHERE id = $1", id)
    // ...

    log.Printf("GetUser done in %s", time.Since(start))
    return user, nil
}
```

Now logging is baked into storage logic. Want to turn logging off in tests? Can't. Want metrics without logging? Can't. Want to add a cache on top? Edit the same function again.

**Option 2 — boolean flags:**

```go
type UserStore struct {
    db          *sql.DB
    enableLog   bool
    enableCache bool
    enableMetrics bool
}
```

This becomes a combinatorial explosion: eight combinations for three flags, all in one struct, all tested together.

**Option 3 — a new type per combination:**

```go
type LoggingUserStore struct { inner *UserStore }
type CachingUserStore struct { inner *UserStore }
type LoggingCachingUserStore struct { inner *UserStore }
```

Three behaviors → seven types. Four behaviors → fifteen. This doesn't scale.

The root problem: **you are trying to compose independent concerns at the type level instead of at the value level**.

## How it solves it

Define an interface for the capability you want to extend. Implement it in the real struct. Then write each cross-cutting concern as its own thin wrapper:

```go
// The interface everything satisfies
type UserRepository interface {
    GetUser(id string) (*User, error)
    SaveUser(user *User) error
}

// The real implementation — just the DB logic
type UserStore struct {
    db *sql.DB
}

func (s *UserStore) GetUser(id string) (*User, error) { /* DB query */ }
func (s *UserStore) SaveUser(user *User) error        { /* DB insert */ }
```

Now add logging as a decorator:

```go
type LoggingStore struct {
    inner  UserRepository
    logger *log.Logger
}

func (l *LoggingStore) GetUser(id string) (*User, error) {
    l.logger.Printf("GetUser: id=%s", id)
    user, err := l.inner.GetUser(id)   // delegate to whatever is underneath
    if err != nil {
        l.logger.Printf("GetUser error: %v", err)
    }
    return user, err
}

func (l *LoggingStore) SaveUser(user *User) error {
    l.logger.Printf("SaveUser: id=%s", user.ID)
    return l.inner.SaveUser(user)
}
```

Add caching as another decorator:

```go
type CachingStore struct {
    inner UserRepository
    cache map[string]*User
}

func (c *CachingStore) GetUser(id string) (*User, error) {
    if u, ok := c.cache[id]; ok {
        return u, nil   // served from cache; inner is never called
    }
    user, err := c.inner.GetUser(id)
    if err == nil {
        c.cache[id] = user
    }
    return user, err
}

func (c *CachingStore) SaveUser(user *User) error {
    delete(c.cache, user.ID)   // invalidate
    return c.inner.SaveUser(user)
}
```

At the composition root, stack them in any order:

```go
// From inside out: DB → logging → caching
var repo UserRepository
repo = &UserStore{db: db}
repo = &LoggingStore{inner: repo, logger: logger}
repo = &CachingStore{inner: repo, cache: make(map[string]*User)}

// A GetUser call now: hits cache → if miss, logs → then queries DB
user, err := repo.GetUser("user-42")
```

Swap the order and you get different behavior:

```go
// Cache → DB, with logging only on cache misses
repo = &UserStore{db: db}
repo = &CachingStore{inner: repo, cache: make(map[string]*User)}
repo = &LoggingStore{inner: repo, logger: logger}
```

Adding a metrics decorator means writing one new struct and one `Wrap` call. Nothing else changes.

### Go's idiomatic form: HTTP middleware

The most prevalent use of Decorator in Go is `http.Handler` middleware. The pattern is identical:

```go
// http.Handler is the interface
type Handler interface {
    ServeHTTP(ResponseWriter, *Request)
}

// A middleware is a function that takes a Handler and returns a Handler
func WithLogging(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Printf("%s %s", r.Method, r.URL.Path)
        next.ServeHTTP(w, r)   // delegate
        log.Printf("done")
    })
}

func WithAuth(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        if !isValid(token) {
            http.Error(w, "Unauthorized", 401)
            return   // short-circuit — inner handler never called
        }
        next.ServeHTTP(w, r)
    })
}

// Stack them
mux := http.NewServeMux()
mux.HandleFunc("/api/users", handleUsers)

http.ListenAndServe(":8080", WithLogging(WithAuth(mux)))
```

The shape is the same: each layer receives the interface, optionally runs code before and/or after, and delegates to the next.

### Short-circuiting

A decorator is not required to call the inner layer. The `CachingStore` above skips the inner `GetUser` on a hit. The `WithAuth` middleware returns early on a bad token. This is intentional — it is part of the pattern's power.

### Wrapping `io.Reader` and `io.Writer`

The Go standard library is full of Decorator:

```go
// bufio.NewReader wraps any io.Reader with buffering
r := bufio.NewReader(os.Stdin)

// gzip.NewReader wraps any io.Reader with decompression
gz, _ := gzip.NewReader(file)

// Stack them
gz, _ := gzip.NewReader(bufio.NewReader(file))
```

Each layer satisfies `io.Reader` and wraps another `io.Reader`. The file at the bottom never changes.

## The structure

```
  ┌────────────────────────────────┐
  │      <<interface>>             │
  │      Component                 │
  │  + Operation() Result          │   ← the shared contract
  └────────────────────────────────┘
              ▲               ▲
              │               │
  ┌───────────────┐   ┌───────────────────────────┐
  │   Concrete    │   │       Decorator            │
  │   Component   │   │  - inner  Component        │
  │               │   │  + Operation() Result      │
  │  (real work)  │   │    // run extra logic      │
  └───────────────┘   │    // call inner.Operation │
                      │    // run more logic       │
                      └───────────────────────────┘
                                  ▲
                     ┌────────────┴─────────────┐
                     │                          │
              ┌─────────────┐          ┌─────────────┐
              │  Decorator A│          │  Decorator B│
              │  (logging)  │          │  (caching)  │
              └─────────────┘          └─────────────┘
```

**Roles:**
- **Component interface** — the small, stable contract that all layers implement; this is what makes stacking possible
- **Concrete component** — the real implementation; does the actual work; has no knowledge of decorators
- **Decorator** — holds an `inner Component`; implements the same interface; adds behavior around the delegation call
- **Stacked chain** — built at the composition root by wrapping values; callers hold only the outermost `Component`

## When to use

Ask: "Do I want to add behavior to a specific object at runtime, in a mix-and-match way, without changing its type?"

If yes, and the behaviors are independent of each other, Decorator is the right tool.

| Signal | Example |
|---|---|
| You need several independent behaviors that can be combined in any order | Logging + caching + metrics on a repository |
| Adding behavior to one instance without affecting others of the same type | Log only the production DB connection, not the test one |
| Cross-cutting concerns that should not live inside the core struct | Auth, rate-limiting, circuit-breaking around an HTTP handler |
| Wrapping standard library interfaces | Buffering, compression, encryption on `io.Reader`/`io.Writer` |
| Building a middleware chain | HTTP servers, gRPC interceptors, database query hooks |

| Problem | Interface | Decorators |
|---|---|---|
| Repository with logging and caching | `UserRepository` | `LoggingStore`, `CachingStore` |
| HTTP handler with auth and metrics | `http.Handler` | `WithAuth`, `WithMetrics` |
| File I/O with buffering and compression | `io.Reader` | `bufio.Reader`, `gzip.Reader` |
| gRPC client with retry and tracing | `ServiceClient` | `RetryClient`, `TracingClient` |
| Notification sender with rate limiting | `Notifier` | `RateLimitedNotifier`, `LoggingNotifier` |

## Common mistakes

| Mistake | Why it's a problem | Fix |
|---|---|---|
| Decorator implements only some methods of the interface | Callers that use the full interface get a compile error or zero behavior on the undecorated methods | Every decorator must implement every method on the interface — even if some just forward directly with `return d.inner.Method(args)` |
| Interface is too large | Adding a new method to the interface forces you to update every decorator, even ones that don't care about it | Keep the interface small and focused; split large interfaces into smaller ones |
| Storing the concrete type inside the decorator instead of the interface | `inner *UserStore` can't be swapped for another decorator in the chain — kills composability | Always store `inner ComponentInterface`, never `inner *ConcreteType` |
| Forgetting to forward context or error | A decorator that swallows errors or ignores `context.Context` silently breaks cancellation and observability | Pass `ctx` through; propagate errors; only suppress what you explicitly intend to |
| Applying Decorator when simple embedding suffices | If you only ever need one fixed combination, a plain struct with an embedded type is cleaner | Use Decorator when the combination varies; use embedding when it's always the same |
| Infinite recursion | A decorator accidentally calls its own method instead of `d.inner.Method` | Double-check every delegate call: it should reference `d.inner`, not `d` |

## Exercises

**Exercise 1 — Notification sender:**

Build a notification system where behaviors can be stacked:

- `Notifier` interface with one method: `Send(to string, message string) error`
- `EmailNotifier` struct — implements `Notifier`; "sends" an email by appending to a `[]string` log (for testability)
- Three decorators, each implementing `Notifier` and holding an `inner Notifier`:
  - `LoggingNotifier` — prints `"Sending to <to>: <message>"` before delegating; prints `"Send failed: <err>"` on error
  - `RetryNotifier` — has a `maxAttempts int`; retries the inner `Send` up to `maxAttempts` times on error; returns nil on first success
  - `RateLimitedNotifier` — has a `limit int` and a `sent int` counter; returns an error `"rate limit exceeded"` once `sent >= limit` without calling inner
- Write tests that verify:
  - `LoggingNotifier` logs before every send attempt
  - `RetryNotifier` calls inner multiple times when it fails and returns nil once inner succeeds
  - `RateLimitedNotifier` blocks sends beyond the limit
  - Stacking all three in order `RateLimit → Retry → Logging → Email` works end-to-end

**Exercise 2 — Repository with caching and metrics:**

Build a user repository with stackable decorators:

- `User` struct: `ID string`, `Name string`, `Email string`
- `UserRepository` interface: `GetUser(id string) (*User, error)` and `SaveUser(user *User) error`
- `InMemoryUserStore` — stores users in a `map[string]*User`; returns `"user not found"` error when missing
- Two decorators:
  - `CachingRepository` — holds `cache map[string]*User`; on `GetUser`, returns cached value if present; on `SaveUser`, invalidates the cache entry for that ID
  - `MetricsRepository` — holds counters `hits int`, `misses int`, `saves int`; increments `hits` when `GetUser` returns a non-nil user, `misses` on error, `saves` on `SaveUser`
- Write tests that verify:
  - After `SaveUser`, `GetUser` on `CachingRepository` returns the cached value without hitting the inner store
  - After `SaveUser`, the cache entry is invalidated and the next `GetUser` goes to the inner store
  - `MetricsRepository` correctly counts hits, misses, and saves
  - Stacking `Metrics → Cache → InMemoryStore` produces correct counts: a cache hit increments `hits` but does not create a `miss`

**Exercise 3 — HTTP middleware chain:**

Build a small HTTP handler with middleware decorators:

- A base `http.Handler` that reads a `name` query parameter and writes `"Hello, <name>!"` (use `"World"` if missing)
- Three middleware functions, each of type `func(http.Handler) http.Handler`:
  - `WithRequestLogging` — logs `"<METHOD> <path>"` before the handler runs
  - `WithAuth` — reads an `X-API-Key` header; calls the next handler if the key equals `"secret-key"`; otherwise writes `401 Unauthorized` and short-circuits
  - `WithRecovery` — wraps the next handler in a `recover()`; on panic, writes `500 Internal Server Error` and logs the panic value
- Write tests using `httptest.NewRecorder` and `httptest.NewRequest` that verify:
  - A request with the correct API key reaches the base handler and returns `200`
  - A request with a missing or wrong key returns `401` and the base handler is never called
  - A panicking handler wrapped with `WithRecovery` returns `500` instead of crashing the test
  - The full chain `WithRequestLogging(WithAuth(WithRecovery(base)))` works end-to-end
