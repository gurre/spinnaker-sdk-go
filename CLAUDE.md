# CLAUDE.md

- Spinnaker-4.3.0.189.dmg has been installed and is available at /Applications/Spinnaker and dependencies pkg-config libomp libusb ffmpeg are installed using brew.
- See SPINNAKER_SDK_MACOS.md for how the SDK works on MacOS.
- See HOWTO.md for a guide on how to implement.

## Golang

- Replace code as needed to create a elegant implementation. No backwards compatibility is required.
- Make sure tests and linter passes, otherwise fix the tests. Run tests with -race flag.
- Use Dependency inversion principle and declare local interfaces for dependencies.
- Comment code based on behavior and design constraints, exported methods should have usage examples.
- Consider service boundries and separation of concern. Packages must not have leaky abstractions.
- Add comments to all tests. Explain what it does and motivate why the test should exist.
- Lint and test code before calling done.
  - golangci-lint run --config ./.golangci.yml ./...
  - go test -memprofile=mem.out ./... && go tool pprof -top -alloc_objects mem.out
- Identify hot paths and create selected benchmarks.
- Profile memory with `go test -bench=. -memprofile=mem.out && go tool pprof -top -alloc_objects mem.out`.
- Clean-up once done, remove unused and temporary code, if you have started background processes make sure they are terminated.
- Check package local documentation for drift. Remove irrelevant, overly verbose and code blobs doom to become outdated from docs.
- Always align Go structs. It's free to implement and often leads to better memory efficiency without changing any logic—only field order needs to be adjusted. https://goperf.dev/01-common-patterns/fields-alignment/
- Use pointers when assigning to Go interfaces.
- Use `go doc` cli to research Go libraries and their API.
- Avoid returning nil values from functions, instead return empty structs or slices.
- Prefer duplicated code over convoluted DRY refactoring.
- Amundsen's Maxim states that when designing a Web API you must treat your data model, object model, resource model and message model as distinct layers.

## Performance Optimization

When building performant Go applications, consult the performance guides in `docs/goperf/` and the quick reference in `docs/goperf-summary.md`. Start with profiling (`go test -bench=. -cpuprofile=cpu.prof -memprofile=mem.out`) to identify bottlenecks before optimizing.
Focus on reducing allocations in hot paths: use `sync.Pool` for short-lived objects, preallocate slices/maps when size is known, and avoid interface boxing of large structs.
Always align struct fields from largest to smallest for better memory efficiency. For networking, drain HTTP response bodies, set reasonable timeouts, and use context for cancellation.
Batch operations when possible and use buffered I/O for repeated small writes. Avoid premature optimization—measure first with benchmarks and profiling, then optimize based on data.
See `docs/goperf-summary.md` for DOs and DON'Ts with examples, and `docs/goperf/index.md` for detailed chapters on memory management, concurrency, networking, and more.

## Concurrency Pitfalls

### Shutdown flush with cancelled context
When using async operations that check `ctx.Done()` (like `bus.Publish`), the final flush during shutdown must NOT use the cancelled context. Use `context.Background()` for final drain operations:
```go
// BAD: flushBatch uses ctx which is already cancelled
case <-ctx.Done():
    flushBatch()  // bus.Publish(ctx, ...) returns early!

// GOOD: use background context for final flush
case <-ctx.Done():
    flushBatch(context.Background())
```

### Channel close races with sender goroutines
When multiple goroutines send to a channel, ensure ALL senders have stopped before closing. Use separate WaitGroups for ordered shutdown:
```go
// BAD: closer goroutine may still be sending when we close
close(done)
close(outputCh)  // RACE: sender might be in the middle of send
wg.Wait()

// GOOD: wait for sender to exit before closing channel
close(done)
senderWg.Wait()     // Wait for sender goroutine to exit
close(outputCh)     // Now safe to close
receiverWg.Wait()
```

### Wrapper pattern breaks observability
Creating wrapper objects for config overrides loses stats tracking on the original. Either share state or modify in place:
```go
// BAD: wrapper has fresh stats, original never updated
wrapper := &Module{config: modifiedConfig, handler: original.handler}
wrapper.Start()  // wrapper.stats updated, original.stats = 0

// GOOD: modify config in place, call Start on original
original.config.Partitions = newPartitions
original.Start()  // original.stats updated correctly
```

### sync.Pool with async consumers
Never release pooled objects after async publish - subscribers may still be reading:
```go
// BAD: use-after-free when subscriber reads released object
bus.Publish(ctx, topic, events)
pool.Put(events[0])  // Subscriber still reading!

// GOOD: let GC handle it, or have subscriber release
bus.Publish(ctx, topic, events)
// Don't release - subscriber will release after processing
```

## Tests

- IMPORTANT: ALWAYS test the actual implementation through imports. NEVER duplicate the implementation

Use this checklist when implementing tests:

- Each test has a clear, descriptive name describing the behavior
- Each test verifies one specific behavior
- Tests only public interfaces (no unexported fields/methods)
- No tests for standard library behavior (JSON marshaling, etc.)
- No tests for unexported helper functions
- Minimal assertions per test (ideally 1-2)
- Common setup extracted to helper functions marked with `t.Helper()`
- Test mocks/doubles moved to end of file or separate file
- All tests still pass after refactoring


### Rules

- Run integration tests using integration/run.sh.
- Never use mocks in integration tests
- Use integration/run.sh to run integration tests
- Always print CLI commands on a single line, avoid \\n.
- Do a code review of the uncommited changes, make sure changes align with the intended goal, only first then make a git commit using git cli. Use max 3 lines for the message and don't mention claude code or cursor.
- Read README.md
- Use go doc to get a glimpse of the codebase, prefer it over grep, eg `go doc`.
