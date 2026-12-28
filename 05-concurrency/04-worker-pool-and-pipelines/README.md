# Topic 04: Worker Pool & Pipelines

## What it is

A **worker pool** is a fixed set of goroutines that pull work from a shared jobs channel. Instead of launching one goroutine per task (which can exhaust memory, file descriptors, or rate limits), you launch exactly N workers and let them compete for work.

A **pipeline** is a chain of stages where each stage reads from an input channel, transforms the data, and writes to an output channel. Each stage is one or more goroutines.

Together, these patterns form the backbone of real-world concurrent processing: pipelines define the shape of the work, and worker pools control how much of it runs at once.

## The problem they solve

Imagine processing 10,000 image uploads — resize, compress, save each one:

```go
for _, img := range images {
    go func(img Image) {
        process(img) // resize + compress + save
    }(img)
}
```

This launches 10,000 goroutines simultaneously. Each goroutine opens file handles, allocates buffers, hits the database. The machine runs out of resources long before the work finishes.

The fix is not fewer goroutines — it's bounded goroutines. Launch exactly as many workers as you can sustain (say, 10), and have them drain a job channel:

```go
jobs := make(chan Image, len(images))
for _, img := range images {
    jobs <- img // queue all work upfront
}
close(jobs)

for w := 0; w < 10; w++ {
    go func() {
        for img := range jobs { // each worker pulls from the shared queue
            process(img)
        }
    }()
}
```

Ten goroutines. Ten thousand jobs. As each worker finishes one job, it immediately picks up the next — no manual scheduling required.

## Worker Pool

The canonical worker pool has four parts:

1. A **jobs channel** carrying the input work
2. A **results channel** carrying the output
3. **N worker goroutines** reading from jobs and writing to results
4. A **WaitGroup** (or close of results) to signal when all workers are done

```go
func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
    defer wg.Done()
    for job := range jobs {       // blocks until a job arrives; exits when jobs is closed
        result := job * job       // do the actual work
        results <- result
    }
}

func main() {
    const numWorkers = 3
    const numJobs = 9

    jobs    := make(chan int, numJobs)
    results := make(chan int, numJobs)

    var wg sync.WaitGroup
    for w := 1; w <= numWorkers; w++ {
        wg.Add(1)
        go worker(w, jobs, results, &wg)
    }

    // Send all jobs, then close so workers exit their range loop
    for j := 1; j <= numJobs; j++ {
        jobs <- j
    }
    close(jobs)

    // Close results once all workers finish so the collector can exit
    go func() {
        wg.Wait()
        close(results)
    }()

    for r := range results {
        fmt.Println(r)
    }
}
```

**What happens step by step:**

```
jobs channel:  [1][2][3][4][5][6][7][8][9]
                │  │  │
              W1  W2  W3   ← 3 workers race to pick up jobs

worker 1 picks job 1 → computes → sends 1 to results
worker 2 picks job 2 → computes → sends 4 to results
worker 3 picks job 3 → computes → sends 9 to results
worker 1 (done with job 1) picks job 4 → ...
...
jobs closed → workers exit range → wg.Done called 3 times
wg.Wait() returns → results closed → for range results exits
```

The buffer size of `results` matters. If `results` is unbuffered and no one is reading yet, workers block when they try to send — potential deadlock. Buffering `results` large enough to hold all outputs (or reading concurrently) avoids this.

## Pipeline Stages

A pipeline stage is a function that takes a receive-only channel, processes each value, and returns a new receive-only channel. The stage goroutine owns that output channel and closes it when done.

```go
// Stage 1: generate a sequence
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

// Stage 2: square each value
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

// Stage 3: filter — only pass values above a threshold
func filterAbove(in <-chan int, threshold int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            if n > threshold {
                out <- n
            }
        }
        close(out)
    }()
    return out
}

func main() {
    nums    := generate(1, 2, 3, 4, 5)
    squares := square(nums)
    large   := filterAbove(squares, 10)

    for val := range large {
        fmt.Println(val) // 16, 25
    }
}
```

Each stage is independent. Composing them is just chaining function calls. Adding or removing a stage does not change the others.

## Fan-Out

**Fan-out** means one input channel feeds multiple workers in parallel — the same channel, multiple readers. This is how a pipeline stage gets parallelized.

