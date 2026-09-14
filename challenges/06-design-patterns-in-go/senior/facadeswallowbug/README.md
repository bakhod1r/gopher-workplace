# The Order That Silently Did Not Happen

**Level:** senior  
**Topic:** 12-design-patterns-in-go — facade

## Context

`Place` drives inventory, payment and shipping behind one call. Declined cards
show up in the logs — `payment failed: card declined`, right there — and the API
still returns 200 to the customer, who is now waiting for a parcel nobody was
paid for. The facade sees the failure. It just never passes it on.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[facadeswallowbug.go](facadeswallowbug.go). Find it and fix it.

Required behaviour when a subsystem fails:

- the diagnostic line `<name> failed: <error>` is still recorded;
- no later subsystem runs;
- `Place` returns `facadeswallowbug: <name>: <error>`, with the cause still
  reachable through `errors.Is`.

`Place` returns `nil` only when every subsystem succeeded.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
payment returns errDeclined
err := c.Place("order-1")

Want: "facadeswallowbug: payment: card declined", errors.Is(err, errDeclined)
Got:  nil
```

**Example 2:**

```
inventory ok, payment fails, shipping ok
Want log: [inventory ok, payment failed: card declined]      // already correct
```

**Example 3:**

```
every subsystem succeeds
Output: nil      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Facade pattern** | The facade is the caller's only view of the subsystems, so anything it does not return is invisible. |
| 2 | **Logging is not handling** | A log line records an event; only a returned error changes what the caller does. |
| 3 | **Error wrapping** | `fmt.Errorf("%s: %w", …)` names the subsystem and keeps the cause matchable. |
| 4 | **Control flow** | `break` leaves the loop and falls into the success return; `return` is what carries the failure out. |
| 5 | **Fail fast** | Stopping after the failing subsystem and *reporting* it are two separate obligations. |
| 6 | **`%v` vs `%w`** | The log line formats the cause for humans; the returned error must keep it for `errors.Is`. |

## Hint

The loop already stops. Look at what the function does immediately afterwards.

## Validate

```bash
make verify
```
