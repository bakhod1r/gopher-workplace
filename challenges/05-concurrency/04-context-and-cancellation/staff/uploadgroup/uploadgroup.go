// Package uploadgroup — Gopher Workplace challenge.
package uploadgroup

import (
	"context"

	"golang.org/x/sync/errgroup"
)

// PutPart uploads one part of a multipart upload.
type PutPart func(ctx context.Context, part string) error

// UploadAll uploads every part in parallel and gives up as a unit: the first
// part that fails must stop the others, because a multipart upload with a
// missing part is worthless and the remaining parts are just burnt bandwidth.
//
// Examples:
//
//	UploadAll(ctx, 3 parts, ok)          => nil
//	UploadAll(ctx, 3 parts, oneRejects)  => errPartRejected
//	UploadAll(ctx, nil, ok)              => nil
func UploadAll(ctx context.Context, parts []string, put PutPart) error {
	// CHANGE CODE BELOW THIS LINE
	group, _ := errgroup.WithContext(ctx)
	workerCtx := ctx
	// CHANGE CODE ABOVE THIS LINE

	for _, part := range parts {
		group.Go(func() error {
			return put(workerCtx, part)
		})
	}

	return group.Wait()
}
