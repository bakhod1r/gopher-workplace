# The Chain That Kept Walking

**Level:** senior  
**Topic:** 06-design-patterns-in-go — chain of responsibility

## Context

Payments are routed past a priority list: the cheapest rail that can take the
amount claims it, and claiming means the money has already moved. Finance opened a
ticket that reads badly — small payments are being routed over the *expensive*
rail, and reconciliation shows some of them settled twice. The routing table has
not changed in months; the walk has.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[chainshortcircuitbug.go](chainshortcircuitbug.go). Find it and fix it.

Required behaviour of `Handle`:

- the **first** handler that claims the request decides the response;
- handlers behind the winner are never called;
- nil entries are skipped;
- when nobody claims, the zero `Response` and `false` come back.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
New(cash≤100, wire≤10000).Handle({Amount: 50})

Want: {cash 50}, true
Got:  {wire 50}, true      // the walk continued and wire claimed it too
```

**Example 2:**

```
two settlers, both claiming; Handle({Amount: 70})

Want: charged 70 once
Got:  charged 140          // both settlers ran
```

**Example 3:**

```
New(cash≤100).Handle({Amount: 1000000})
Output: {}, false          // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Chain of responsibility** | The pattern is defined by stopping: the first handler that claims ends the walk. |
| 2 | **Short-circuiting** | Recording the result in a variable and returning after the loop turns "first wins" into "last wins". |
| 3 | **Side effects in handlers** | `Handle` returning true is an action, not a query — running the rest of the chain repeats it. |
| 4 | **Loop exit vs loop completion** | `return` from inside the range loop is the only thing that skips the remaining elements. |
| 5 | **Claim semantics** | The bool is authoritative; a handler that claims with a zero payload has still handled the request. |
| 6 | **Idempotence** | A settlement path that can run twice for one request is a correctness bug even when the returned value happens to look right. |

## Hint

The returned value is right often enough to hide the real problem — count how many
handlers ran.

## Validate

```bash
make verify
```
