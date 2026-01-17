# Go Performance: DOs and DON'Ts

A quick reference guide for writing high-performance Go applications. Each section includes practical examples and links to detailed chapters in the [Go Performance Guide](goperf/index.md).

## Memory Management

### ✅ DO: Use `sync.Pool` for Short-Lived, Frequently Allocated Objects

**Example:**
```go
var bufPool = sync.Pool{
    New: func() interface{} {
        return &bytes.Buffer{}
    },
}

func process(data []byte) {
    buf := bufPool.Get().(*bytes.Buffer)
    defer bufPool.Put(buf)
    buf.Reset() // Important: reset before reuse
    buf.Write(data)
    // ... use buf
}
```

**When to use:** Objects that are expensive to allocate, frequently created/destroyed, and have a clear lifecycle. See [Object Pooling](goperf/object-pooling.md).

### ❌ DON'T: Use `sync.Pool` for Long-Lived Objects or Objects with Varying Sizes

**Why:** Pooling long-lived objects defeats the purpose. Objects with varying sizes can waste memory. See [Object Pooling](goperf/object-pooling.md).

### ✅ DO: Preallocate Slices and Maps When Size is Known

**Example:**
```go
// Good: preallocate with known capacity
items := make([]Item, 0, expectedSize)
for i := 0; i < expectedSize; i++ {
    items = append(items, processItem(i))
}

// Good: preallocate map
m := make(map[string]int, expectedSize)
```

**Why:** Reduces allocations and GC pressure. See [Memory Preallocation](goperf/memory-preallocation.md).

### ❌ DON'T: Over-Preallocate Without Reason

**Example:**
```go
// Bad: preallocating full capacity when only 25% is used
stack := make([]int, 0, len(temperatures)) // Wasteful
```

**Why:** In Go, over-allocation can backfire due to GC sensitivity. Trust `append()` for growth. See [When C++ Optimization Slows Down Your Go Code](goperf/cpp-optimization.md).

### ✅ DO: Align Struct Fields from Largest to Smallest

**Example:**
```go
// Good: 16 bytes
type WellAligned struct {
    A int64  // 8 bytes
    B int32  // 4 bytes
    C int16  // 2 bytes
    D int8   // 1 byte
    // 1 byte padding
}

// Bad: 24 bytes (8 bytes wasted)
type PoorlyAligned struct {
    A int8   // 1 byte + 7 padding
    B int64  // 8 bytes
    C int16  // 2 bytes + 6 padding
    D int32  // 4 bytes
}
```

**Why:** Reduces memory footprint and improves cache efficiency. See [Struct Field Alignment](goperf/struct-alignment.md).

### ❌ DON'T: Ignore False Sharing in Concurrent Code

**Example:**
```go
// Bad: fields on same cache line (64 bytes)
type Counter struct {
    A int64  // Goroutine 1 writes here
    B int64  // Goroutine 2 writes here
}

// Good: separate with padding
type Counter struct {
    A int64
    _ [56]byte // padding to separate cache lines
    B int64
}
```

**Why:** False sharing causes cache line invalidation and degrades performance. See [Struct Field Alignment](goperf/struct-alignment.md).

### ✅ DO: Prefer Stack Allocation When Possible

**Example:**
```go
// Good: returns value, stays on stack
func process() int {
    x := 42
    return x
}

// Bad: returns pointer, escapes to heap
func process() *int {
    x := 42
    return &x // escapes!
}
```

**Why:** Stack allocations are free and don't contribute to GC pressure. See [Stack Allocations and Escape Analysis](goperf/stack-allocations.md).

### ❌ DON'T: Return Pointers to Local Variables

**Why:** Forces heap allocation. Return values instead when possible. See [Stack Allocations and Escape Analysis](goperf/stack-allocations.md).

## Concurrency & Synchronization

### ✅ DO: Use Atomic Operations for Simple Counters and Flags

**Example:**
```go
var requestCount atomic.Int64

func handleRequest() {
    requestCount.Add(1)
}

var shutdown atomic.Int32

func mainLoop() {
    for {
        if shutdown.Load() == 1 {
            break
        }
        // do work
    }
}
```

**When to use:** High-frequency counters, flags, and simple state machines. See [Atomic Operations and Synchronization Primitives](goperf/atomic-operations.md).

### ❌ DON'T: Use Atomics for Complex Multi-Step Operations

**Why:** Atomics can't group operations or provide rollback. Use mutexes for complex critical sections. See [Atomic Operations and Synchronization Primitives](goperf/atomic-operations.md).

### ✅ DO: Use Worker Pools for CPU-Bound Work

**Example:**
```go
func processJobs(jobs <-chan Job, results chan<- Result) {
    numWorkers := runtime.NumCPU()
    var wg sync.WaitGroup
    
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobs {
                results <- process(job)
            }
        }()
    }
    wg.Wait()
    close(results)
}
```

**Why:** Prevents goroutine explosion and improves CPU utilization. See [Goroutine Worker Pools in Go](goperf/worker-pools.md).

