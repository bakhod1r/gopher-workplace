# Replica Lag Gauges

## Intuition

There are two different questions hiding in "a concurrent map of counters", and they want different tools.

*Which keys exist?* changes rarely — a replica is added once and then reports forever. That is the map's job, and `sync.Map` handles it with `LoadOrStore`, whose whole purpose is to make find-or-create a single atomic step so that sixty-four goroutines racing on a brand-new key end up sharing one gauge instead of clobbering each other.

*What is this key's value?* changes constantly. That is emphatically **not** the map's job. By storing a `*atomic.Int64`, the pointer in the map never changes after creation, and an update is one atomic store into memory the map is not even aware of. Reporters for different replicas never touch the same cache line; a reader scanning every gauge never blocks a reporter.

## Approach

1. `Report`: guard `replica == ""`. `g, _ := m.gauges.LoadOrStore(replica, new(atomic.Int64))`; `g.(*atomic.Int64).Store(lag)`; `m.reports.Add(1)`.
2. `Lag`: `g, ok := m.gauges.Load(replica)`; if `!ok` return `0, false`; else `g.(*atomic.Int64).Load(), true`.
3. `Laggards`: start from `out := []string{}` — not `var out []string`, so an empty result is an empty slice rather than nil. `Range` over the map, appending keys whose gauge exceeds the threshold, then `sort.Strings(out)`.

## Solution

```go
func (m *Monitor) Report(replica string, lag int64) {
	if replica == "" {
		return
	}
	g, _ := m.gauges.LoadOrStore(replica, new(atomic.Int64))
	g.(*atomic.Int64).Store(lag)
	m.reports.Add(1)
}

func (m *Monitor) Lag(replica string) (int64, bool) {
	g, ok := m.gauges.Load(replica)
	if !ok {
		return 0, false
	}
	return g.(*atomic.Int64).Load(), true
}

func (m *Monitor) Laggards(threshold int64) []string {
	out := []string{}
	m.gauges.Range(func(k, v any) bool {
		if v.(*atomic.Int64).Load() > threshold {
			out = append(out, k.(string))
		}
		return true
	})
	sort.Strings(out)
	return out
}
```

## Walkthrough

`TestMonitorSameReplicaManyReporters` is the one that pins down `LoadOrStore`. Sixty-four goroutines call `Report("shared", 42)` simultaneously against an empty map:

- Each constructs its own `new(atomic.Int64)` and offers it. `sync.Map` installs exactly one of them and returns *that* one to all sixty-four callers.
- Every goroutine then stores 42 into the same gauge. `Replicas()` is 1 — a duplicate would mean two gauges for one replica, with half the reports landing in the one nobody reads.

`TestMonitorConcurrentReporters` gives each of twelve replicas a private goroutine and a fixed lag, so the end state is fully determined no matter how the fifty reports per replica interleave: replica *r* has lag *10r*. `Laggards(55)` then has exactly one right answer — the six replicas from 60 upward, in sorted order.

And in `TestMonitorReadersDuringReports`, twenty-four readers repeatedly assert that `stable` still reads 5 while eight reporters churn other keys. Disjoint keys means genuinely zero interference: the readers never see a torn value and never wait.

## Pitfalls

- **Storing plain `int64` values and updating with `m.gauges.Store(replica, lag)`.** It works, but every update rewrites the map entry — and any read-modify-write on the value (a `+=`) becomes a lost-update race, because `Load` then `Store` is not atomic.
- **Ignoring `LoadOrStore`'s returned value** and storing into the gauge you constructed. If another goroutine won, your gauge is not in the map and your report disappears.
- **`m.gauges.Load` then `m.gauges.Store` as a find-or-create.** Two goroutines both miss, both create, and one gauge is orphaned along with every report written to it.
- **Returning `nil` from `Laggards` when nothing qualifies.** Callers that range over it are fine, but a test comparing lengths or JSON-encoding the result is not; start with an empty slice.
- **Using `>=` for the threshold.** "Lagging by more than 50" excludes exactly 50; the test pins this.
- **Copying the `Monitor`.** It contains a `sync.Map` and an `atomic.Int64`; both must not be copied, and `go vet` says so.
- **Reaching for `sync.Map` reflexively.** It is the right choice *here* — many keys, disjoint writers, values that are pointers — and the wrong one for a small map read under an `RWMutex`, where it is measurably slower.
