// Package shardbackupfanin — Gopher Workplace challenge.
package shardbackupfanin

import "context"

// ShardUpload records how many bytes one database shard pushed to cold storage.
type ShardUpload struct {
	Shard string
	Bytes int
}

// BackupShards fans the shard list out to a fixed pool of uploader goroutines
// and fans their results back in over a single results channel. The uploads
// are returned sorted by shard name, so the report is stable no matter which
// worker finished first.
//
// The pool shares one cancellable context: the first upload error cancels it
// and is returned with a nil slice.
//
// Examples:
//
//	BackupShards(live ctx, [users orders], 2, upload) => [{orders 60} {users 50}]
//	BackupShards(live ctx, [corrupt-1], 2, upload)    => errUpload
//	BackupShards(cancelled ctx, [users], 2, upload)   => context.Canceled
func BackupShards(ctx context.Context, shards []string, workers int, upload func(context.Context, string) (int, error)) ([]ShardUpload, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
