# Prefetch Pipeline

## Intuition

`page = page[:0]` looks like "start a new page", and in single-threaded code it
is — reusing the buffer is the standard way to avoid an allocation per batch.
Across a channel it means something else entirely.

The send handed a slice header to a consumer, and that header points at the
producer's backing array. Resetting the length to zero does not release the
memory; the next `append` writes over index 0 while the consumer is reading
index 0. The consumer sees a page whose contents change underneath it.

The totals stay plausible because every page still has the right length — only
the records are wrong, some counted twice and some never. That is what makes the
bug survive a code review and show up as a reconciliation mismatch weeks later.

The fix costs one allocation per page. That is the price of the ownership
transfer: memory that crosses a channel cannot also be reused by the sender.

## Approach

1. Send the full page.
2. Allocate a fresh page with the same capacity for the next batch.
3. The final short page is already a separate allocation from that step.

## Solution

```go
page := make([]string, 0, pageSize)
for _, record := range records {
	page = append(page, record)
	if len(page) == pageSize {
		pages <- page
		// The page now belongs to a consumer: start a new one.
		page = make([]string, 0, pageSize)
	}
}
if len(page) > 0 {
	pages <- page
}
```

## Walkthrough

- The table cases pin the boundaries: no records, no page size, no workers, a
  single worker, a short final page, and a page bigger than the input.
- `weigh` in the tests is content-sensitive — two different records never weigh
  the same — so a page whose contents were overwritten cannot add up to the
  right total by coincidence. A length-only weight would have hidden the bug.
- `TestRunPrefetchUnderLoad` is the graded constraint: 200,000 records at three
  consumer counts, where the reuse window is wide enough to hit every run.
- `go test -race` reports the write/read pair directly, which is the honest
  diagnosis; the wrong total is only the visible consequence.

## Pitfalls

- Reusing any buffer after sending it — slices, maps, and pooled structs alike.
- `copy` into a fresh slice instead: correct, and it allocates the same amount
  while doing extra work.
- Sending `page[:len(page):len(page)]`: capping the capacity stops a consumer's
  `append` from stomping the producer, but the producer's own overwrite of the
  existing elements is untouched — the race stays.
- Assuming the buffered channel makes it safe: capacity only decides when the
  send completes, never who owns the memory afterwards.
