# Topic 03: Channels

## What it is

A **channel** is a typed conduit through which goroutines send and receive values. It is Go's primary mechanism for communication between goroutines — as opposed to sharing memory, goroutines share memory by communicating through channels.

```go
ch := make(chan int)   // unbuffered channel of int
ch <- 42              // send 42 into the channel
val := <-ch           // receive a value from the channel
```

Channels solve a different problem than Mutex and WaitGroup. Mutex protects shared state. WaitGroup signals completion. A channel **transfers data and synchronizes timing** between goroutines simultaneously — the sender and receiver agree on when data is ready.

## The problem they solve

Consider a producer that generates results and a consumer that processes them:

```go
func main() {
    results := make([]int, 0)

    // producer runs in a goroutine
    go func() {
        for i := 0; i < 5; i++ {
            results = append(results, compute(i)) // writes to shared slice
        }
    }()

    // consumer reads results
    for _, r := range results { // data race: goroutine might still be writing
        fmt.Println(r)
    }
}
```

You could protect `results` with a Mutex and use a WaitGroup to wait for the producer. But the consumer still can't process values as they arrive — it has to wait for all of them. And the shared slice still needs coordination to know when it's safe to read.

Channels solve this cleanly:

```go
func main() {
    ch := make(chan int)

    go func() {
        for i := 0; i < 5; i++ {
            ch <- compute(i) // send each result as it's ready
        }
        close(ch) // signal: no more values coming
    }()

    for val := range ch { // receive each value as it arrives
        fmt.Println(val)
    }
}
```

No shared state. No mutex. No WaitGroup. The channel itself coordinates both the data transfer and the timing.

## Unbuffered channels

An **unbuffered channel** has no internal queue. A send blocks until a receiver is ready, and a receive blocks until a sender is ready. The two goroutines must meet at the same moment — like a direct handoff.

```go
ch := make(chan int)   // no buffer
done := make(chan struct{})

go func() {
    fmt.Println("Sending...")
    ch <- 42           // BLOCKS here — waits for main to receive
    fmt.Println("Sent!")
    done <- struct{}{}
}()

time.Sleep(2 * time.Second) // main is busy doing something else
val := <-ch                 // only now does the goroutine unblock
fmt.Println(val)
<-done
```

```
output:
Sending...
(2 second pause — goroutine is stuck waiting)
42
Sent!     ← only printed after main received
```

The goroutine is frozen on `ch <- 42` until main is ready to receive. This is the rendezvous — sender and receiver meet at the same moment. When the send completes, you know for certain the receiver has the value.

**Timeline:**

```
goroutine              main
──────────────────────────────────────────
prints "Sending..."
ch <- 42  → BLOCKS ⏳   sleeping 2 seconds...
                        wakes up → <-ch receives 42
unblocks → "Sent!" ✅   prints 42
```

**Unbuffered channels as synchronization:**

```go
done := make(chan struct{}) // struct{} costs zero bytes

go func() {
    doWork()
    done <- struct{}{} // signal: work is done
}()

<-done // block until goroutine signals completion
```

This replaces a WaitGroup for a single goroutine and makes the intent explicit — this channel is for signalling, not data.

## Buffered channels

A **buffered channel** has a fixed-size internal queue. Sends are non-blocking as long as the buffer has space — the sender drops the value and moves on without waiting for a receiver. A send blocks only when the buffer is full.

```go
ch := make(chan int, 1) // buffer of 1
done := make(chan struct{})

go func() {
    fmt.Println("Sending...")
    ch <- 42           // drops into buffer, does NOT wait for main
    fmt.Println("Sent!")
    done <- struct{}{}
}()

<-done             // wait for goroutine to finish
val := <-ch        // main reads from buffer whenever it wants
fmt.Println(val)
```

```
output:
Sending...
Sent!     ← printed immediately, before main even reads
42
```

The goroutine sends into the buffer and keeps going. Main reads later at its own pace.

**Timeline:**

