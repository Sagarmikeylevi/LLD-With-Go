# Topic 02: Mutex, RWMutex & Atomic

## What it is

When multiple goroutines read and write shared state, you get a **data race** — the final value depends on which goroutine happens to run first. The result is unpredictable and the bug is nearly impossible to reproduce reliably.

Go provides three tools to protect shared state:

- **`sync.Mutex`** — one goroutine at a time, readers and writers alike
- **`sync.RWMutex`** — multiple readers simultaneously, but only one writer at a time
- **`sync/atomic`** — lock-free operations for simple numeric types

## The problem they solve

Consider a counter shared across goroutines:

```go
var (
    counter int
    wg      sync.WaitGroup
)

for i := 0; i < 1000; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        counter++ // read, increment, write — not atomic
    }()
}

wg.Wait()
fmt.Println(counter) // expected 1000, could print anything
```

`counter++` looks like one operation but compiles to three:
1. Read the current value of `counter`
2. Add 1
3. Write the result back

If two goroutines execute these steps at the same time, they both read the same value, both add 1, and both write back — effectively losing one increment. Run this 1000 times and the final value could be anywhere from 1 to 1000.

Go's race detector will catch this:

```
go run -race main.go
// DATA RACE: concurrent write to counter
```

After adding a Mutex, the same code becomes safe:

```go
var (
    mu      sync.Mutex
    counter int
    wg      sync.WaitGroup
)

for i := 0; i < 1000; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        mu.Lock()
        defer mu.Unlock()
        counter++ // only one goroutine executes this at a time
    }()
}

wg.Wait()
fmt.Println(counter) // always prints 1000
```

Notice both `sync.Mutex` and `sync.WaitGroup` are needed here — they solve different problems:

| Tool | Question it answers |
|---|---|
| `sync.Mutex` | Is it safe to access `counter` right now? |
| `sync.WaitGroup` | Have all goroutines finished? |

The Mutex prevents corrupted writes. The WaitGroup ensures `main` doesn't print before all goroutines are done.

## sync.Mutex

A `Mutex` (mutual exclusion lock) allows only one goroutine to execute the critical section at a time. All others block until the lock is released.

```go
var (
    mu      sync.Mutex
    counter int
)

func increment() {
    mu.Lock()
    defer mu.Unlock() // always defer — released even on panic or early return
    counter++
}
```

| Method | What it does |
|---|---|
| `mu.Lock()` | Acquire the lock — blocks if another goroutine holds it |
| `mu.Unlock()` | Release the lock — unblocks one waiting goroutine |

**Always `defer mu.Unlock()`** immediately after `mu.Lock()`. If you unlock manually and the function returns early, you have a deadlock.

**Keep the critical section small.** Only protect the lines that actually access shared state. Long critical sections kill concurrency — goroutines that could be doing useful work are waiting for the lock.

```go
// BAD — entire function is locked, including expensive work
func process(mu *sync.Mutex, data []int) int {
    mu.Lock()
    defer mu.Unlock()
    result := expensiveComputation(data) // doesn't touch shared state
    sharedCounter++
    return result
}

// GOOD — only the shared state access is locked
func process(mu *sync.Mutex, data []int) int {
    result := expensiveComputation(data) // runs concurrently

    mu.Lock()
    defer mu.Unlock()
    sharedCounter++
    return result
}
```

## sync.RWMutex

### Why reads need protection too

The confusion is natural — reads feel safe. But the problem isn't two goroutines reading at the same time. The problem is **a goroutine reading while another is writing**.

```
Goroutine A (writing)       Goroutine B (reading)      score
────────────────────────────────────────────────────────────
starts writing 250                                       200
halfway done...
                            reads score          →       ??  ← corrupt, mid-write
finishes writing                                         250
```

Goroutine B reads in the middle of a write and sees garbage. So reads must be protected — but only against concurrent writes, not against other reads.

---

### Step 1 — No lock (the problem)

```go
var (
    score int
    wg    sync.WaitGroup
)

// 1 writer
wg.Add(1)
go func() {
    defer wg.Done()
    for i := 1; i <= 5; i++ {
        score = i * 50               // WRITE — no protection
        time.Sleep(1 * time.Millisecond)
    }
}()

// 10 readers
for r := 1; r <= 10; r++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        for i := 0; i < 5; i++ {
            val := score             // READ — happening while writer may be mid-write
            fmt.Printf("reader %d sees score: %d\n", id, val)
            time.Sleep(1 * time.Millisecond)
        }
    }(r)
}

wg.Wait()
```

