// Package videoencodepool — Gopher Workplace challenge.
package videoencodepool

// EncodeOutcome is what the pool produced for one clip. Err is nil on success,
// and Profile is empty when Err is set.
type EncodeOutcome struct {
	Clip    string
	Profile string
	Err     error
}

// EncodeClips runs the clip queue through a fixed pool of encoder goroutines
// and reports one outcome per clip, in queue order.
//
// A transcode farm is not fail-fast: one unreadable clip must not cost the
// whole batch, so a failure is recorded against its own clip and the pool
// carries on. Every clip is encoded exactly once.
//
// Examples:
//
//	EncodeClips(["a" "bad-b"], 2, encode) => [{a a.h264 <nil>} {bad-b "" errEncode}]
//	EncodeClips(["a"], 5, encode)         => [{a a.h264 <nil>}]
//	EncodeClips(nil, 2, encode)           => []
func EncodeClips(clips []string, workers int, encode func(clip string) (string, error)) []EncodeOutcome {
	// TODO(candidate): implement this.
	panic("not implemented")
}
