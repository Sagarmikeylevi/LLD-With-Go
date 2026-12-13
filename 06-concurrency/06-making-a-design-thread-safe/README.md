# Topic 06: Making a Design Thread Safe

## What it is

**Making a design thread safe** means taking a struct and ensuring its methods can be called from multiple goroutines simultaneously without corrupting its internal state.

The goal is not to bolt locking on from the outside. It is to design the type so that the caller never has to think about synchronization at all — they just call methods and the type handles safety internally.

```go
// Thread-safe by design — callers never touch a lock
type BankAccount struct {
    mu      sync.Mutex
    balance float64
}

func (a *BankAccount) Deposit(amount float64) {
    a.mu.Lock()
    defer a.mu.Unlock()
    a.balance += amount
}

func (a *BankAccount) Balance() float64 {
    a.mu.Lock()
    defer a.mu.Unlock()
    return a.balance
}
```

The caller deposits and reads the balance without knowing a Mutex exists. The lock is an implementation detail.

## The problem it solves

A naive struct is not safe to share across goroutines:

```go
type BankAccount struct {
    balance float64
}

func (a *BankAccount) Deposit(amount float64) {
    a.balance += amount // read + modify + write — not atomic
}
```

Shared across goroutines:

```go
account := &BankAccount{}
var wg sync.WaitGroup

for i := 0; i < 1000; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        account.Deposit(1.0) // 1000 goroutines racing on the same field
    }()
}

wg.Wait()
fmt.Println(account.Balance()) // expected 1000.0, could print anything
```

```
go run -race main.go
// DATA RACE: concurrent write to account.balance
```

The fix is not to ask callers to coordinate locks themselves — that leaks an implementation detail and is fragile. The fix is to embed the synchronization inside the type so safety is automatic and impossible to forget.

## The general strategy

Every thread-safe type follows the same three steps:

**1. Identify all shared mutable state.** Look at every field that gets read or written after the type is shared. That is what needs protection.

**2. Choose the right synchronization primitive.** Based on the access pattern of each field.

**3. Acquire the lock at every method boundary that touches protected state.** Methods that only read can use a read lock. Methods that write must use a write lock.

```
Step 1: What fields are shared and mutable?
  → balance float64

Step 2: What is the access pattern?
  → reads and writes in roughly equal proportion → sync.Mutex

Step 3: Protect every method that touches balance
  → Lock in Deposit, Withdraw, Balance
```

## Embedding a Mutex

The standard pattern is to embed the synchronization primitive directly in the struct as an unexported field:

```go
type SafeMap struct {
    mu   sync.Mutex
    data map[string]int
}

func (m *SafeMap) Set(key string, val int) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.data[key] = val
}

func (m *SafeMap) Get(key string) (int, bool) {
    m.mu.Lock()
    defer m.mu.Unlock()
    v, ok := m.data[key]
    return v, ok
}

func (m *SafeMap) Delete(key string) {
    m.mu.Lock()
    defer m.mu.Unlock()
    delete(m.data, key)
}
```

**Why embedded and unexported:**

- Unexported (`mu`, not `Mu`) — callers cannot accidentally lock it themselves, which would cause a deadlock if a method also locks it
- Embedded in the struct — the lock and the data it protects are always together; there is no way to access the data without having access to the lock

**Always allocate via a constructor or pointer:**

```go
// GOOD — mutex is part of the struct, allocated on the heap
account := &BankAccount{}

// BAD — copying a Mutex copies its lock state; original and copy are now desynchronised
account2 := *account // the mutex inside account2 is a copy
```

The Go vet tool will flag mutex copies.

## RWMutex for read-heavy designs

When reads significantly outnumber writes, an `RWMutex` allows all readers to proceed simultaneously while writers still get exclusive access:

```go
type Scoreboard struct {
    mu     sync.RWMutex
    scores map[string]int
}

// Write — exclusive lock
func (s *Scoreboard) SetScore(player string, score int) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.scores[player] = score
}

// Read — shared lock, multiple goroutines can hold this simultaneously
func (s *Scoreboard) GetScore(player string) (int, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    v, ok := s.scores[player]
    return v, ok
}
```

