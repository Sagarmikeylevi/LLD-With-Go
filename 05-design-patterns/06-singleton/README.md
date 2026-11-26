# Topic 06: Singleton Pattern

## What it is

The Singleton pattern **ensures a type has only one instance and provides a single global access point to it**. No matter how many times or from how many goroutines the accessor is called, it always returns the same object.

In Go, the idiomatic implementation uses `sync.Once` — a standard library primitive that guarantees a function runs exactly once, even under concurrent access. This replaces the verbose double-checked locking you would write in Java or C++.

This pattern shows up wherever exactly one instance must coordinate shared state: database connection pools, configuration managers, loggers, caches, service registries, and ID generators.

## The problem it solves

You have a resource that is expensive to create and must be shared across the entire program. Without any guard, every caller that calls `New...` gets its own copy:

```go
type DBPool struct {
    connections []*sql.DB
    maxSize     int
}

func NewDBPool(dsn string, maxSize int) *DBPool {
    conns := make([]*sql.DB, maxSize)
    for i := range conns {
        db, _ := sql.Open("postgres", dsn)
        conns[i] = db
    }
    return &DBPool{connections: conns, maxSize: maxSize}
}
```

```go
// In service A
poolA := NewDBPool(dsn, 10)

// In service B — a second independent pool is opened
poolB := NewDBPool(dsn, 10)
```

This creates three problems:

1. **Wasted resources** — each call opens a full set of connections; with 10 services you now have 100 open connections instead of 10
2. **State divergence** — if the pool tracks metrics or a connection queue, each instance tracks its own; no single view of pool health
3. **No enforcement** — there is nothing in the type system stopping a third caller from creating a third pool; the constraint exists only in developer discipline

The global variable approach is a half-fix:

```go
var pool *DBPool // global, but nothing prevents assignment

func init() {
    pool = NewDBPool(dsn, 10)
}
```

This is not thread-safe if initialization is lazy, and `init()` runs eagerly at startup even if the pool is never used. It also cannot propagate initialization errors.

## How it solves it

Combine a package-level pointer, a `sync.Once`, and a constructor-style accessor:

```go
import "sync"

type DBPool struct {
    connections []*sql.DB
    maxSize     int
}

var (
    instance *DBPool
    once     sync.Once
)

func GetDBPool() *DBPool {
    once.Do(func() {
        instance = &DBPool{
            maxSize:     10,
            connections: make([]*sql.DB, 10),
        }
        // expensive setup runs exactly once
    })
    return instance
}
```

`sync.Once.Do` guarantees:
- The function passed to it runs **at most once**, even if thousands of goroutines call `GetDBPool` simultaneously
- All goroutines that arrive while initialization is in progress **block** until it completes; they then receive the same initialized instance
- After the first call, subsequent calls skip `Do` entirely and return immediately — no lock contention

```go
// From any number of goroutines or packages:
p1 := GetDBPool()
p2 := GetDBPool()
// p1 == p2 — same pointer, guaranteed
```

### Injecting dependencies at startup

When the singleton needs external configuration (a DSN, a file path, an `io.Writer`), initialize it once from `main` or a setup function, then expose a getter:

```go
var (
    cfg  *Config
    once sync.Once
)

func InitConfig(path string) error {
    var initErr error
    once.Do(func() {
        data, err := os.ReadFile(path)
        if err != nil {
            initErr = err
            return
        }
        cfg = &Config{}
        initErr = json.Unmarshal(data, cfg)
    })
    return initErr
}

func GetConfig() *Config {
    return cfg // safe after InitConfig has been called
}
```

Call `InitConfig` once in `main`; every other package calls `GetConfig()`.

### Eager initialization

When the resource has no initialization error and startup cost is acceptable, initialize at package level:

```go
var defaultLogger = newLogger(os.Stdout, "INFO")

func GetLogger() *Logger {
    return defaultLogger
}
```

This is simpler — no `sync.Once` needed — but the instance is created even if never used, and you cannot control the order relative to other package-level variables.

### Why not just use a package-level variable directly?

A bare `var pool = NewDBPool(...)` is accessible and **reassignable** from anywhere. Any code can do `pool = nil` or `pool = NewDBPool(...)` and silently break every caller. The accessor function pattern hides the pointer and makes reassignment impossible from outside the package.

## The structure

```
  ┌────────────────────────────────────────────────────┐
  │                    package db                      │
  │                                                    │
  │   var instance *DBPool   ◄── unexported            │
  │   var once     sync.Once ◄── unexported            │
  │                                                    │
  │   func GetDBPool() *DBPool {                       │
  │       once.Do(func() {                             │
  │           instance = &DBPool{ … }                  │
  │       })                                           │
  │       return instance                              │
  │   }                                                │
  └────────────────────────────────────────────────────┘
                          │
                          │  returns same pointer every time
                          ▼
  ┌──────────────┐   ┌──────────────┐   ┌──────────────┐
  │  Caller A    │   │  Caller B    │   │  Caller C    │
  │              │   │              │   │              │
  │ GetDBPool()  │   │ GetDBPool()  │   │ GetDBPool()  │
  └──────────────┘   └──────────────┘   └──────────────┘
         │                  │                  │
         └──────────────────┴──────────────────┘
                            │
                     same *DBPool
```

