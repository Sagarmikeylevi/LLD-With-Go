# Topic 05: Context

## What it is

A **context** carries a cancellation signal, a deadline, and optional request-scoped values across a call chain. Every function in the chain receives the same context and can react when it is cancelled — without needing extra channels, flags, or shared variables.

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

result, err := doWork(ctx)
```

The Go standard library builds this on a single interface:

```go
type Context interface {
    Done()     <-chan struct{}  // closed when this context is cancelled
    Err()      error           // nil, or the reason for cancellation
    Deadline() (time.Time, bool) // the deadline, if any
    Value(key any) any         // request-scoped value for key
}
```

You never implement this interface yourself. The `context` package provides four constructor functions that return concrete implementations.

## The problem it solves

Imagine you send a request to a web server that fans out to three downstream services:

```go
func handleRequest() {
    go callServiceA()
    go callServiceB()
    go callServiceC()
}
```

The client gives up and closes the connection after 1 second. But your goroutines keep running — holding database connections, making network calls, consuming memory — for another 30 seconds until they finally finish or time out on their own.

This is a resource leak driven by lack of propagated cancellation.

With context:

```go
func handleRequest(ctx context.Context) {
    go callServiceA(ctx)
    go callServiceB(ctx)
    go callServiceC(ctx)
}
```

Now, when the request's context is cancelled (client disconnected, deadline exceeded), every function downstream that checks `ctx.Done()` exits immediately. One cancellation propagates through the entire call tree — no manual coordination required.

## The context tree

Contexts form a tree. Every context has a parent. When a parent is cancelled, all of its children are cancelled automatically — the cancellation flows down.

```
context.Background()
        │
        ├── WithTimeout(5s)         ← request handler
        │       │
        │       ├── WithCancel()    ← database query
        │       │
        │       └── WithValue(key)  ← outbound API call
        │
        └── WithTimeout(10s)        ← background job
```

Cancelling "request handler" immediately cancels "database query" and "outbound API call". Cancelling "background job" has no effect on the other branch.

A child context can also be cancelled before its parent — for example, a database query has a 1s timeout within a 5s request context. The query times out first; the request continues with an error.

## context.Background and context.TODO

`context.Background()` is the root of every context tree. It is never cancelled, has no deadline, and carries no values. Use it at the top level — in `main`, in a server handler, or at the start of a test.

`context.TODO()` is identical to `Background()` but signals intent: "I know a context is needed here and I'll add it later." It is a placeholder for work in progress.

```go
func main() {
    ctx := context.Background() // root context — lives for the program's lifetime
    runPipeline(ctx)
}
```

## WithCancel — manual cancellation

`context.WithCancel` returns a child context and a `cancel` function. Calling `cancel()` closes `ctx.Done()` and sets `ctx.Err()` to `context.Canceled`.

```go
func main() {
    ctx, cancel := context.WithCancel(context.Background())

    go worker(ctx)

    time.Sleep(2 * time.Second)
    cancel() // tell the worker to stop
    time.Sleep(100 * time.Millisecond) // give it time to exit
}

func worker(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            fmt.Println("worker stopped:", ctx.Err()) // context.Canceled
            return
        default:
            fmt.Println("working...")
            time.Sleep(500 * time.Millisecond)
        }
    }
}
```

```
working...
working...
working...
working...
worker stopped: context canceled
```

**Always call cancel.** The runtime cannot garbage-collect a context until its cancel function is called, even if the parent is later cancelled. The idiomatic pattern is `defer cancel()` immediately after the `WithCancel` call.

```go
ctx, cancel := context.WithCancel(parent)
defer cancel() // ALWAYS defer this — even if you also call it early
```

## WithTimeout and WithDeadline — automatic cancellation

`context.WithTimeout` takes a duration and cancels automatically when that duration elapses — or when you call the returned cancel function, whichever comes first.

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

result, err := fetchFromDB(ctx)
if err != nil {
    if errors.Is(err, context.DeadlineExceeded) {
        fmt.Println("query took too long")
    }
}
```

`context.WithDeadline` is the same but takes an absolute `time.Time` instead of a duration:

```go
deadline := time.Now().Add(2 * time.Second)
ctx, cancel := context.WithDeadline(context.Background(), deadline)
defer cancel()
```

Both set `ctx.Err()` to `context.DeadlineExceeded` when time runs out.

**Checking the deadline from inside a function:**

```go
func processItem(ctx context.Context) error {
    deadline, ok := ctx.Deadline()
    if ok {
        fmt.Printf("must finish by %v\n", deadline)
    }

    select {
    case <-time.After(3 * time.Second): // simulate slow work
        return nil
    case <-ctx.Done():
        return ctx.Err() // DeadlineExceeded or Canceled
    }
}
```

**Nesting timeouts:**

```go
// Outer: entire request gets 5 seconds
reqCtx, cancelReq := context.WithTimeout(context.Background(), 5*time.Second)
defer cancelReq()

// Inner: this specific DB call gets at most 1 second
dbCtx, cancelDB := context.WithTimeout(reqCtx, 1*time.Second)
defer cancelDB()

rows, err := db.QueryContext(dbCtx, "SELECT ...")
```