A common mistake is using `RLock` for a method that actually modifies state — multiple goroutines then enter a "read" section that writes, corrupting the data. If a method modifies any field, it must use `Lock`, not `RLock`.

## Atomic for simple numeric state

When a field is a single numeric value updated independently of everything else, `sync/atomic` avoids the overhead of a lock entirely:

```go
type HitCounter struct {
    hits atomic.Int64
}

func (c *HitCounter) Record() {
    c.hits.Add(1)
}

func (c *HitCounter) Total() int64 {
    return c.hits.Load()
}
```

No lock acquisition. No blocking. But this only works when the field is updated in complete isolation — if updating `hits` must be coordinated with updating another field (say, `uniqueIPs`), you need a Mutex to keep them consistent together.

## Multi-step operations and invariants

The most common thread-safety mistake is assuming that two individually-safe method calls are safe together:

```go
// BAD — two safe calls, but their combination is a race
if account.Balance() >= amount {   // lock acquired and released
    account.Withdraw(amount)       // another goroutine can drain balance here
}
```

Another goroutine can withdraw between the check and the act, pushing the balance negative. The check and the act must be one atomic operation under a single lock:

```go
// GOOD — the invariant "balance never goes negative" is enforced atomically
func (a *BankAccount) Withdraw(amount float64) error {
    a.mu.Lock()
    defer a.mu.Unlock()
    if a.balance < amount {
        return errors.New("insufficient funds")
    }
    a.balance -= amount // check and act happen under the same lock
    return nil
}
```

The rule: if the correctness of an operation depends on a condition remaining true between a check and an action, both must happen under the same lock.

## Never expose internal state by reference

Returning a pointer or a slice header to protected data breaks thread safety — the caller now has direct access to the internal state without holding the lock:

```go
type Store struct {
    mu    sync.Mutex
    items []string
}

// BAD — the caller receives the internal slice header
func (s *Store) Items() []string {
    s.mu.Lock()
    defer s.mu.Unlock()
    return s.items // caller can read and modify s.items without the lock
}

// GOOD — return a copy
func (s *Store) Items() []string {
    s.mu.Lock()
    defer s.mu.Unlock()
    result := make([]string, len(s.items))
    copy(result, s.items)
    return result
}
```

The same applies to maps. Never return the raw internal map — return a copy or a snapshot.

Scalar values (int, float64, bool, string) are always copied on return, so returning them directly under a lock is safe:

```go
func (a *BankAccount) Balance() float64 {
    a.mu.Lock()
    defer a.mu.Unlock()
    return a.balance // float64 is copied — this is safe
}
```

## Calling methods from other methods

A method that is already locked must not call another method on the same type that also tries to acquire the same lock — `sync.Mutex` is not reentrant and the goroutine will deadlock waiting for itself:

```go
// BAD — Withdraw calls Balance, which tries to Lock the same mutex
func (a *BankAccount) Withdraw(amount float64) error {
    a.mu.Lock()
    defer a.mu.Unlock()
    if a.Balance() < amount { // Balance() calls Lock() — DEADLOCK
        return errors.New("insufficient funds")
    }
    a.balance -= amount
    return nil
}
```

The fix is to extract the read into a private helper that does not lock:

```go
// private helper — no lock, only called from methods that already hold it
func (a *BankAccount) balance() float64 {
    return a.balance
}

func (a *BankAccount) Withdraw(amount float64) error {
    a.mu.Lock()
    defer a.mu.Unlock()
    if a.balance < amount { // direct field access — safe, we hold the lock
        return errors.New("insufficient funds")
    }
    a.balance -= amount
    return nil
}
```

The idiom in idiomatic Go is simply to access the field directly inside the method rather than going through another public method.

## Choosing the right primitive

