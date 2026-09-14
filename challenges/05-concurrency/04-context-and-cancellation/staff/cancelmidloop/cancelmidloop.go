// Package cancelmidloop — Gopher Workplace challenge.
package cancelmidloop

import "context"

// Reindex walks the documents and applies apply to each one, reporting how many
// it processed. A reindex runs for minutes over millions of documents while the
// operator watches; cancelling it has to stop it now, not at the end.
//
// It returns ctx.Err() if it stopped early, nil if it finished the batch.
//
// Examples:
//
//	Reindex(ctx, docs, apply)                => len(docs), nil
//	cancel() after 100 docs                  => ~100, context.Canceled
func Reindex(ctx context.Context, docs []int, apply func(doc int)) (int, error) {
	// CHANGE CODE BELOW THIS LINE
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	done := 0
	for _, doc := range docs {
		apply(doc)
		done++
	}

	return done, nil
	// CHANGE CODE ABOVE THIS LINE
}
