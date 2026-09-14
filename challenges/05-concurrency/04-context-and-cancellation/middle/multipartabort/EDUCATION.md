# Abort the Multipart Upload You Will Never Finish

## Intuition

A multipart upload is a distributed transaction with a commit (`complete`) and a rollback (`abort`), and like every rollback in this topic, the rollback is most often triggered by the very cancellation that would disable it. Calling `abort(ctx)` on a cancelled context is a call that does nothing, silently, on exactly the failure path where the cleanup matters most — and the cost is invisible: parts that no listing shows and every invoice charges.

So the shape is the same as any compensating action: detach with `context.WithoutCancel`, re-impose a small budget with `WithTimeout`, and make sure every branch that gives up goes through it.

## Approach

1. Guard on `ctx.Err()` and on `parts <= 0` — neither has anything to abort.
2. Define an `abandon` closure that builds the detached, budgeted context and calls `abort`.
3. Loop the parts: guard, upload, collect the ETag.
4. Any failure calls `abandon()` and returns `(len(etags), err)`.
5. `complete(ctx, etags)`; on failure `abandon()` too; otherwise return `(len(etags), nil)`.

## Solution

```go
import (
	"context"
	"time"
)

// UploadPart uploads one part of the multipart upload and returns its ETag.
type UploadPart func(ctx context.Context, part int) (string, error)

// CompleteUpload finalises the object from the uploaded part ETags.
type CompleteUpload func(ctx context.Context, etags []string) error

// AbortUpload tells the object store to discard the parts of an upload that
// will never be completed. It runs on a context detached from the caller's,
// because an upload abandoned by a cancelled request is exactly the upload that
// must be cleaned up.
type AbortUpload func(ctx context.Context) error

// UploadObject uploads a backup in parts and either completes the object or
// leaves nothing behind. Parts that are uploaded but never completed are
// invisible in bucket listings and are billed until a lifecycle rule notices
// them weeks later, so every failure path aborts the upload explicitly under
// its own budget.
//
// It returns the number of parts uploaded and the reason it stopped: nil when
// the object was completed, ctx.Err() when the caller went away, or the store's
// own error.
//
// Examples:
//
//	UploadObject(ctx, 3, upload, complete, abort, time.Minute) => 3, nil
//	UploadObject(ctx, 3, upload failing on part 2, ...)        => 1, the store error (upload aborted)
//	UploadObject(cancelled ctx, 3, ...)                        => 0, context.Canceled (nothing started)
func UploadObject(ctx context.Context, parts int, upload UploadPart, complete CompleteUpload, abort AbortUpload, abortBudget time.Duration) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if parts <= 0 {
		return 0, nil
	}

	abandon := func() {
		abortCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), abortBudget)
		defer cancel()
		_ = abort(abortCtx)
	}

	etags := make([]string, 0, parts)
	for part := 1; part <= parts; part++ {
		if err := ctx.Err(); err != nil {
			abandon()
			return len(etags), err
		}

		etag, err := upload(ctx, part)
		if err != nil {
			abandon()
			return len(etags), err
		}
		etags = append(etags, etag)
	}

	if err := complete(ctx, etags); err != nil {
		abandon()
		return len(etags), err
	}

	return len(etags), nil
}
```

## Walkthrough

- **Happy path.** Three parts, three ETags, one completion, no abort. The object exists and nothing is orphaned.
- **A part fails.** Part 2 errors, so only one ETag was collected. `abandon()` runs on a live, budgeted context — the test asserts `Err() == nil` and the presence of a deadline — and the store discards part 1.
- **Client leaves mid-upload.** Part 2 uploads successfully and cancels the request; the guard before part 3 stops the loop. Two parts exist in the store and both are discarded, on a context the cancellation cannot touch. Using `ctx` here would leave two orphaned parts every time a backup is interrupted, which is the exact bug this puzzle is about.
- **Completion fails.** The parts are all up but the object never materialised, so the same cleanup applies — the count returned is 3, because that is genuinely how far it got.
- **Nothing started.** An already-cancelled caller and a zero-part upload both return without calling abort: aborting an upload that was never initiated is an error at the store, not a tidy-up.

## Pitfalls

- `abort(ctx)` on the cancelled path: a no-op precisely when it is needed, and the failure is invisible until the storage bill arrives.
- Aborting in a `defer` that runs on the success path too — that deletes the object you just completed.
- Inlining the abort at each of the three failure sites: three copies that drift, and the one that gets forgotten is always the cancellation branch.
- Detaching with `context.Background()` and losing the credentials, tenant, or trace values the store client reads off the context.
- Returning `len(etags)` as if it were a success count. It is progress, and it is only meaningful next to the error that stopped the upload.
