# Boxing Every Event

**Level:** staff  
**Topic:** 06-design-patterns-in-go — strategy

## Context

`Total` scores a batch of ingest events through whichever `Scorer` the pipeline is
configured with. It is the top allocator in the service, and the count tracks the
batch size one-for-one: 8192 events, 8193 allocations. The strategy interface is not
the problem — a method call through an interface allocates nothing.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[strategyhotpathbug.go](strategyhotpathbug.go). Find it and fix it.

The graded test asserts a flat ceiling: **at most 1 allocation per `Total` call**,
at 1024 and at 8192 events. Results must not change.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Total([1, 2, 3], Weight{Factor: 2})
Output: 12
```

**Example 2:**

```
Input:  Total([1, 9, 5], Clamp{Max: 4})
Output: 9
```

**Example 3:**

```
testing.AllocsPerRun(20, func() { sink = Total(values, s) })   // 8192 events

Want: <= 1
Got:  8193
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Strategy pattern** | Dispatching through the interface is cheap; what surrounds the dispatch is where the cost hides. |
| 2 | **Interface boxing** | Storing an `int` in an `any` puts it on the heap — once per value, unless it is a small cached integer. |
| 3 | **Escape analysis** | The box escapes because it is appended to a slice, so the compiler cannot keep it on the stack. |
| 4 | **Intermediate collections** | Materialising a result list before folding it is pure overhead when the fold is associative. |
| 5 | **Allocation-graded tests** | Measuring at two sizes separates "constant" from "linear"; one size cannot. |
| 6 | **Reading a profile** | "Allocations equal to the element count plus one" names the bug before you open the file. |

## Hint

The sum does not need a list to be summed from.

## Validate

```bash
make verify
```
