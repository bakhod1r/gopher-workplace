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
		// CHANGE CODE BELOW THIS LINE
		err := put(ctx, part)
		if cerr := ctx.Err(); cerr != nil {
			return uploaded, cerr
		}
		if err != nil {
			return uploaded, err
		}
		// CHANGE CODE ABOVE THIS LINE
		uploaded++
	}
	return uploaded, nil
}
