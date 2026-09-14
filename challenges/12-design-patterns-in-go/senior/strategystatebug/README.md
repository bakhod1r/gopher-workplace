# One Rotation for Everybody

**Level:** senior  
**Topic:** 12-design-patterns-in-go — strategy

## Context

Each service gets its own pool with its own round-robin balancer:

```go
users := NewPool(userBackends, RoundRobin())
orders := NewPool(orderBackends, RoundRobin())
```

Traffic is lopsided anyway. With two backends each, the busy pool's requests push
the quiet pool's rotation forward, so the quiet one keeps landing on the same
backend it used last time — and skipping the other.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[strategystatebug.go](strategystatebug.go). Find it and fix it.

Every balancer returned by `RoundRobin` owns its position. Sharing one balancer
value between two pools deliberately shares one rotation — that behaviour must stay.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
x := NewPool([]string{"x1", "x2"}, RoundRobin())
y := NewPool([]string{"y1", "y2"}, RoundRobin())
x.Next(), x.Next()

Want: x1, x2
Got:  x2, x1      // y's balancer already moved the cursor
```

**Example 2:**

```
p := NewPool([]string{"a", "b"}, RoundRobin())
p.Next(); p.Next(); p.Next()
fresh := NewPool([]string{"a", "b"}, RoundRobin())
fresh.Next()

Want: "a"
Got:  "b"
```

**Example 3:**

```
rr := RoundRobin()
a, b := NewPool([]string{"a","b"}, rr), NewPool([]string{"a","b"}, rr)
a.Next(), b.Next(), a.Next()

Output: a, b, a      // one balancer value, one rotation: already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Strategy pattern** | A strategy with memory is fine; *where* that memory lives decides who shares it. |
| 2 | **Closures over local state** | A variable declared inside the factory is captured per call, giving each returned strategy its own copy. |
| 3 | **Package-level state** | A package variable is process-wide: every caller, every pool, every goroutine. |
| 4 | **Identity of function values** | Two calls to `RoundRobin()` return two different values; sharing state between them has to be deliberate. |
| 5 | **Test isolation** | Package state also leaks between tests, so a suite can pass or fail depending on the order it runs in. |

## Hint

Ask who else can see the cursor.

## Validate

```bash
make verify
```
