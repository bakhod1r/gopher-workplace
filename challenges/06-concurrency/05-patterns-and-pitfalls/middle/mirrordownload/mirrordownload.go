// Package mirrordownload — Gopher Workplace challenge.
package mirrordownload

import (
	"context"
	"errors"
)

// ArtifactCopy is the copy of the build artifact that won the mirror race.
type ArtifactCopy struct {
	Mirror string
	Bytes  int
}

// ErrAllMirrorsFailed reports that no mirror served the artifact.
var ErrAllMirrorsFailed = errors.New("all mirrors failed")

// FetchArtifact races the mirrors for one build artifact under a connection
// budget: at most limit downloads run at once, and the first mirror to hand
// back a complete copy wins. The winner cancels the shared context, so slow
// mirrors stop transferring and mirrors still queued for a slot never start.
//
// It returns ctx.Err() if the caller's context is already finished, and
// ErrAllMirrorsFailed when no mirror served the artifact. A limit below 1
// means 1.
//
// Examples:
//
//	FetchArtifact(live ctx, "go.tar", ["slow-a" "ok-b"], 2, fetch) => {ok-b 40}
//	FetchArtifact(live ctx, "go.tar", ["dead-a"], 2, fetch)        => ErrAllMirrorsFailed
//	FetchArtifact(cancelled ctx, "go.tar", ["ok-a"], 2, fetch)     => context.Canceled
func FetchArtifact(ctx context.Context, artifact string, mirrors []string, limit int, fetch func(context.Context, string, string) (int, error)) (ArtifactCopy, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