```
goroutine              main
──────────────────────────────────────────
prints "Sending..."
ch <- 42  → buffer ✅  (no waiting)
prints "Sent!"
done <- struct{}{}
                        <-done unblocks
                        <-ch reads 42
                        prints 42
```

**Sending and receiving one by one with multiple values:**

```go
ch := make(chan int) // unbuffered

go func() {
    for i := 1; i <= 2; i++ {
        fmt.Println("Sending...")
        ch <- i
        fmt.Println("Sent!")
    }
    done <- struct{}{}
}()

for i := 0; i < 2; i++ {
    time.Sleep(2 * time.Second)
    fmt.Println(<-ch)
}
<-done
```

```
output:
Sending...
(2 sec pause)
1
Sent!
Sending...
(2 sec pause)
2
Sent!
```

The goroutine cannot move to `i=2` until main receives `i=1`. Each exchange is a rendezvous. Switch to `make(chan int, 2)` and the goroutine sends both instantly, printing `Sent!` twice before main reads anything.

**When to use buffered channels:**

- The producer is bursty and you want to absorb spikes without blocking
- You know in advance how many values will be sent
- You are implementing a semaphore (covered in the exercises)

**Side by side:**

```
Unbuffered  make(chan int)
────────────────────────────────────────────
sender:  ch <- 42  → WAITS for receiver
         "Sent!" prints only after receiver reads

Buffered    make(chan int, 1)
────────────────────────────────────────────
sender:  ch <- 42  → drops in buffer, moves on instantly
         "Sent!" prints immediately, receiver reads later
```

> Use **unbuffered** when sender should wait for receiver — tight coordination.
> Use **buffered** when sender should fire and forget — loose coordination.

## Closing channels

Closing a channel signals that no more values will be sent. Receivers drain any remaining buffered values, then get the zero value for the channel type immediately and indefinitely.

```go
ch := make(chan int, 3)
ch <- 1
ch <- 2
ch <- 3
close(ch)

val, ok := <-ch // val=1, ok=true
val, ok = <-ch  // val=2, ok=true
val, ok = <-ch  // val=3, ok=true
val, ok = <-ch  // val=0, ok=false — channel is closed and drained
```

The two-value receive (`val, ok := <-ch`) lets you distinguish between receiving a real zero value and receiving from a closed channel. The `ok` flag is `false` only when the channel is closed and empty.

**Three rules for closing channels:**

1. **Only the sender should close a channel** — closing from the receiver side is a logic error
2. **Never close a channel twice** — it panics
3. **Sending to a closed channel panics** — close only after all sends are done

## Range over channels

`for range` on a channel receives values until the channel is closed, then exits the loop automatically.

```go
ch := make(chan int)

go func() {
    for i := 0; i < 5; i++ {
        ch <- i * i
    }
    close(ch) // range loop exits when this is called
}()

for val := range ch { // receives 0, 1, 4, 9, 16 then exits
    fmt.Println(val)
}
```

This is the idiomatic way to consume a stream of values from a channel. The `close` in the sender is what terminates the loop — if you forget it, `range` blocks forever.

## Directional channels

Channels can be restricted to send-only or receive-only. This is used in function signatures to enforce the intended direction and catch mistakes at compile time.

```go
func producer(ch chan<- int) { // send-only: can only send to ch
    for i := 0; i < 5; i++ {
        ch <- i
    }
    close(ch)
}

func consumer(ch <-chan int) { // receive-only: can only receive from ch
    for val := range ch {
        fmt.Println(val)
    }
}

func main() {
    ch := make(chan int)       // bidirectional at the call site
    go producer(ch)            // passed as chan<- int
    consumer(ch)               // passed as <-chan int
}
```

Directional channels act like documentation that is enforced by the compiler. If `producer` tries to receive from `ch`, it fails to compile. If `consumer` tries to send, same result.

## The select statement

`select` lets a goroutine wait on multiple channel operations simultaneously. It proceeds with whichever case is ready first. If multiple are ready, one is chosen at random.