### ❌ DON'T: Create Unlimited Goroutines

**Why:** Each goroutine consumes memory (2KB stack minimum). Too many goroutines cause scheduler overhead and memory pressure. See [Goroutine Worker Pools in Go](goperf/worker-pools.md).

## Interfaces & Boxing

### ✅ DO: Use Pointers When Assigning Large Structs to Interfaces

**Example:**
```go
// Good: pointer avoids copying
type Shape interface {
    Area() float64
}

var shapes []Shape
for i := 0; i < 1000; i++ {
    s := Square{Size: float64(i)}
    shapes = append(shapes, &s) // pointer, not value
}

// Bad: copies large struct
shapes = append(shapes, s) // boxing + copy
```

**Why:** Avoids heap allocation and copying overhead. See [Avoiding Interface Boxing](goperf/interface-boxing.md).

### ❌ DON'T: Box Large Values in Hot Paths

**Why:** Interface boxing triggers heap allocations and increases GC pressure. See [Avoiding Interface Boxing](goperf/interface-boxing.md).

## Networking

### ✅ DO: Always Drain HTTP Response Bodies

**Example:**
```go
resp, err := client.Get(url)
if err != nil {
    return err
}
defer resp.Body.Close()

// Always drain the body for connection reuse
io.Copy(io.Discard, resp.Body)
```

**Why:** Go's HTTP client won't reuse connections unless the body is drained. See [Efficient Use of net/http](goperf/networking-optimization.md).

### ❌ DON'T: Forget to Close or Drain Response Bodies

**Why:** Leaks connections and exhausts file descriptors. See [Efficient Use of net/http](goperf/networking-optimization.md).

### ✅ DO: Configure HTTP Transport for Your Workload

**Example:**
```go
transport := &http.Transport{
    MaxIdleConns:          1000,
    MaxConnsPerHost:       100,  // Prevent connection stampedes
    IdleConnTimeout:       90 * time.Second,
    ExpectContinueTimeout: 0,    // Disable if not needed
    DialContext: (&net.Dialer{
        Timeout:   5 * time.Second,
        KeepAlive: 30 * time.Second,
    }).DialContext,
}

client := &http.Client{
    Transport: transport,
    Timeout:   2 * time.Second, // Tight timeout
}
```

**Why:** Defaults are tuned for convenience, not performance. See [Efficient Use of net/http](goperf/networking-optimization.md).

### ❌ DON'T: Use Very Long HTTP Client Timeouts

**Example:**
```go
// Bad: holds resources too long
client := &http.Client{
    Timeout: 30 * time.Second, // Too long!
}

// Good: tight timeout
client := &http.Client{
    Timeout: 2 * time.Second,
}
```

**Why:** Long timeouts hold goroutines, buffers, and sockets under pressure. See [Efficient Use of net/http](goperf/networking-optimization.md).

### ✅ DO: Use Context for Request Cancellation and Timeouts

**Example:**
```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
resp, err := client.Do(req)
```

**Why:** Enables proper cancellation and resource cleanup. See [Efficient Context Management](goperf/context-management.md).

### ❌ DON'T: Use Cancelled Contexts for Final Flush Operations

**Example:**
```go
// Bad: flush uses cancelled context
case <-ctx.Done():
    flushBatch() // bus.Publish(ctx, ...) returns early!

// Good: use background context for final flush
case <-ctx.Done():
    flushBatch(context.Background())
```

**Why:** Cancelled contexts cause async operations to return early. See concurrency pitfalls in [CLAUDE.md](../CLAUDE.md).

## I/O & Batching

### ✅ DO: Batch Operations When Possible

**Example:**
```go
type Batcher[T any] struct {
    mu     sync.Mutex
    buffer []T
    size   int
    flush  func([]T)
}

func (b *Batcher[T]) Add(item T) {
    b.mu.Lock()
    defer b.mu.Unlock()
    b.buffer = append(b.buffer, item)
    if len(b.buffer) >= b.size {
        b.flush(b.buffer)
        b.buffer = b.buffer[:0]
    }
}
```

**When to use:** Database writes, logging, metrics, API calls. See [Batching Operations in Go](goperf/batching-operations.md).

### ❌ DON'T: Batch When Immediate Action is Required

**Why:** Batching adds latency. Don't batch time-sensitive or safety-critical operations. See [Batching Operations in Go](goperf/batching-operations.md).

### ✅ DO: Use Buffered I/O for Repeated Small Writes

**Example:**
```go
// Good: buffered writer
writer := bufio.NewWriter(f)
defer writer.Flush()
for i := 0; i < 10000; i++ {
    writer.WriteString("line\n")
}

// Bad: unbuffered
for i := 0; i < 10000; i++ {
    f.WriteString("line\n") // 10,000 syscalls!
}
```

**Why:** Reduces system call overhead. See [Efficient Buffering in Go](goperf/buffering.md).

### ❌ DON'T: Forget to Flush Buffered Writers

**Why:** Data remains in buffer and may be lost on crash. See [Efficient Buffering in Go](goperf/buffering.md).

## Garbage Collection

