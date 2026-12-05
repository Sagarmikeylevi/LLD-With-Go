# Topic 01: Goroutines & WaitGroup

## What it is

A **goroutine** is a lightweight, concurrently executing function managed by the Go runtime. You launch one with the `go` keyword. The Go runtime multiplexes goroutines onto OS threads automatically — you can run thousands of goroutines with a fraction of the memory a thread would cost.

`sync.WaitGroup` is the standard mechanism for waiting on a known number of goroutines to finish before proceeding.

Together, these two primitives are the foundation of every concurrent program in Go.

## The problem they solve

Consider a function that fetches data from multiple sources:

```go
func fetchAll() {
    fetchUserData()       // 300ms
    fetchOrderData()      // 400ms
    fetchInventoryData()  // 200ms
}
```

This runs sequentially — total time: ~900ms. The operations are independent, so there's no reason to wait for one before starting the next.

The naive fix is to reach for `go`:

```go
func fetchAll() {
    go fetchUserData()
    go fetchOrderData()
    go fetchInventoryData()
    // returns immediately — goroutines may not have run yet
}
```

This runs all three concurrently (~400ms), but `fetchAll` returns before any goroutine completes. If `main` exits, all goroutines are killed. The data never arrives.

The problem: **how do you launch concurrent work and know when all of it is done?**

## Goroutines

A goroutine is started by prefixing any function call with `go`:

```go
go fmt.Println("I run concurrently")

go func() {
    // anonymous goroutine
    fmt.Println("also concurrent")
}()
```

The calling goroutine does not wait — it moves on immediately. The launched goroutine runs independently, scheduled by the Go runtime.

Goroutines are cheap: initial stack size is ~2KB (versus ~1MB for an OS thread). It's normal to have hundreds or thousands running simultaneously.

**The lifecycle problem:** `main` itself runs in a goroutine. When it returns, the program exits — taking every other goroutine with it, regardless of whether they finished.

```go
func main() {
    go func() {
        time.Sleep(100 * time.Millisecond)
        fmt.Println("done") // never printed if main exits first
    }()
    // main exits here — goroutine is killed
}
```

## sync.WaitGroup

`sync.WaitGroup` maintains a counter. You increment it before launching each goroutine, decrement it when the goroutine finishes, and block until it hits zero.

| Method | What it does |
|---|---|
| `wg.Add(n)` | Increment the counter by `n`. Call before launching goroutines |
| `wg.Done()` | Decrement the counter by 1. Call when a goroutine completes |
| `wg.Wait()` | Block the calling goroutine until the counter reaches 0 |

The canonical pattern:

```go
var wg sync.WaitGroup

for i := range items {
    wg.Add(1)
    go func(item Item) {
        defer wg.Done() // always defer — runs even if the goroutine panics
        process(item)
    }(items[i])  // pass loop variable explicitly — avoid closure capture bugs
}

wg.Wait() // blocks here until all goroutines call Done
```

Three rules to avoid bugs:
1. **Call `Add` before launching the goroutine** — if you call `Add` inside the goroutine, `Wait` might return before `Add` is even called
2. **Always `defer wg.Done()`** — if the goroutine returns early or panics, the counter still decrements correctly
3. **Pass loop variables as arguments** — a goroutine that closes over a loop variable will capture the variable by reference, not by value

## The closure capture bug

This is the most common goroutine mistake:

```go
// WRONG — all goroutines capture the same 'i'
for i := 0; i < 5; i++ {
    go func() {
        fmt.Println(i) // likely prints "5 5 5 5 5"
    }()
}

// CORRECT — pass 'i' as an argument so each goroutine gets its own copy
for i := 0; i < 5; i++ {
    go func(n int) {
        fmt.Println(n) // prints 0 1 2 3 4 (in some order)
    }(i)
}
```

As of Go 1.22, the loop variable capture issue is fixed for `for range` loops — each iteration gets its own variable. But the explicit argument form is still considered clearest for goroutines.

## Concurrency is not parallelism

Launching goroutines does not guarantee they run simultaneously on different CPU cores. The Go scheduler decides how to map goroutines onto OS threads. By default Go uses `GOMAXPROCS = number of CPU cores`, so goroutines do run in parallel on multi-core machines — but the correctness of your program must not depend on the scheduling order.

```go
// This output order is non-deterministic — could be 0 1 2 or 2 0 1 or anything
for i := 0; i < 3; i++ {
    go func(n int) {
        fmt.Println(n)
    }(i)
}
```

Write concurrent code that is correct for **any** interleaving.

## Full example — concurrent fetch with WaitGroup

