# Built Before the Singleton Existed

**Level:** senior  
**Topic:** 06-design-patterns-in-go — singleton

## Context

Every service in the fleet resolves its database as `db.unknown.svc` — the fallback
that was only ever meant for a missing configuration. `Region()` returns `eu-west`
correctly, `Replicas()` returns 3, and `loadSettings` plainly runs. Only the value
derived from the settings is wrong.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[singletoninitorderbug.go](singletoninitorderbug.go). Find it and fix it.

`Endpoint` must be derived from the loaded settings, and everything built on it —
`EndpointHost`, `ShardNames` — must agree with `Region()`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Endpoint

Want: "db.eu-west.svc"
Got:  "db.unknown.svc"
```

**Example 2:**

```
ShardNames()

Want: ["db.eu-west.svc-0", "db.eu-west.svc-1", "db.eu-west.svc-2"]
Got:  ["db.unknown.svc-0", …]
```

**Example 3:**

```
Region(), Replicas()
Output: "eu-west", 3      // the singleton itself is fine
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Singleton pattern** | Anything derived from a singleton inherits its initialisation ordering problem. |
| 2 | **Package initialisation order** | Package-level variable initialisers run **before** `init()` functions, in dependency order. |
| 3 | **Dependency tracking** | Go orders variables by the identifiers their initialiser *expressions* reference; a variable written inside a function is invisible to that analysis. |
| 4 | **Eager vs lazy derivation** | A `var X = f()` freezes `f`'s answer at init time; a function call defers it to first use. |
| 5 | **Fallbacks that hide bugs** | Returning `"db.unknown.svc"` instead of failing turns a start-up ordering bug into a silent misconfiguration. |
| 6 | **Testing initialisation** | The bug is fixed by the time any test body runs, so the test must assert on the derived value itself. |

## Hint

Two things run at start-up. Which one runs first?

## Validate

```bash
make verify
```