### ✅ DO: Reduce Allocation Pressure in Hot Paths

**Example:**
```go
// Good: reuse slice
var buffer []byte
for i := 0; i < 1000; i++ {
    buffer = buffer[:0] // reuse
    buffer = append(buffer, data...)
}

// Bad: allocate every iteration
for i := 0; i < 1000; i++ {
    buffer := make([]byte, 0) // new allocation
    buffer = append(buffer, data...)
}
```

**Why:** Fewer allocations mean less GC work. See [Memory Efficiency](goperf/memory-efficiency.md).

### ❌ DON'T: Tune GOGC Without Profiling

**Example:**
```go
// Bad: tuning without evidence
GOGC=200 ./app // "More memory = better!"

// Good: profile first, then tune
// Use pprof to confirm GC is the bottleneck
```

**Why:** Default GOGC (100) is usually optimal. Tuning without data often makes things worse. See [Memory Efficiency](goperf/memory-efficiency.md).

### ✅ DO: Set GOMEMLIMIT in Containerized Environments

**Example:**
```bash
# Container limit: 512MiB
GOMEMLIMIT=400MiB ./app
```

**Why:** Prevents OOM kills by giving GC room to act before hitting hard limits. See [Memory Efficiency](goperf/memory-efficiency.md).

### ❌ DON'T: Set GOMEMLIMIT Too Low

**Why:** Triggers excessive GC cycles and increases CPU load. See [Memory Efficiency](goperf/memory-efficiency.md).

## Compiler Optimizations

### ✅ DO: Use Build Flags to Reduce Binary Size

**Example:**
```bash
go build -ldflags="-s -w" ./cmd/app
```

**Why:** Strips debug info and reduces binary size. See [Leveraging Compiler Optimization Flags](goperf/compiler-flags.md).

### ❌ DON'T: Strip Debug Info in Development

**Why:** Makes debugging and profiling impossible. See [Leveraging Compiler Optimization Flags](goperf/compiler-flags.md).

## Context Management

### ✅ DO: Propagate Context Through Function Parameters

**Example:**
```go
func process(ctx context.Context, data []byte) error {
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
        // do work
    }
}
```

**Why:** Enables cancellation and timeout propagation. See [Efficient Context Management](goperf/context-management.md).

### ❌ DON'T: Store Context in Structs

**Example:**
```go
// Bad: context in struct
type Service struct {
    ctx context.Context
}

// Good: pass as parameter
func (s *Service) Process(ctx context.Context) error
```

**Why:** Contexts should be request-scoped, not stored. See [Efficient Context Management](goperf/context-management.md).

## Zero-Copy Techniques

### ✅ DO: Use Slicing for Efficient Data Access

**Example:**
```go
// Good: slice shares underlying array
data := make([]byte, 1024)
header := data[0:16]  // no copy
payload := data[16:]  // no copy
```

**Why:** Avoids copying and reduces allocations. See [Zero-Copy Techniques](goperf/zero-copy.md).

### ❌ DON'T: Copy Large Byte Slices Unnecessarily

**Why:** Copying is expensive. Use slicing or pass by reference. See [Zero-Copy Techniques](goperf/zero-copy.md).

## High-Concurrency Systems

### ✅ DO: Tune File Descriptor Limits

**Example:**
```bash
ulimit -n 65535
```

**Why:** Required for handling thousands of concurrent connections. See [Managing 10K+ Concurrent Connections](goperf/10k-connections.md).

### ✅ DO: Monitor and Limit Connection Counts

**Example:**
```go
transport := &http.Transport{
    MaxConnsPerHost: 100, // Prevent stampedes
}
```

**Why:** Prevents resource exhaustion and improves stability. See [Efficient Use of net/http](goperf/networking-optimization.md).

### ❌ DON'T: Ignore Connection Lifecycle

**Why:** Leaked connections exhaust resources and cause failures. See [Connection Lifecycle Observability](goperf/connection-lifecycle.md).

## General Principles

### ✅ DO: Profile Before Optimizing

**Example:**
```bash
go test -bench=. -cpuprofile=cpu.prof
go tool pprof cpu.prof
```

**Why:** Optimize what matters, not what you think matters. See [Benchmarking and Load Testing](goperf/benchmarking-load-testing.md).

### ❌ DON'T: Optimize Prematurely

**Why:** Adds complexity without measurable benefit. Measure first, then optimize.

### ✅ DO: Write Benchmarks for Hot Paths

**Example:**
```go
func BenchmarkProcess(b *testing.B) {
    data := make([]byte, 1024)
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        process(data)
    }
}
```

**Why:** Provides feedback loop for performance improvements. See [Benchmarking and Load Testing](goperf/benchmarking-load-testing.md).

### ❌ DON'T: Trust Benchmarks Without Real-World Validation

**Why:** Benchmarks can be misleading. Validate with production workloads. See [Benchmarking and Load Testing](goperf/benchmarking-load-testing.md).

---

For detailed explanations, examples, and benchmarks, see the full [Go Performance Guide](goperf/index.md).

