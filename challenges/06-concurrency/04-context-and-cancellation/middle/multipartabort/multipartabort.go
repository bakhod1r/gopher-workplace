// Package multipartabort — Gopher Workplace challenge.
package multipartabort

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
	// TODO(candidate): implement this.
	panic("not implemented")
}