If the request context (5s) expires before the DB context (1s), the DB context is also cancelled — a child can never outlive its parent.

## Responding to ctx.Done

`ctx.Done()` returns a channel that is closed when the context is cancelled. The idiomatic pattern for a long-running function is `select` with a `ctx.Done()` case:

```go
func longRunningTask(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            return ctx.Err() // propagate the reason up the call stack
        default:
            // do a unit of work
            if err := doUnitOfWork(); err != nil {
                return err
            }
        }
    }
}
```

For a function that calls a blocking operation, use a separate goroutine and select:

```go
func fetchWithContext(ctx context.Context, url string) (string, error) {
    result := make(chan string, 1)
    errCh  := make(chan error, 1)

    go func() {
        body, err := http.Get(url) // blocking call
        if err != nil {
            errCh <- err
            return
        }
        result <- body
    }()

    select {
    case body := <-result:
        return body, nil
    case err := <-errCh:
        return "", err
    case <-ctx.Done():
        return "", ctx.Err()
    }
}
```

## WithValue — request-scoped values

`context.WithValue` attaches a key-value pair to a context. Every function downstream can retrieve it without it being passed as a function argument.

```go
type contextKey string // unexported type prevents key collisions

const requestIDKey contextKey = "requestID"

func main() {
    ctx := context.WithValue(context.Background(), requestIDKey, "req-abc-123")
    handleRequest(ctx)
}

func handleRequest(ctx context.Context) {
    reqID := ctx.Value(requestIDKey).(string) // type assert
    fmt.Println("handling request:", reqID)
    callDownstream(ctx) // the same context — reqID travels with it
}

func callDownstream(ctx context.Context) {
    reqID, ok := ctx.Value(requestIDKey).(string)
    if !ok {
        fmt.Println("no request ID in context")
        return
    }
    fmt.Println("downstream sees request:", reqID)
}
```

**When to use `WithValue`:**

Use it only for request-scoped data that crosses API boundaries — things like a request ID, an authenticated user, a trace ID. Do not use it for optional function parameters or configuration.

```
✅ request IDs, auth tokens, trace spans
❌ database handles, logger instances, timeouts (pass those as arguments)
```

**Key collisions:** Always define keys as unexported types in your package, never as `string` or `int` directly:

```go
// BAD — any package can accidentally use "userID" as a key
ctx = context.WithValue(ctx, "userID", 42)

// GOOD — your unexported type is unique across packages
type ctxKey string
const userIDKey ctxKey = "userID"
ctx = context.WithValue(ctx, userIDKey, 42)
```

## Passing context through a call chain

The rule: **context is always the first parameter, named `ctx`**.

```go
func A(ctx context.Context) {
    B(ctx)                              // pass as-is if no changes needed
}

func B(ctx context.Context) {
    ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
    defer cancel()
    C(ctx)                              // child context with tighter deadline
}

func C(ctx context.Context) {
    select {
    case <-ctx.Done():
        return
    default:
        // do work
    }
}
```

Never store a context in a struct and use it later. A context is only valid for the duration of the call it was created for. Storing it means using it after its lifetime, which is a bug.

```go
// BAD
type Server struct {
    ctx context.Context // stored — will outlive the request
}

// GOOD — accept context per method call
func (s *Server) HandleRequest(ctx context.Context) {}
```

## Cancellation with a worker pool

Context integrates naturally with worker pools. Pass `ctx` into each worker; when the context is cancelled, all workers exit cleanly:

```go
func runPool(ctx context.Context, jobs <-chan int) {
    var wg sync.WaitGroup
    for i := 0; i < 3; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            for {
                select {
                case job, ok := <-jobs:
                    if !ok {
                        return // jobs channel closed normally
                    }
                    if err := processJob(ctx, job); err != nil {
                        fmt.Printf("worker %d: %v\n", id, err)
                        return
                    }
                case <-ctx.Done():
                    fmt.Printf("worker %d stopping: %v\n", id, ctx.Err())
                    return
                }
            }
        }(i)
    }
    wg.Wait()
}
```

## When to use

| Signal | Context tool |
|---|---|
| Stop a goroutine from outside | `WithCancel` — call `cancel()` |
| Enforce a time limit on an operation | `WithTimeout` |
| Enforce a wall-clock deadline | `WithDeadline` |
| Pass request metadata without changing every function signature | `WithValue` |
| Propagate cancellation through a pipeline | Pass `ctx` to each stage |
| Cancel a worker pool early (e.g., one worker errored) | `WithCancel` — call `cancel()` on first error |

## Common mistakes

