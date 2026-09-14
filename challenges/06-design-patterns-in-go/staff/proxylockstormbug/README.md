# One Reader At A Time

**Level:** staff  
**Topic:** 06-design-patterns-in-go — proxy

## Context

The blob cache sits in front of the renderer and is read by every
request-serving goroutine in the process. Writes arrive from one background
refresher, a few times a minute.

It was moved onto a bigger box last week — twice the cores — and throughput did
not move at all. Profiles show the cores are not busy; they are parked. The
`cache_readers_in_flight` gauge, which should track the number of cores doing
work, has read exactly **1** since the service was deployed.

The cache holds an `RWMutex`. `Len` and `Keys` use it as intended. The hot path
does not.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[proxylockstormbug.go](proxylockstormbug.go). Find it and fix it.

Required behaviour:

- concurrent `Get` calls run **at the same time**: they neither mutate the map
  nor exclude each other;
- a `Get` still copies the stored blob while the entry is protected, so a
  concurrent `Set` can never tear the bytes a caller receives;
- a `Set` remains fully exclusive — no reader is inside the cache while a write
  is in progress;
- a flood of readers must not starve the refresher.

**Difficulty dial.** `TestReadersRunConcurrently` puts one goroutine per core on
the read path and requires the cache's in-flight gauge to record **more than one
reader inside at once**. An exclusive read path pins it at exactly 1 however many
cores are pushing, and the test reports how many are queueing. The ceiling is
structural rather than a stopwatch, so it means the same thing on a laptop and on
a loaded CI box.

The suite runs under `-race`: removing the protection instead of relaxing it is
not a fix, and the detector will say so.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
8 goroutines calling Get flat out for 5 seconds

Want: PeakConcurrentReads() == 8
Got:  PeakConcurrentReads() == 1     // 7 cores parked on a mutex
```

**Example 2:**

```
adding cores to the machine

Want: read throughput rises with the core count
Got:  identical throughput, more idle cores
```

**Example 3:**

```
Set("a", ...) while readers hammer the cache
Output: the write is exclusive and lands promptly     // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Proxy pattern (read-mostly proxy)** | A proxy on the hot path is shared by every caller; its locking discipline is the service's concurrency ceiling. |
| 2 | **`sync.RWMutex`** | `RLock` admits any number of readers together and excludes only writers; `Lock` excludes everyone, readers included. |
| 3 | **Read-mostly workloads** | Reads outnumbering writes by orders of magnitude is exactly the shape `RWMutex` exists for — and exactly the shape that hides the mistake in low-traffic tests. |
| 4 | **Correct but slow is still a bug** | Nothing here returns a wrong answer. The defect is a contention ceiling, visible only in a gauge and a flat scaling curve. |
| 5 | **Copy under the lock** | The blob must be copied while still protected; dropping the lock to copy trades a contention bug for a torn read. |
| 6 | **Writer starvation** | An `RWMutex` that admitted readers unconditionally would postpone the writer forever; Go's blocks new readers once a writer is waiting. |

## Hint

Two other methods on this type read the map without changing it. Compare what
they take with what `Get` takes.

## Validate

```bash
make verify
```