Run with `go run -race`:

```
WARNING: DATA RACE
Read at line 30:   val := score
Write at line 20:  score = i * 50
```

---

### Step 2 — Fix with sync.Mutex (works, but wastes concurrency)

```go
var (
    mu    sync.Mutex
    score int
)

// writer
mu.Lock()
score = i * 50
mu.Unlock()

// readers — also use the full exclusive lock
mu.Lock()
val := score
mu.Unlock()
```

Race is gone. But look at what happens when 10 readers all try to read at the same time:

```
reader 1  Lock ✅ → reads score
reader 2  Lock ❌ → waiting...
reader 3  Lock ❌ → waiting...
...
reader 10 Lock ❌ → waiting...
```

Reader 2 through 10 are blocked — even though two reads happening simultaneously is completely safe. This is wasted concurrency.

---

### Step 3 — Fix with sync.RWMutex (the right tool)

A `RWMutex` distinguishes between reads and writes:

- **Multiple goroutines can hold a read lock simultaneously** — reads don't block each other
- **A write lock is exclusive** — blocks all readers and other writers

```go
var (
    mu    sync.RWMutex  // only change here
    score int
)

// writer — full exclusive lock, same as before
for i := 1; i <= 5; i++ {
    mu.Lock()
    score = i * 50
    mu.Unlock()
    time.Sleep(1 * time.Millisecond)
}

// readers — read lock only
for i := 0; i < 5; i++ {
    mu.RLock()           // multiple goroutines can hold this at the same time
    val := score
    mu.RUnlock()
    fmt.Printf("reader %d sees score: %d\n", id, val)
    time.Sleep(1 * time.Millisecond)
}
```

Now:

```
reader 1   RLock ✅ → reads score
reader 2   RLock ✅ → reads score  (simultaneously, no waiting)
reader 3   RLock ✅ → reads score  (simultaneously, no waiting)
...
reader 10  RLock ✅ → reads score  (all 10 reading at the same time)

writer     Lock  ❌ → waits for all RLocks to finish, then writes exclusively
```

Same correctness as Mutex, but readers no longer block each other.

---

### The two rules of RWMutex

```
Reads  + Reads  = ✅ allowed simultaneously
Reads  + Write  = ❌ write waits for all reads to finish
Write  + Write  = ❌ only one writer at a time
```

| Method | What it does |
|---|---|
| `mu.RLock()` | Acquire a read lock — blocks only if a writer holds the lock |
| `mu.RUnlock()` | Release the read lock |
| `mu.Lock()` | Acquire the write lock — blocks until all readers and writers release |
| `mu.Unlock()` | Release the write lock |

**Use `RWMutex` when:** reads significantly outnumber writes. For roughly equal read/write workloads, `Mutex` is simpler and often equally fast.

## sync/atomic

For simple numeric operations (increment, decrement, compare-and-swap), the `sync/atomic` package provides lock-free operations directly at the hardware level. No lock acquisition, no blocking.

```go
import "sync/atomic"

var counter int64 // must be int32, int64, uint32, uint64, or uintptr

// Increment
atomic.AddInt64(&counter, 1)

// Read
val := atomic.LoadInt64(&counter)

// Write
atomic.StoreInt64(&counter, 0)

// Compare-and-swap — sets new value only if current value equals old
swapped := atomic.CompareAndSwapInt64(&counter, oldVal, newVal)
```

Atomic operations are **faster than a Mutex** for simple counters because they avoid lock contention entirely. But they only work for single-variable, single-operation scenarios — you can't atomically update two variables together.

Go 1.19+ also provides `atomic.Int64`, `atomic.Bool`, etc. as typed wrappers:

```go
var counter atomic.Int64

counter.Add(1)
val := counter.Load()
counter.Store(0)
```

## Choosing the right tool

| Scenario | Tool |
|---|---|
| Protecting a struct with multiple fields | `sync.Mutex` |
| Read-heavy cache or registry | `sync.RWMutex` |
| Single counter or flag shared across goroutines | `sync/atomic` |
| Complex conditional logic on shared state | `sync.Mutex` |
| Signalling between goroutines | Channel (covered in topic 03) |

