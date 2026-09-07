// Package pushnotifyfanout — Gopher Workplace challenge.
package pushnotifyfanout

// PushReport splits a notification fan-out into the device tokens that took
// the push and the ones that rejected it.
type PushReport struct {
	Delivered []string
	Failed    []string
}

// FanOutPush sends one notification to every registered device token with at
// most limit pushes in flight, using a buffered channel as a counting
// semaphore.
//
// Unlike a fail-fast job, a broadcast must reach everybody it can: a rejected
// token is recorded and the fan-out continues. Both report slices come back
// sorted, and every token appears in exactly one of them. A limit below 1
// means 1.
//
// Examples:
//
//	FanOutPush(["ok-a" "gone-b"], 2, push) => {["ok-a"] ["gone-b"]}
//	FanOutPush(["ok-a"], 5, push)          => {["ok-a"] []}
//	FanOutPush(nil, 2, push)               => {[] []}
func FanOutPush(tokens []string, limit int, push func(token string) error) PushReport {
	// TODO(candidate): implement this.
	panic("not implemented")
}