| Mistake | Why it's a problem | Fix |
|---|---|---|
| Not calling `cancel()` | Context and its resources are never freed — memory leak | Always `defer cancel()` right after `WithCancel`/`WithTimeout`/`WithDeadline` |
| Storing context in a struct | Context lifetime does not match the struct's lifetime — stale cancellation state | Accept `ctx` as a function parameter per call |
| Ignoring `ctx.Done()` in a long loop | The goroutine runs past cancellation — slow to stop, wastes resources | Poll `ctx.Done()` at every loop iteration with `select` |
| Using `string` or `int` as a context key | Key collides with keys from other packages | Define an unexported custom type for every context key |
| Using `WithValue` for optional args | Makes function signatures implicit and hard to test | Only use `WithValue` for request-scoped cross-cutting concerns |
| Not checking `ctx.Err()` | Can't tell why the context was cancelled — `Canceled` vs `DeadlineExceeded` | Check `ctx.Err()` or use `errors.Is(err, context.DeadlineExceeded)` |
| Calling `cancel()` before `defer cancel()` resolves | Cancels children earlier than expected during `defer` unwinding | Understand that `defer cancel()` is harmless to call multiple times — the first call does the work |
| Passing `context.Background()` deep into a call | Breaks the tree — this call can no longer be cancelled from outside | Accept a `ctx` parameter; only use `Background()` at the top of the tree |

## Key takeaways

| Concept | What it means |
|---|---|
| `context.Background()` | Root context — never cancelled, used at program entry points |
| `WithCancel` | Returns a child context and a `cancel()` function; closing `ctx.Done()` signals cancellation |
| `WithTimeout(d)` | Cancels automatically after duration `d`; sets `ctx.Err()` to `DeadlineExceeded` |
| `WithDeadline(t)` | Same as `WithTimeout` but takes an absolute time |
| `ctx.Done()` | A channel closed when the context is cancelled — use in `select` to respond |
| `ctx.Err()` | `nil` while active; `context.Canceled` or `context.DeadlineExceeded` after |
| `ctx.Deadline()` | Returns the deadline time and whether one is set |
| `WithValue` | Attaches request-scoped data; use unexported keys to avoid collisions |
| Context is first param | Convention: `func F(ctx context.Context, ...)` — never stored in structs |
| Parent cancels children | The tree propagates cancellation downward automatically |
| `defer cancel()` always | Prevents context leak even if the function returns early |

## Exercises

**Exercise 1 — Cancellable worker:**

Build a worker that processes jobs from a channel and exits cleanly when its context is cancelled:

- Write a `worker(ctx context.Context, id int, jobs <-chan int)` function that runs a `select` loop with two cases: process a job from `jobs` (print `"worker <id>: processing job <n>"` with a 100ms sleep), or return when `ctx.Done()` fires (print `"worker <id>: context cancelled: <err>"`)
- In `main`, create a `context.WithCancel` from `context.Background()`
- Create a buffered `jobs` channel and start 2 workers with a `WaitGroup`
- Send 5 jobs, sleep 300ms, then call `cancel()` to stop the workers early — not all jobs may be processed
- Call `wg.Wait()` and observe that both workers exit cleanly after cancellation

**Exercise 2 — Timeout on a slow operation:**

Simulate a slow external call and enforce a timeout using context:

- Write a `slowFetch(ctx context.Context, url string) (string, error)` function that:
  - Spins up a goroutine that sleeps for a random 1–3 seconds then sends `"response from <url>"` on a buffered result channel
  - Uses `select` to return the result, or `ctx.Err()` if `ctx.Done()` fires first
- In `main`, call `slowFetch` three times with different URLs — use `context.WithTimeout` of 2 seconds for each call
- Print the result or the error for each call
- Because the sleep is random, some calls should succeed and some should time out — run a few times to see both
- Check the error type with `errors.Is(err, context.DeadlineExceeded)`

**Exercise 3 — Request ID through a call chain:**

Pass a request ID through three layers of function calls using `context.WithValue`:

- Define an unexported type `type ctxKey string` and a constant `const reqIDKey ctxKey = "requestID"`
- Write three functions: `handleHTTP(ctx context.Context)`, `processOrder(ctx context.Context)`, and `chargePayment(ctx context.Context)` — each should extract the request ID from the context and print `"[<layer>] handling request <id>"`
- In `main`, create a context with `context.WithValue(context.Background(), reqIDKey, "req-7a3f")` and call `handleHTTP`, which calls `processOrder`, which calls `chargePayment` — all passing the same context unchanged
- Observe: the request ID is available at every layer without being passed as a function argument

**Exercise 4 — Cancellable pipeline:**

Build a two-stage pipeline where cancelling the context stops both stages:

- Write `generate(ctx context.Context, nums []int) <-chan int` — a source stage that sends each number into the channel but exits early if `ctx.Done()` fires (use `select` on each send); close the output channel on return
- Write `square(ctx context.Context, in <-chan int) <-chan int` — a transform stage that squares each value; also exits if `ctx.Done()` fires; close the output channel on return
- In `main`, create a context with `WithCancel`, pass 10 numbers through the pipeline, and cancel the context after 3 results have been printed
- Observe: the pipeline drains partially and both goroutines exit cleanly — no goroutine leak
- Print `"pipeline cancelled: <err>"` after the `for range` loop on the final channel exits
