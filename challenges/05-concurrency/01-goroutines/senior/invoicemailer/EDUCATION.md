# Invoice Mailer

## Intuition

Handing the caller its own copy is good hygiene — it stops later writers from mutating what the caller holds. But a copy is a photograph, and this one is taken before anybody has arrived. `Wait` is what makes the picture worth taking.

Copy after the barrier, never before it.

## Approach

1. Move `wg.Wait()` above the copy.
2. Copy the buffer once every goroutine has returned.
3. Return the copy; the shared buffer can then be dropped.
4. Nothing else changes — the per-index writes were already race-free.

## Solution

```go
// Package invoicemailer — Gopher Workplace challenge.
package invoicemailer

import "sync"

// MailInvoices runs mail over every item concurrently and returns the counts in
// input order. The caller owns the returned slice, so it is copied out of the
// shared buffer the goroutines write into — but only once they are all done.
//
// Examples:
//
//	MailInvoices([]string{"aa", "b"}, length) => [2 1]
//	MailInvoices([]string{"x"}, length)       => [1]
//	MailInvoices(nil, length)                 => []
func MailInvoices(invoices []string, mail func(string) int) []int {
	counts := make([]int, len(invoices))
	var wg sync.WaitGroup

	for i, item := range invoices {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			counts[i] = mail(item)
		}(i, item)
	}

	wg.Wait()
	snapshot := append([]int(nil), counts...)

	return snapshot
}
```

## Walkthrough

- On fast work the goroutines often finish first and the snapshot looks correct, which is what makes this survive review.
- The `snapshot_taken_after_wait` case parks every worker, so the buggy version returns a slice of zeros immediately.
- The test asserts no return within 200ms, then releases the workers and checks every count.
- `-race` also flags the copy: it reads the same slots the workers are writing.

## Pitfalls

- Reading shared state "just to look" before `Wait` — a read is still a race.
- Returning the shared buffer itself after `Wait`; correct here, but it hands out memory the goroutines referenced.
- Assuming a copy is atomic. `append` walks the slice element by element.
- Relying on a fast work function to hide the ordering, which is exactly what production load removes.