```go
func fetchAll(userIDs []string) {
    var wg sync.WaitGroup

    for _, id := range userIDs {
        wg.Add(1)
        go func(userID string) {
            defer wg.Done()
            result := fetchUser(userID) // simulated network call
            fmt.Printf("fetched user %s: %v\n", userID, result)
        }(id)
    }

    wg.Wait()
    fmt.Println("all users fetched")
}
```

Total time: approximately the slowest single `fetchUser` call, not the sum of all of them.

## When to use

| Signal | Example |
|---|---|
| Independent work that can overlap | Fetching data from multiple APIs simultaneously |
| CPU-bound tasks that benefit from parallelism | Processing a large slice by splitting it across goroutines |
| Fire-and-forget background work | Sending an audit log entry without blocking the request handler |
| Known number of tasks that must all complete before proceeding | Validating N items in parallel, then collecting results |

**Do not use goroutines** just to make something look asynchronous. A goroutine without a synchronization mechanism (WaitGroup, channel, mutex) is a data race waiting to happen.

## Common mistakes

| Mistake | Why it's a problem | Fix |
|---|---|---|
| Calling `wg.Add(1)` inside the goroutine | `Wait` can return before `Add` is called — counter never increments in time | Always call `Add` before the `go` statement |
| Not deferring `wg.Done()` | An early return or panic leaves the counter > 0 and `Wait` blocks forever | Always `defer wg.Done()` as the first line in the goroutine |
| Closing over a loop variable | All goroutines see the final value of the loop variable, not the value at launch | Pass the variable as an argument to the goroutine function |
| Reusing a WaitGroup before it reaches zero | Calling `Add` on a WaitGroup that is being waited on causes a panic | Use a fresh WaitGroup for each batch of goroutines |
| Sharing a WaitGroup by value | Copying a WaitGroup copies its internal state — the copy and original diverge | Always pass WaitGroup by pointer (`*sync.WaitGroup`) or use it as a local value |
| Goroutine leak — no path to Done | A goroutine blocks forever (e.g., waits on a channel nobody writes to) | Ensure every goroutine has a guaranteed path to `Done` — use context for cancellation |

## Key takeaways

| Concept | What it means |
|---|---|
| `go fn()` | Launches `fn` as a goroutine — caller does not wait |
| Goroutines are cheap | ~2KB initial stack; thousands are normal |
| `main` does not wait | If `main` returns, all goroutines are killed immediately |
| `wg.Add` before `go` | Increment the counter before the goroutine starts, not inside it |
| `defer wg.Done()` | Guarantee decrement even on early return or panic |
| Pass loop vars as args | Prevents closure capture of a shared variable |
| Non-deterministic order | Never assume goroutines run in launch order |
| Concurrency ≠ parallelism | Goroutines can interleave on one core or run simultaneously on many |

## Exercises

**Exercise 1 — Parallel task runner:**

Build a simple parallel task runner using goroutines and a WaitGroup:

- Define a `Task` struct with `ID int` and `Name string`
- Write a `Run(task Task)` function that simulates work with `time.Sleep(50 * time.Millisecond)` and prints `"task <ID> (<Name>) done"`
- In `main`, create a slice of 5 tasks and run all of them concurrently using goroutines
- Use a `WaitGroup` to block until all tasks have completed, then print `"all tasks complete"`
- Verify: total wall time should be ~50ms, not ~250ms (run 5 tasks concurrently, not sequentially)

**Exercise 2 — Concurrent result collection:**

Extend Exercise 1 to collect results from goroutines without any locking:

- Add a `Result` struct with `TaskID int` and `Output string`
- Each goroutine should produce a `Result` (e.g., `Output: "processed task <ID>"`)
- Pre-allocate `results := make([]Result, len(tasks))` before the loop
- Each goroutine writes to its own index (`results[i] = ...`) — this is safe because no two goroutines touch the same slot
- After `Wait`, print all results and verify there are exactly 5

**Exercise 3 — Spot the bugs:**

Three functions below each contain a goroutine or WaitGroup bug. Identify and fix each:

```go
// Bug 1
func runAll(tasks []string) {
    var wg sync.WaitGroup
    for _, t := range tasks {
        go func() {
            wg.Add(1)
            defer wg.Done()
            fmt.Println(t)
        }()
    }
    wg.Wait()
}
```

```go
// Bug 2
func runAll(tasks []string) {
    var wg sync.WaitGroup
    for _, t := range tasks {
        wg.Add(1)
        go func() {
            defer wg.Done()
            fmt.Println(t) // Go < 1.22
        }()
    }
    wg.Wait()
}
```

```go
// Bug 3
func runBatch(wg sync.WaitGroup, task string) {
    wg.Add(1)
    go func() {
        defer wg.Done()
        fmt.Println(task)
    }()
}

func main() {
    var wg sync.WaitGroup
    runBatch(wg, "task-1")
    runBatch(wg, "task-2")
    wg.Wait()
}
```