| Scenario | Primitive |
|---|---|
| Struct with multiple fields, mixed reads and writes | `sync.Mutex` |
| Struct with heavy reads and rare writes (cache, registry) | `sync.RWMutex` |
| Single integer counter or flag | `sync/atomic` |
| Complex conditional logic (check-then-act) | `sync.Mutex` |
| Communicating results between goroutines | Channel |

When in doubt, start with `sync.Mutex`. It is simpler, harder to misuse, and usually fast enough. Only switch to `RWMutex` or atomic if profiling reveals contention.

## Full example — thread-safe rate limiter

A rate limiter allows at most N operations per second. Without a lock, the check-and-decrement is a classic race:

```go
// NOT thread safe
type RateLimiter struct {
    tokens    int
    capacity  int
    lastRefill time.Time
}

func (r *RateLimiter) Allow() bool {
    r.refill()          // read time + write tokens — not atomic
    if r.tokens > 0 {   // check
        r.tokens--      // act — another goroutine can consume the last token between check and act
        return true
    }
    return false
}
```

Thread-safe version:

```go
type RateLimiter struct {
    mu         sync.Mutex
    tokens     int
    capacity   int
    lastRefill time.Time
}

func NewRateLimiter(capacity int) *RateLimiter {
    return &RateLimiter{
        tokens:     capacity,
        capacity:   capacity,
        lastRefill: time.Now(),
    }
}

func (r *RateLimiter) Allow() bool {
    r.mu.Lock()
    defer r.mu.Unlock()

    now := time.Now()
    elapsed := now.Sub(r.lastRefill).Seconds()
    refilled := int(elapsed * float64(r.capacity))
    if refilled > 0 {
        r.tokens = min(r.capacity, r.tokens+refilled)
        r.lastRefill = now
    }

    if r.tokens > 0 {
        r.tokens--
        return true
    }
    return false
}

func min(a, b int) int {
    if a < b {
        return a
    }
    return b
}
```

The entire read-refill-check-consume sequence is one atomic operation. No goroutine can observe a partially-updated state.

## Common mistakes

| Mistake | Why it's a problem | Fix |
|---|---|---|
| Exporting the mutex field | Callers can lock/unlock it directly, causing deadlocks when methods also lock | Always keep the mutex unexported |
| Copying a struct that embeds a mutex | The copy and the original share no lock state — both think they're unlocked | Always use a pointer (`*T`) when passing structs that embed a mutex |
| Calling a locking method while holding the lock | `sync.Mutex` is not reentrant — goroutine deadlocks waiting for itself | Access fields directly inside locked methods; don't call other public methods |
| Using `RLock` in a method that writes | Multiple goroutines enter a "read" section that actually writes — data corruption | Methods that modify any field must use `Lock`, never `RLock` |
| Check-then-act across two method calls | Another goroutine acts between the check and the act — invariant is broken | Merge check and act into one method under a single lock |
| Returning a reference to internal slice or map | Caller modifies internal state without holding the lock | Return a copy: `make` + `copy` for slices; iterate and copy for maps |
| `defer mu.Unlock()` inside a loop | `defer` runs at function return, not at end of iteration — the lock is held for the entire loop, never released between iterations | Use explicit `mu.Lock()` / `mu.Unlock()` without defer inside loops |
| Locking more than necessary | Expensive work inside the critical section prevents other goroutines from making progress | Do expensive work outside the lock; only protect the actual state access |

## Key takeaways

| Concept | What it means |
|---|---|
| Thread safety is a property of the type | Callers should never need to manage locks themselves — safety is built into the methods |
| Embed the mutex, unexported | Keeps the lock co-located with the data it protects and hidden from callers |
| Protect every method that touches shared fields | Missing one is a data race — not an occasional bug, an undefined-behaviour guarantee |
| Check-then-act must be atomic | If a decision depends on a condition, the check and the action must happen under the same lock |
| Never return a reference to internal data | Returning a slice or map header gives callers unsynchronised access to internal state — always copy |
| Public methods must not call each other | Calling another locking method while holding the lock deadlocks — access fields directly |
| `RWMutex` for read-heavy types | Multiple readers simultaneously, one exclusive writer — only worthwhile when reads dominate |
| `atomic` for a single numeric field | Faster than a mutex for independent counters or flags, but cannot protect multi-field invariants |
| Always use a pointer | A struct with an embedded mutex must always be passed and stored as a pointer, never by value |

