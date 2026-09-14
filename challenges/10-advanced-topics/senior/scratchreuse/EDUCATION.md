# A Pool Entry Must Come Back Empty

## Intuition

`sync.Pool` is storage, not a constructor. `New` runs only when the pool is empty; on a hit you get the exact object someone else finished with, contents and all.

## Approach

1. Get the builder from the pool.
2. Reset it immediately, before writing anything.
3. Write the rows, Put it back, and return the string.

## Solution

```go
import (
	"strings"
	"sync"
)

var pool = sync.Pool{New: func() any { return new(strings.Builder) }}

// Render joins rows with newlines using a pooled scratch buffer.
//
// The buffer is borrowed for the duration of the call and returned when it
// is done. A buffer coming out of the pool has whatever the previous borrower
// left in it.
//
// Examples:
//
// 	Render([]string{"a", "b"}) => "a\nb\n"
func Render(rows []string) string {
	b := pool.Get().(*strings.Builder)
	b.Reset()
	defer pool.Put(b)
	for _, r := range rows {
		b.WriteString(r)
		b.WriteByte('\n')
	}
	return b.String()
}
```

## Walkthrough

`TestRenderRepeated` only fails from the second call onward: the first Get misses the pool and runs `New`, which is why an unloaded service looks correct.

## Pitfalls

- Resetting just before `Put` instead of after `Get` — any early return skips it.
- Abandoning the pool to dodge the bug, which throws away the reuse the pool exists for.
- Putting back a builder whose returned string still aliases its buffer; `strings.Builder.String` is safe here, but a `bytes.Buffer` view would not be.
