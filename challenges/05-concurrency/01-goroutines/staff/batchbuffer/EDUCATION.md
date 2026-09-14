# Batch Buffer

## Intuition

A slice is a three-word header — pointer, length, capacity — and `scratch[:0]` produces a new header pointing at the *same* array. Reusing a buffer that way is a genuinely good optimisation: `append` writes in place as long as the result fits in `cap`, so the loop allocates nothing.

It also means every worker that evaluates `scratch[:0]` starts writing at the same address. Two goroutines building two different statements are writing over each other, byte by byte, and the `string(line)` conversion afterwards snapshots whatever mixture happens to be there. The result is not a crash; it is a statement for account 100004 filed under account 114 — a data-integrity incident that a compliance auditor finds, not a monitoring system.

The fix is to give the optimisation the right scope. A buffer may be reused by one goroutine, never shared between them.

## Approach

1. Build each line into memory that belongs to this goroutine.
2. Declare the buffer inside the goroutine — one array per worker, reused across that worker's own iterations, shared with nobody.
3. The rest of the function is unchanged: the `lines[base+i]` writes already target distinct indices, which is safe.

## Solution

```go
// Package batchbuffer — Gopher Workplace challenge.
package batchbuffer

import "sync"

// scratch is the reusable formatting buffer that keeps the nightly run from
// allocating a byte slice per statement.
var scratch = make([]byte, 0, 64)

// RenderStatements formats one statement line per account, in account order.
// The formatting runs on workers goroutines because the batch is large and the
// formatting is the expensive part of the nightly run.
//
// Examples:
//
//	RenderStatements([]string{"a1"}, 1)     => ["statement:a1"]
//	RenderStatements(nil, 4)                => []
//	RenderStatements([]string{"a1"}, 0)     => []
func RenderStatements(accounts []string, workers int) []string {
	if len(accounts) == 0 || workers <= 0 {
		return nil
	}

	lines := make([]string, len(accounts))
	var wg sync.WaitGroup

	chunk := (len(accounts) + workers - 1) / workers
	for start := 0; start < len(accounts); start += chunk {
		end := start + chunk
		if end > len(accounts) {
			end = len(accounts)
		}

		wg.Add(1)
		go func(base int, part []string) {
			defer wg.Done()
			local := make([]byte, 0, 64)
			for i, account := range part {
				line := append(local[:0], "statement:"...)
				line = append(line, account...)
				lines[base+i] = string(line)
			}
		}(start, accounts[start:end])
	}

	wg.Wait()
	return lines
}
```

## Walkthrough

- `single_worker` renders 64 accounts correctly with the bug in place: one goroutine reusing its own buffer is exactly what the optimisation is for.
- `TestRenderStatementsUnderLoad` renders 200,000 accounts with up to 32 workers. Tens of thousands of lines come back holding another account's number — the failure message prints the first mismatch, and it is always a plausible-looking statement for the wrong customer.
- Under `-race` the detector reports concurrent writes to the shared backing array before the assertion is even reached.
- The fix moves the buffer inside the goroutine, so each worker reuses its own array across its own iterations. The package-level buffer is left unused, the allocation count is one per worker rather than one per line, and the lines are correct.
- Writing to `lines[base+i]` from several goroutines needs no lock: distinct indices of a slice are distinct memory, and `wg.Wait()` supplies the edge before the caller reads the whole slice.

## Pitfalls

- "Fixing" it by copying into the shared buffer under a mutex — correct, and it serialises the expensive part of the nightly run.
- Keeping the shared buffer and giving each worker its own *slice window* into it (`scratch[base:base:base]`). That works only if the windows never grow past their capacity, which is exactly the kind of invariant that breaks the day an account number gets longer.
- Believing `string(line)` makes the reuse safe. It copies, but only at the instant it runs; the corruption happened before.
- Moving the allocation inside the inner loop and calling it a fix. It *is* a fix, and at 200,000 lines it allocates 200,000 buffers rather than 32 — measure before choosing.
- Assuming distinct `lines[i]` writes need synchronisation. They do not; only the shared backing array did.
