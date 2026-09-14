# The Budget Nobody Enforced

**Level:** staff  
**Topic:** 06-design-patterns-in-go — facade

## Context

The gateway was built to give each dependency a 100 ms budget, so one sick
subsystem could degrade a response instead of holding it hostage. Then quota
started hanging, and every request sat open for the full client deadline — five
seconds each — until the connection pool filled and the whole service went with it.
The budget is stored on the `Gateway`. It is never actually spent.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[facadetimeoutbug.go](facadetimeoutbug.go). Find it and fix it.

Each subsystem gets at most `perCall` to answer. The graded test wedges the middle
subsystem behind a 100 ms budget under a 5 s caller deadline and requires the whole
call to finish under 400 ms. Everything else must stay true:

- a subsystem that overruns is abandoned and the ones after it still run;
- the overrun surfaces as `facadetimeoutbug: <name>: <error>` with
  `errors.Is(err, context.DeadlineExceeded)` true;
- failures are joined in subsystem order, causes still matchable with `errors.Is`;
- a caller deadline shorter than `perCall` still wins — no subsystem outlives it;
- `Run` returns `nil` only when every subsystem answered inside its budget.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
NewGateway(100ms, auth, quota, audit), quota never answers, caller deadline 5s

Want: ~100ms, error naming quota, audit still called
Got:  5.001s — quota was handed the caller's whole deadline
```

**Example 2:**

```
caller deadline 50ms, perCall 10s, the subsystem wedges

Output: returns in ~50ms      // already correct, and must stay correct
```

**Example 3:**

```
alpha refuses, mid ok, beta refuses

Output error: "facadetimeoutbug: alpha: a down\nfacadetimeoutbug: beta: b down"
        // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Facade pattern** | The facade owns the request budget; a subsystem cannot police a deadline it was never given. |
| 2 | **`context.WithTimeout`** | Derives a child that ends at the earlier of its own deadline and the parent's — which is why the caller's deadline keeps winning for free. |
| 3 | **`WithCancel` vs `WithTimeout`** | Both give you a `cancel`; only one of them ever fires on its own. |
| 4 | **`DeadlineExceeded` vs `Canceled`** | The context error tells the caller whether the subsystem ran out of time or was called off. |
| 5 | **Bulkheading** | Per-dependency budgets are what keep one wedged backend from consuming the whole request pool. |
| 6 | **`cancel` discipline** | `cancel()` after each call, in-loop — a `defer` inside a loop leaks every timer until `Run` returns. |

## Hint

The `perCall` field is read exactly nowhere in `Run`. Find the line that should be
reading it.

## Validate

```bash
make verify
```
