# Checking Cancellation Too Late

## Intuition

A cancellation check answers "should I start the next unit of work?" — so it has to run before that unit, not after it. Placed after the upload, it prevents nothing, and worse, it hides the part that just succeeded: the count is returned before the increment, so the resume offset points at work the store already holds.

## Approach

1. At the top of each iteration, check `ctx.Err()` and return the count so far with it.
2. Only then upload the part.
3. Return the store's error unchanged if the part is rejected.
4. Increment the counter after a successful upload.

## Solution

```go
// Package uploadresume — Gopher Workplace challenge.
package uploadresume

import "context"

// PutPart uploads one part of a multipart upload and returns when the object
// store has durably accepted it.
type PutPart func(ctx context.Context, part string) error

// ResumeUpload uploads the remaining parts of a multipart upload one at a time
// and reports how many were accepted, so a later call can resume from there.
// Parts are large and expensive: once the upload is abandoned, no further part
// may be pushed to the object store.
//
// Examples:
//
//	ResumeUpload(ctx, 5 parts, ok store)               => 5, nil
//	ResumeUpload(cancelled ctx, 5 parts, ok store)     => 0, context.Canceled (no part uploaded)
//	ResumeUpload(ctx, 5 parts, client aborts at part-2) => 3, context.Canceled
func ResumeUpload(ctx context.Context, parts []string, put PutPart) (int, error) {
	uploaded := 0
	for _, part := range parts {
		if cerr := ctx.Err(); cerr != nil {
			return uploaded, cerr
		}
		if err := put(ctx, part); err != nil {
			return uploaded, err
		}
		uploaded++
	}
	return uploaded, nil
}
```

## Walkthrough

- `already_aborted` starts with a cancelled context. With the defect, part-0 is uploaded first and only then is the check reached: the store holds a part the caller never wanted, and the call returns `0, context.Canceled`.
- The test catches it on the store's ledger, which must be empty.
- `aborted_mid_upload` shows the second half: part-2 is stored, then the abort lands. The defect returns `2` (the increment is skipped), so the resume re-uploads part-2.
- With the check moved before `put`, the counter reaches 3 and the fourth iteration stops cleanly with `3, context.Canceled`.

## Pitfalls

- The defect: `ctx.Err()` is checked after `put`, so a cancelled upload still stores a part and reports the offset one short. Fix: check before the upload.
- Letting the context check mask the store's error — check them in the order the work happens.
- Checking only once before the loop, which never notices a mid-upload abort.
- Incrementing before the upload succeeds, which reports work the store never accepted.