```go
select {
case msg := <-ch1:
    fmt.Println("from ch1:", msg)
case msg := <-ch2:
    fmt.Println("from ch2:", msg)
case ch3 <- "hello":
    fmt.Println("sent to ch3")
}
```

**Default case** makes `select` non-blocking — if no channel is ready, the default runs immediately:

```go
select {
case val := <-ch:
    fmt.Println("received:", val)
default:
    fmt.Println("no value ready, moving on")
}
```

**Timeout with** `select` **and** `time.After`**:**

```go
select {
case result := <-ch:
    fmt.Println("got result:", result)
case <-time.After(2 * time.Second):
    fmt.Println("timed out")
}
```

`time.After` returns a channel that receives one value after the specified duration. Combined with `select`, this is the idiomatic way to add a timeout to any channel operation.

**Done channel pattern** — stopping a goroutine from outside:

```go
func worker(jobs <-chan int, done <-chan struct{}) {
    for {
        select {
        case job := <-jobs:
            fmt.Println("processing job", job)
        case <-done:
            fmt.Println("worker stopping")
            return
        }
    }
}

func main() {
    jobs := make(chan int, 10)
    done := make(chan struct{})

    go worker(jobs, done)

    jobs <- 1
    jobs <- 2
    close(done) // signal the worker to stop
    time.Sleep(10 * time.Millisecond)
}
```

Closing `done` unblocks the `<-done` case in every goroutine listening on it simultaneously — this is the broadcast property of a closed channel.

## Pipeline pattern

Channels enable **pipelines**: a chain of stages where each stage receives values from the previous, transforms them, and sends to the next. Each stage is a goroutine.

```go
// Stage 1: generate numbers
func generate(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        for _, n := range nums {
            out <- n
        }
        close(out)
    }()
    return out
}

// Stage 2: square each number
func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            out <- n * n
        }
        close(out)
    }()
    return out
}

func main() {
    nums := generate(2, 3, 4, 5)   // source stage
    squares := square(nums)         // transform stage

    for val := range squares {      // sink stage
        fmt.Println(val)            // 4, 9, 16, 25
    }
}
```

Each stage function:

- Takes a receive-only channel as input (or none for the source)
- Returns a receive-only channel as output
- Spins up its own goroutine and closes its output when done

This composes cleanly — the output of one stage feeds the input of the next without any shared state.

## Channels vs Mutex

Channels and mutexes are complementary. The choice depends on what you're coordinating:

| Use channels when | Use a mutex when |
|---|---|
| Passing ownership of data between goroutines | Multiple goroutines share and update the same state |
| Signalling events (done, cancel, error) | Protecting a struct's fields from concurrent access |
| Building pipelines and data flow | Simple counters or caches |
| Distributing work to multiple workers | The critical section is small and performance matters |

The Go team's guideline: **use channels to orchestrate, use mutexes to protect**.

## When to use

| Signal | Example |
|---|---|
| Passing results from a goroutine to main | A goroutine computes a value and sends it back |
| Streaming a sequence of values | A file reader sends lines one at a time |
| Coordinating a pipeline | Each processing stage is a goroutine |
| Signalling completion or cancellation | Done channel, timeout pattern |
| Limiting concurrency | Buffered channel as a semaphore |

**Do not use channels** to protect shared state that multiple goroutines both read and write — a mutex is simpler and more efficient for that purpose.

## Common mistakes

| Mistake | Why it's a problem | Fix |
|---|---|---|
| Sending to a closed channel | Panics at runtime | Only close from the sender, and only once |
| Closing a channel twice | Panics at runtime | Use `sync.Once` if multiple goroutines might close, or ensure a single owner |
| Forgetting to close a channel | `for range` and any receiver waiting on the channel block forever — goroutine leak | Always close the channel when the sender is done |
| Reading from a nil channel | Blocks forever | Ensure the channel is initialized with `make` before use |
| Sending to a nil channel | Blocks forever | Same as above |
| Receiving without checking `ok` | A receive from a closed channel returns the zero value — may look like a valid result | Use `val, ok := <-ch` when distinguishing close from a real zero value matters |
| Unbuffered channel send with no receiver | Goroutine blocks indefinitely — goroutine leak | Ensure a goroutine is receiving before the sender runs, or use a buffered channel |
| Deadlock — all goroutines asleep | A goroutine is blocked on a channel operation and nobody will ever unblock it | Always ensure sends and receives have a matching partner |