```go
// Start 3 workers all reading from the same input channel
func fanOut(in <-chan int, numWorkers int) []<-chan int {
    channels := make([]<-chan int, numWorkers)
    for i := 0; i < numWorkers; i++ {
        channels[i] = square(in) // each worker reads from the same 'in'
    }
    return channels
}
```

Workers compete for values on `in`. The Go scheduler distributes messages naturally — no manual load balancing. If one worker is slower, the others simply take more from the channel.

```
in channel: [1][2][3][4][5][6]
              │  │  │
           W1  W2  W3   ← all three receive from the same channel
```

## Fan-In

**Fan-in** (also called merging or multiplexing) is the reverse — multiple goroutines each writing to their own channel, all merged into a single output channel for the downstream consumer.

```go
func fanIn(channels ...<-chan int) <-chan int {
    var wg sync.WaitGroup
    merged := make(chan int)

    // forward all values from one channel into merged
    forward := func(ch <-chan int) {
        defer wg.Done()
        for val := range ch {
            merged <- val
        }
    }

    wg.Add(len(channels))
    for _, ch := range channels {
        go forward(ch) // one goroutine per input channel
    }

    // close merged once all forwarders are done
    go func() {
        wg.Wait()
        close(merged)
    }()

    return merged
}
```

```
W1 output: ──────────┐
W2 output: ──────────┤──→  merged channel ──→ consumer
W3 output: ──────────┘
```

The consumer sees one stream. It does not need to know how many workers produced it.

## Fan-Out + Fan-In Together

The complete pattern: take one input stream, fan it out to N workers for parallel processing, then fan the N result streams back into one:

```go
func main() {
    // Source stage
    in := generate(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)

    // Fan-out: 3 workers each processing independently
    w1 := square(in)
    w2 := square(in)
    w3 := square(in)

    // Fan-in: merge results back into one stream
    out := fanIn(w1, w2, w3)

    for val := range out {
        fmt.Println(val) // order is non-deterministic — workers race
    }
}
```

**Important:** results arrive out of order. If ordering matters, include a sequence number in your job struct and sort after collection.

## Worker Pool vs Fan-Out

These patterns look similar but solve different problems:

| | Worker Pool | Fan-Out |
|---|---|---|
| Number of workers | Fixed (you choose N) | Fixed (you choose N) |
| Input | Shared jobs channel — workers compete | Shared input channel — workers compete |
| Output | Shared results channel | Separate channel per worker, then fan-in |
| Use when | Jobs are independent, order doesn't matter | Stages in a pipeline that need parallelism |
| Control over work distribution | Implicit — fastest worker takes next job | Same — Go scheduler handles it |

In practice, a worker pool is fan-out + fan-in with a results channel instead of separate per-worker output channels.

## When to use

| Signal | Pattern |
|---|---|
| Processing a large batch of independent tasks | Worker pool |
| External resource limits (DB connections, API rate limits) | Worker pool with fixed N |
| Multi-step transformation where each step is independent | Pipeline |
| One slow stage that is the bottleneck | Fan-out that stage specifically |
| Multiple producers, one consumer | Fan-in |
| CPU-bound parallel computation | Fan-out across `runtime.NumCPU()` workers |

## Common mistakes

| Mistake | Why it's a problem | Fix |
|---|---|---|
| Not closing the jobs channel | Workers block on `range jobs` forever — goroutine leak | Always `close(jobs)` after all sends |
| Closing jobs before all sends are done | Sending to a closed channel panics | Finish all sends, then `close` |
| Unbuffered results with no concurrent reader | Workers block trying to send results while main is still sending jobs — deadlock | Buffer results, or start a results reader goroutine before sending jobs |
| Calling `wg.Wait()` without closing results | The `for range results` loop blocks forever after workers finish | Close results in a goroutine after `wg.Wait()` |
| Fan-in without WaitGroup | `merged` channel is closed before all forwarders finish | Use a WaitGroup inside fan-in to close only after all input channels are drained |
| Assuming ordered output from a worker pool | Workers finish in non-deterministic order | Include a sequence ID in the job/result if ordering matters; sort at the end |
| Setting numWorkers too high | Defeats the purpose — resource exhaustion returns | Profile your bottleneck (CPU cores, DB connections, file handles) and set N accordingly |
| Goroutine leak from blocked worker | A worker waiting on results send while nothing reads from results | Buffer results generously or consume results concurrently |

## Key takeaways