## Exercises

**Exercise 1 — Thread-safe bank account:**

Build a `BankAccount` that can be used safely from multiple goroutines:

- `BankAccount` has unexported fields `balance float64` and `sync.Mutex`
- Methods: `Deposit(amount float64)`, `Withdraw(amount float64) error` (returns `errors.New("insufficient funds")` if `balance < amount` without modifying balance), `Balance() float64`
- The check and the decrement in `Withdraw` must happen under the same lock — do not call `Balance()` from inside `Withdraw`
- In `main`, create one account and launch 100 goroutines that each call `Deposit(10.0)` and 100 goroutines that each call `Withdraw(5.0)` — use a `WaitGroup` to wait for all
- After `Wait`, print `Balance()` — it must always be exactly `500.0` (100×10 - 100×5)
- Run with `go run -race` to confirm no data races

**Exercise 2 — Thread-safe scoreboard with RWMutex:**

Build a leaderboard where reads and writes happen concurrently from many goroutines:

- `Scoreboard` has unexported fields `scores map[string]int` and `sync.RWMutex`; write a `NewScoreboard() *Scoreboard` constructor that initialises the map
- Methods:
  - `SetScore(player string, score int)` — write lock
  - `GetScore(player string) (int, bool)` — read lock
  - `TopN(n int) []string` — read lock; returns the names of the top N players by score, highest first (use a slice, sort it inside the lock, return it — it is a new slice, so returning it is safe)
- In `main`, launch 5 goroutines that each call `SetScore` for a unique player (e.g. `"alice"`, `"bob"`, ...) and 20 goroutines that each call `GetScore` for a random player name — use a `WaitGroup`
- After all goroutines finish, call `TopN(3)` and print the top 3 players
- Run with `go run -race` to confirm no data races

**Exercise 3 — Thread-safe event bus:**

Build a pub/sub event bus where subscribers and publishers run concurrently:

- `EventBus` has unexported fields `subs map[string][]func(string)` and `sync.RWMutex`; write a `NewEventBus() *EventBus` constructor
- Methods:
  - `Subscribe(event string, fn func(string))` — write lock; appends `fn` to `subs[event]`
  - `Publish(event string, payload string)` — read lock to copy the handler slice, then release the lock before calling the handlers (calling handlers under a lock causes a deadlock if any handler calls `Subscribe`)
- In `main`:
  - Subscribe 3 handlers to `"order.created"` — each prints `"handler <n>: received <payload>"`
  - Subscribe 2 handlers to `"order.shipped"`
  - Launch 5 goroutines that each call `Publish("order.created", "order-<i>")` and 3 goroutines that each call `Publish("order.shipped", "shipment-<i>")` concurrently with a `WaitGroup`
- Run with `go run -race` to confirm no data races; observe that all handlers are called for each published event

**Exercise 4 — Thread-safe connection pool:**

Build a simple fixed-size connection pool that hands out and returns string connections:

- `ConnectionPool` has unexported fields `conns []string` (available connections), `capacity int`, and `sync.Mutex`; write a `NewConnectionPool(capacity int) *ConnectionPool` constructor that fills `conns` with strings `"conn-1"`, `"conn-2"`, ... up to `capacity`
- Methods:
  - `Acquire() (string, bool)` — lock; if `len(conns) == 0` return `("", false)`; otherwise pop and return the last connection with `true`
  - `Release(conn string)` — lock; append `conn` back to `conns`
  - `Available() int` — lock; return `len(conns)`
- In `main`, create a pool of 5 connections and launch 20 goroutines; each goroutine calls `Acquire`, prints whether it got a connection, sleeps 10ms if it did (simulating use), then calls `Release`; use a `WaitGroup`
- After all goroutines finish, call `Available()` and verify it returns exactly 5 — all connections returned
- Run with `go run -race` to confirm no data races
