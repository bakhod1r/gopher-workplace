// Package artifactgc — Gopher Workplace challenge.
package artifactgc

// CollectGarbage sweeps every artifact bucket: one goroutine per bucket lists
// the expired keys, then a nested goroutine deletes each key. It returns how
// many objects were actually removed plus the "bucket/key" pairs that could not
// be deleted, sorted for the next sweep's retry list.
//
// Examples:
//
//	CollectGarbage([]string{"npm"}, list, del)          => 2, []
//	CollectGarbage([]string{"docker"}, list, del)       => 1, ["docker/locked"]
//	CollectGarbage(nil, list, del)                      => 0, []
func CollectGarbage(buckets []string, list func(bucket string) []string, del func(bucket, key string) error) (int, []string) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