| Concept | What it means |
|---|---|
| Worker pool | Fixed N goroutines draining a shared jobs channel |
| Bounded concurrency | N workers process unlimited jobs without spawning unlimited goroutines |
| Pipeline stage | Function: `<-chan T → <-chan U`, owns its output channel, closes it when done |
| Fan-out | Multiple workers reading from the same input channel — parallel processing |
| Fan-in | Multiple output channels merged into one — single downstream consumer |
| `close(jobs)` exits workers | Workers using `for range` exit automatically when the channel closes |
| Results need a reader | A results channel with no reader causes workers to block — always consume |
| Non-deterministic output order | Parallel workers finish in unpredictable order — sort if order matters |

## Exercises

**Exercise 1 — Basic worker pool:**

Build a worker pool that processes a batch of jobs and collects results:

- Define a `Job` struct with `ID int` and `Value int`
- Define a `Result` struct with `JobID int` and `Output int` (output = `Value * Value`)
- Write a `worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup)` function that processes each job and simulates work with `time.Sleep(10 * time.Millisecond)`
- In `main`, create 20 jobs and a pool of 4 workers
- Collect all results from the results channel and print them after all workers finish
- Verify: total wall time should be ~50ms (20 jobs / 4 workers × 10ms), not ~200ms

**Exercise 2 — Struct pipeline (log processor):**

Build a three-stage pipeline that processes log entries as structs, not plain ints:

- Define a `LogEntry` struct with `ID int`, `Level string` (`"INFO"`, `"WARN"`, `"ERROR"`), and `Message string`
- Write `generate(entries []LogEntry) <-chan LogEntry` — sends all entries into a channel, closes when done
- Write `filterErrors(in <-chan LogEntry) <-chan LogEntry` — only forwards entries where `Level == "ERROR"`
- Write `format(in <-chan LogEntry) <-chan string` — transforms each `LogEntry` into a formatted string: `"[ERROR] #<ID>: <Message>"`
- Chain them in `main`: `generate → filterErrors → format`
- In `main`, create a slice of 6 log entries mixing INFO, WARN, and ERROR levels, run the pipeline, and print each formatted string
- Notice: the output type changes across stages (`LogEntry → LogEntry → string`) — pipelines don't have to stay the same type

**Exercise 3 — Fan-out and fan-in (order discount processor):**

You have a stream of orders coming in. Applying a discount to each order is slow (network call to a pricing service). Use fan-out to process orders in parallel across 3 workers, then fan-in their results back into one stream for the consumer:

- Define an `Order` struct with `ID int` and `Price float64`
- Define a `DiscountedOrder` struct with `ID int`, `Original float64`, and `Discounted float64` (discounted = `Price * 0.9`)
- Write `orderSource(orders []Order) <-chan Order` — sends all orders into a channel, closes when done
- Write `applyDiscount(id int, in <-chan Order) <-chan DiscountedOrder` — reads from the shared input channel, simulates slow work with `time.Sleep(50 * time.Millisecond)`, computes the discounted price, and sends to its own output channel — close it when `in` is exhausted
- Write `fanIn(channels ...<-chan DiscountedOrder) <-chan DiscountedOrder` — fans in all worker output channels into one using a WaitGroup and one forwarding goroutine per input channel
- In `main`, create 9 orders, fan out to 3 `applyDiscount` workers all reading from the same `orderSource` channel, merge their outputs, and print each result
- Verify: total time should be ~150ms (9 orders / 3 workers × 50ms), not ~450ms
- Notice: results arrive out of order — workers race to finish, fastest one sends first

**Exercise 4 — Pipeline with a worker pool stage:**

Combine a pipeline with a bounded worker pool for one of its stages:

- Define a `Task` struct with `ID int` and `URL string` (use fake URLs like `"url-1"`, `"url-2"`)
- Define a `FetchResult` struct with `TaskID int` and `Body string` (body = `"response from <URL>"`)
- Write a `taskSource(tasks []Task) <-chan Task` pipeline stage that sends all tasks into a channel and closes it
- Write a `fetchWorker(id int, tasks <-chan Task, results chan<- FetchResult, wg *sync.WaitGroup)` function that simulates a network call with `time.Sleep(20 * time.Millisecond)`
- In `main`, create 12 tasks and start a pool of 3 fetch workers
- Use a goroutine to close results after `wg.Wait()`, then collect and print all results
- Verify: total time should be ~80ms (12 tasks / 3 workers × 20ms), not ~240ms