## Full example — thread-safe counter

```go
type Counter struct {
    mu    sync.Mutex
    value int
}

func (c *Counter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.value++
}

func (c *Counter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.value
}

func main() {
    var wg sync.WaitGroup
    c := &Counter{}

    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            c.Increment()
        }()
    }

    wg.Wait()
    fmt.Println(c.Value()) // always prints 1000
}
```

## Common mistakes

| Mistake | Why it's a problem | Fix |
|---|---|---|
| Not deferring `Unlock` | An early return or panic leaves the mutex locked — all other goroutines deadlock waiting for it | Always `defer mu.Unlock()` immediately after `mu.Lock()` |
| Copying a Mutex | A copied Mutex carries the lock state — the copy and original are now independent and both think they're unlocked | Always use a pointer (`*sync.Mutex`) or embed the Mutex in a struct passed by pointer |
| Using `RLock` for a write | Multiple goroutines enter the "read" section simultaneously and corrupt shared state | Write operations must always use `Lock`, never `RLock` |
| Locking more than necessary | Expensive work inside the critical section prevents other goroutines from making progress | Do expensive work outside the lock; only protect the actual shared state access |
| Unlocking a Mutex that isn't locked | Causes a panic at runtime | Ensure every `Lock` has a matching `Unlock` — use `defer` to guarantee this |
| Using `int` with `sync/atomic` | Atomic functions require `int32`, `int64`, `uint32`, `uint64` — not plain `int` | Declare atomic variables as `int64` or use the `atomic.Int64` type |
| Deadlock — locking the same Mutex twice | A goroutine that calls `Lock` while already holding the lock blocks itself forever | Go's `sync.Mutex` is not reentrant — never call `Lock` from a function that already holds the lock |
| `defer mu.Unlock()` inside a loop | `defer` runs when the function returns, not at the end of each iteration — the lock is never released between iterations, so the goroutine deadlocks on the second iteration | Use explicit `mu.Lock()` / `mu.Unlock()` without `defer` inside loops |

## Key takeaways

| Concept | What it means |
|---|---|
| Data race | Two goroutines access the same variable concurrently and at least one writes — result is undefined |
| `sync.Mutex` | Exclusive lock — one goroutine in the critical section at a time |
| `sync.RWMutex` | Multiple concurrent readers OR one exclusive writer |
| `sync/atomic` | Lock-free, hardware-level operations for single numeric variables |
| `defer mu.Unlock()` | Guarantees the lock is released even on early return or panic |
| Keep critical sections small | Only protect shared state access — do expensive work outside the lock |
| Mutex is not reentrant | A goroutine cannot acquire the same Mutex twice — it will deadlock |
| Embed, don't export | A Mutex that protects a struct's fields should live inside the struct, not be passed separately |

## Exercises

**Exercise 1 — Thread-safe counter:**

Build a `SafeCounter` struct that can be incremented concurrently:

- `SafeCounter` has an unexported `value int` and a `sync.Mutex`
- Methods: `Increment()`, `Decrement()`, `Value() int`
- In `main`, launch 500 goroutines that each call `Increment` and 500 that each call `Decrement`, all using a WaitGroup
- After `Wait`, `Value()` must return exactly 0
- Run with `go run -race` to confirm there are no data races

**Exercise 2 — Read-heavy cache with RWMutex:**

Build a simple in-memory string cache using `sync.RWMutex`:

- `Cache` struct with an unexported `map[string]string` and a `sync.RWMutex`
- Methods: `Set(key, value string)`, `Get(key string) (string, bool)`, `Delete(key string)`
- `Set` and `Delete` must use the write lock; `Get` must use the read lock
- In `main`, launch 10 writer goroutines (each sets one key) and 100 reader goroutines (each reads a random key) concurrently with a WaitGroup
- Run with `go run -race` to confirm no data races

**Exercise 3 — Atomic hit counter:**

Build a request hit counter using `sync/atomic`:

- Declare a package-level `var hits atomic.Int64`
- Write a `RecordHit()` function that atomically increments `hits`
- Write a `HitCount() int64` function that atomically loads and returns `hits`
- Launch 1000 goroutines each calling `RecordHit()`, wait for all to finish, then print the total
- Verify: total must always be exactly 1000 — run it several times to confirm