**Roles:**
- **Instance variable** — unexported pointer; holds the single instance after first initialization
- **`sync.Once`** — unexported; guarantees the initializer runs exactly once under concurrent access
- **Accessor function** — the only exported entry point; callers never touch the pointer directly
- **Singleton struct** — the type whose instantiation is controlled; has no special code itself

## When to use

Ask: "Should there ever be more than one of these in a running program, and is shared state the entire point of this object?"

If yes to both, Singleton is appropriate.

| Signal | Example |
|---|---|
| Creating multiple instances would waste significant resources | Database connection pool — each instance opens a full set of TCP connections |
| All callers must see the same state | In-memory cache — a second cache instance would serve stale or inconsistent data |
| Initialization is expensive and should happen once | Parsing a large config file, loading an ML model, compiling regex patterns |
| A single coordinator must sequence access to a shared resource | ID generator — two instances would produce colliding IDs |

| Problem | Singleton |
|---|---|
| Database / cache connection pool | `GetDBPool()` |
| App-wide configuration | `GetConfig()` |
| Centralized logger | `GetLogger()` |
| Unique ID generator | `GetIDGenerator()` |
| Feature flag service | `GetFeatureFlags()` |
| Event bus / pub-sub broker | `GetEventBus()` |

## Common mistakes

| Mistake | Why it's a problem | Fix |
|---|---|---|
| Using a bare global variable instead of an accessor | Any package can reassign or nil out the pointer, silently breaking all callers | Keep the pointer unexported; expose only a getter function |
| Not using `sync.Once` for lazy initialization | A naive `if instance == nil { instance = New... }` has a race condition — two goroutines can both pass the nil check and create two instances | Always use `sync.Once` for lazy initialization; use the race detector (`go test -race`) to catch this |
| Storing mutable state inside the singleton that callers modify directly | Concurrent writes without synchronization cause data races | Protect internal state with a `sync.Mutex` or use channels; the singleton being one instance does not make its fields goroutine-safe automatically |
| Making everything a singleton for "convenience" | Global state makes code harder to test, reason about, and change — anything that depends on the singleton is implicitly coupled to it | Only use Singleton when exactly-one is a genuine system constraint, not just a convenience |
| Testing code that calls `GetXxx()` directly | Tests share the same singleton instance; one test's side effects leak into the next | Accept interfaces at the boundary (`func NewService(pool DBPooler)`) so tests can inject a mock; the singleton is wired in `main`, not in business logic |
| Reinitializing the singleton between tests with `once = sync.Once{}` | This resets package-level state across tests — only works if the package is not imported anywhere else; fragile and test-order-dependent | Design singletons so they are injected as dependencies rather than fetched globally inside the code under test |

## Exercises

**Exercise 1 — Configuration manager:**

Build a thread-safe configuration singleton:

- `Config` struct with fields: `DBHost string`, `DBPort int`, `LogLevel string`, `MaxRetries int`
- Package-level `InitConfig(path string) error` — reads a JSON file and populates the singleton; subsequent calls are no-ops (use `sync.Once`)
- Package-level `GetConfig() *Config` — returns the initialized config; panics with a clear message if called before `InitConfig`
- Write tests that verify:
  - `GetConfig()` returns the same pointer on every call
  - Calling `InitConfig` with a valid JSON file populates all fields correctly
  - `GetConfig()` panics if called before `InitConfig`
  - Two goroutines calling `InitConfig` concurrently do not race (run with `-race`)

**Exercise 2 — Unique ID generator:**

Build a goroutine-safe sequential ID generator as a singleton:

- `IDGenerator` struct with an unexported `counter int64` and a `sync.Mutex`
- `GetIDGenerator() *IDGenerator` — returns the singleton (use `sync.Once`)
- Method `Next() int64` — increments and returns the next ID; must be safe for concurrent use
- Write tests that verify:
  - `GetIDGenerator()` returns the same pointer on every call
  - IDs returned by `Next()` are strictly increasing starting from 1
  - 100 goroutines each calling `Next()` 10 times produce exactly 1 000 unique IDs with no duplicates (run with `-race`)

**Exercise 3 — Application logger:**

Build a configurable logger singleton:

- `Logger` struct with unexported fields: `level string`, `output io.Writer`, `mu sync.Mutex`
- `InitLogger(level string, output io.Writer)` — initializes the singleton once; subsequent calls are no-ops
- `GetLogger() *Logger` — returns the initialized logger
- Methods on `*Logger`:
  - `Info(msg string)` — writes `[INFO] msg\n` if level is `"info"` or `"debug"`
  - `Debug(msg string)` — writes `[DEBUG] msg\n` only if level is `"debug"`
  - `Error(msg string)` — always writes `[ERROR] msg\n`
- Write tests that verify:
  - `GetLogger()` always returns the same instance
  - `Info` output is suppressed when level is `"error"`
  - Passing a `bytes.Buffer` as the output writer lets tests capture log lines
  - Concurrent calls to `Info`, `Debug`, and `Error` do not interleave partial lines (run with `-race`)