## Key takeaways

| Concept | What it means |
|---|---|
| `make(chan T)` | Unbuffered channel — send and receive rendezvous |
| `make(chan T, n)` | Buffered channel — sends are non-blocking until capacity `n` is full |
| `close(ch)` | Signals no more values; receivers get zero value with `ok=false` |
| `for val := range ch` | Drain until closed — idiomatic channel consumer |
| `val, ok := <-ch` | `ok` is `false` only when closed and empty |
| `chan<- T` / `<-chan T` | Directional channels — compiler-enforced intent |
| `select` | Wait on multiple channel operations; proceeds on the first ready |
| `time.After` | Returns a channel — combine with `select` for timeouts |
| Closing `done` | Broadcasts a signal to all goroutines listening on it |
| Channels orchestrate; mutexes protect | Channels for data flow and signalling; mutexes for shared state |

## Exercises

**Exercise 1 — Three-stage pipeline with a filter:**

Build a three-stage pipeline using channels:

- Write a `generate(n int) <-chan int` function that sends integers `1` through `n` from a goroutine, closes when done, and returns the channel
- Write a `filterEven(in <-chan int) <-chan int` function that reads from the input channel and only forwards even numbers — odd numbers are dropped
- Write a `double(in <-chan int) <-chan int` function that reads from the input channel, doubles each value, and forwards it
- In `main`, call `generate(10)`, pipe the result through `filterEven`, then through `double`, then `for range` the final channel and print each value
- Expected output: `4 8 12 16 20` (2→4, 4→8, 6→12, 8→16, 10→20)

**Exercise 2 — Timeout with select:**

Simulate a slow operation and use `select` to time it out:

- Write a `fetchData(ch chan<- string)` function that sleeps for a random duration between 0 and 3 seconds, then sends the string `"data ready"` to the channel
- In `main`, create an unbuffered channel and launch `fetchData` as a goroutine
- Use `select` with two cases: one to receive from the channel, and one for `time.After(2 * time.Second)`
- Print `"received: data ready"` or `"request timed out"` depending on which case fires
- Run several times to see both outcomes

**Exercise 3 — Buffered channel as semaphore:**

Use a buffered channel to limit how many goroutines run concurrently:

- Create a buffered channel `sem := make(chan struct{}, 3)` to allow at most 3 goroutines at a time
- Launch 10 goroutines, each representing a job
- Each goroutine should: acquire the semaphore by sending to `sem`, simulate work with `time.Sleep(100 * time.Millisecond)`, print `"job <id> done"`, then release the semaphore by receiving from `sem`
- Use a `WaitGroup` to wait for all 10 jobs to complete
- Observe: jobs complete in batches of ~3, not all at once

**Exercise 4 — Done channel pattern:**

Build a worker that can be stopped externally using a done channel:

- Write a `worker(id int, jobs <-chan int, done <-chan struct{})` function that runs in an infinite loop using `select` with two cases: process a job from `jobs` by printing `"worker <id>: processing job <n>"`, or exit when `done` is closed by printing `"worker <id>: stopping"` and returning
- In `main`, create a buffered `jobs` channel (size 5) and an unbuffered `done` channel
- Send jobs `1` through `3` into `jobs`
- Launch 2 workers as goroutines using a `WaitGroup`
- Sleep for `50 * time.Millisecond` to let workers process the jobs, then `close(done)` to stop both workers
- Notice: closing `done` once stops all workers simultaneously — that is the broadcast property of a closed channel
