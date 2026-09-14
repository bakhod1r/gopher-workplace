# Built Before the Singleton Existed

## Intuition

Go initialises a package in two phases: package-level variables first (in dependency
order), then `init()` functions. `var Endpoint = buildEndpoint()` is phase one;
`loadSettings()` is called from `init()`, which is phase two. So `buildEndpoint` runs
while `settings` is still nil, takes the fallback branch, and freezes
`"db.unknown.svc"` into an exported variable for the life of the process.

Dependency ordering does not save this. Go orders variables by the identifiers their
initialiser expressions mention; `settings` is never assigned in an initialiser
expression, only inside a function, so the analysis sees no dependency to order.

Everything downstream — `EndpointHost`, `ShardNames` — is wrong for the same reason,
while `Region()` and `Replicas()` are fine because they read the singleton at *call*
time, after `init` has run.

## Approach

1. Make the derivation ensure the singleton exists rather than assuming it does.
2. `buildEndpoint` calls `loadSettings()` when `settings` is nil.
3. The `init()` call remains harmless — whichever runs first, the settings are loaded
   before they are read.

## Solution

```go
func buildEndpoint() string {
	if settings == nil {
		loadSettings()
	}
	return "db." + settings.Region + ".svc"
}
```

Deriving lazily removes the ordering question entirely:

```go
func Endpoint() string { return "db." + Region() + ".svc" }
```

— a better design in general, at the cost of changing the exported API from a
variable to a function.

## Walkthrough

With the bug, phase one evaluates `buildEndpoint()`, finds `settings == nil`, and
returns the fallback. Phase two then loads the settings — too late for `Endpoint`,
which already holds its value. `TestEndpointAgreesWithRegion` states the invariant
directly: a value derived from a singleton must match the singleton.

With the fix, phase one's call loads the settings itself, so `Endpoint` is built from
real data whether it is evaluated before or after `init`.

## Pitfalls

- "Just move `init()` above the `var`": source order does not matter — variables
  always initialise before `init` functions.
- Splitting the code across files and relying on filename order: within a package,
  variable initialisation still precedes every `init`.
- Removing the nil guard so it panics instead: louder, and still a start-up failure.
- Keeping the eager `var` and adding a second `init()` that recomputes `Endpoint` —
  it works, and every new derived variable needs its own patch.
- Testing only `Region()` and `Replicas()`, which read the singleton lazily and pass
  either way.
