## v1.7.3 (2026-12-14)

### Fix

- **circular**: When `Offer` overwrites the oldest item in a full queue, `Peek` and `Get` now return the oldest remaining item. This preserves FIFO order and prevents a subsequent `Offer` from discarding another item after a `Get`. Thanks @bardrop (#100).

### CI

- Release provenance is available through `gh attestation download`. The workflow no longer tries to attach the bundle after GitHub has made the release immutable (#99).

## v1.7.2 (2026-11-07)

### Docs

- Package synopsis and README name all five queue types and use "ring buffer" and "FIFO" for the circular and linked queues.
- Remove the retired Go Report Card badge.

### CI

- Releases carry SLSA v1 build provenance as GitHub artifact attestations, with the Sigstore bundle attached to the release.
- `ExampleBlocking` and the Delay `GetWait` test no longer assert on wall-clock timing (#92). The test suite also runs on Windows and macOS.

## v1.7.1 (2026-11-07)

### Fix

- **priority**: `Pop` zeros the vacated slot so pointer `T` popped via `Get`, `Clear` or `Iterator` is reclaimable (was: retained by the backing array until the next `Reset` or overwrite). Thanks @dajiaohuang (#90).

## v1.7.0 (2026-04-21)

### Feat

- **delay**: new `Delay[T comparable]` queue. Elements become dequeuable at a deadline computed by a caller-supplied function at `Offer` time; `Get` errors until the head is due, `GetWait` sleeps until it is. Built on a typed min-heap by deadline; zero-alloc steady-state offer/get.

### Docs

- README: add a "Choosing a queue" decision table, a Quick start snippet, a Features bullet list, a prominent pkg.go.dev link, and Contributing / Security / License sections.
- README: fix inconsistencies across the per-queue examples (variable naming, indentation, `Println` vs `Printf`).

## v1.6.0 (2026-04-21)

### Fix

- **priority**: `MarshalJSON` now emits elements in priority order (was: arbitrary heap-array order)
- **blocking**: `Reset` honours capacity instead of restoring the untrimmed initial slice
- **blocking**: `Reset` broadcasts `notFullCond` so producers blocked in `OfferWait` wake
- **blocking**: `NewBlocking` copies the caller's slice instead of aliasing it
- **blocking**: `Get` and `Clear` zero popped slots so pointer `T` no longer leaks via the backing array
- **blocking**: producers `Broadcast` instead of `Signal`; drop the fragile `PeekWait` cascade
- **circular**: `Reset` honours capacity when `len(initial) > capacity` (was: corrupt size)
- **circular**: `Reset` zeros slots past the initial set so pointer `T` is reclaimable
- **priority**: `Reset` allocates a fresh backing slice instead of leaking past the new length
- Validate capacity at construction; panic with a clear message on `<= 0` (Circular) / `< 0` (Priority)

### Perf

- **linked**: internal free list recycles popped nodes; steady-state offer/get drops to 0 allocs
- **circular**: `Contains` and `MarshalJSON` walk in two contiguous chunks instead of per-element modulo
- **priority**: `MarshalJSON` sorts a copy with `sort.Slice` instead of `heap.Init` + N `heap.Pop`

### Docs / refactor

- Refresh README benchmarks
- Fix stale package overview ("2 implementations" → 4) and copy-paste comment typos
- `Linked.Iterator` holds the lock for the whole call (consistency with other queues)

## v1.5.0 (2026-04-20)

### Fix

- **priority,blocking,circular**: `Iterator()` now takes a write lock — it mutates queue state (was: read lock, race-prone)
- **circular**: `Contains` loop bounds with non-zero head no longer skips elements or reads out of range
- **circular**: `drainQueue` drains all elements (loop size captured before `pop` decrements it)

### Perf

- **circular**: preallocate slice for `Clear` and `MarshalJSON`; zero popped slot for GC
- **linked**: `Iterator` fills a buffered channel synchronously instead of spawning a goroutine
- **linked**: preallocate `Clear` and `MarshalJSON` results
- **priority**: `Reset` simplified to single reslice + copy

### Docs / security

- Add `SECURITY.md` with private-disclosure process
- Add `CONTRIBUTING.md`
- Add `.github/CODEOWNERS`
- Harden all GitHub Actions workflows: pinned by commit SHA, minimum `permissions:` scope
- Add OpenSSF Scorecard workflow + README badges
- Enforce 100% test coverage in CI
- Add signed releases via goreleaser + cosign keyless (Sigstore)

## v1.4.0 (2025-05-13)

### Feat

- **blocking**: fix `Reset()` unbound memory growth potential
- implement `MarshalJSON` for all queues

## v1.3.0 (2023-10-24)

### Feat

- **linked**: add linked queue implementation with tests

### Fix

- **linked**: make linked queue implementation thread-safe

## v1.2.1 (2023-05-08)

### Fix

- fix a bug caused by not calling the (*sync.Cond).Wait() method in a loop

## v1.2.0 (2023-04-14)

### Feat

- implement `Circular Queue` and add tests

## v1.1.0 (2023-03-23)

### Feat

- change the queue type parameter from `any` to `comparable`
- add `Contains`, `Peek`, `Size`, `IsEmpty`, `Iterator` and `Clear` methods to the Queue interface and implementations. In order to implement the `Contains` method the type parameter used by the queues was changed to `comparable` from `any`

## v0.9.0 (2023-02-03)

### Feat

- **priority**: removed lesser interface. added fuzz and benchmarks
- **priority**: remove lesser interface and use a less func

## v0.8.0 (2023-01-25)

### Feat

- Implement reset for all queue. Add missing source code from previous commit. Update readme
- add missing source code. update readme
- improve the `Queue` interface, implement `Priority` queue, fix `Blocking` tests, provide example tests

## v0.7.0 (2023-01-13)

### Feat

- **blocking**: implement the `Offer` method which returns an error in case the queue is full

## v0.6.0 (2023-01-12)

### Feat

- **options**: added `capacity` option
- **blocking**: implement `Get` method, it returns an error if there are no available elements in the queue

## v0.5.0 (2023-01-08)

### Feat

- **blocking**: remove internal channel and implement peek

## v0.4.1 (2022-09-12)

### Refactor

- **blocking**: remove unnecessary ctx.Done case from Blocking.Refill()

## v0.4.0 (2022-09-11)

### Feat

- **blocking**: use buffered channel as the queue storage, as u/Cidan suggested

## v0.3.1 (2022-09-03)

### Refactor

- **blocking**: change the index type from `atomic.Uint32` to `atomic.Uintptr`

## v0.3.0 (2022-09-02)

### Feat

- **blocking**: add `Peek` method, which returns but does not remove an element

### Refactor

- **blocking**: store index and sync as values instead of pointers

## v0.2.0 (2022-09-01)

### Feat

- **blocking**: as per u/skeeto comment, remove the useless error returns

### Fix

- **deadlock**: fix the deadlock caused by unsynchronized index and broadcast channel

## v0.1.1 (2022-09-01)

### Refactor

- **blocking_queue**: rename `Get` into `Take`

## v0.1.0 (2022-09-01)

### Feat

- **blocking_queue**: add first `blocking queue` implementation
