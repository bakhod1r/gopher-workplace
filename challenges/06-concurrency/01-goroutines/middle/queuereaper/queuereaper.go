// Package queuereaper — Gopher Workplace challenge.
package queuereaper

// PurgeQueues drains every expired queue concurrently, never running more than
// maxParallel purges at once so the broker's admin API is not overwhelmed. It
// returns the total number of messages reaped plus the queues that could not be
// purged, sorted. A maxParallel of zero or less means "no limit".
//
// Examples:
//
//	PurgeQueues([]string{"orders.dlq"}, 2, purge)             => 3, []
//	PurgeQueues([]string{"orders.dlq", "locked"}, 2, purge)   => 3, ["locked"]
//	PurgeQueues(nil, 4, purge)                                => 0, []
func PurgeQueues(queues []string, maxParallel int, purge func(queue string) (int, error)) (int, []string) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
