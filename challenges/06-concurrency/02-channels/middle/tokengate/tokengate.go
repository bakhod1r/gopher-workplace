// Package tokengate — Gopher Workplace challenge.
package tokengate

// AdmitRequests runs a request batch past a token-bucket gate. The tokens
// channel is pre-filled with the remaining budget; taking one token admits one
// request. A request that cannot take a token immediately is throttled instead
// of waiting. Tokens are spent, never returned. Both slices keep the input
// order and are nil when empty.
//
// Examples:
//
//	tokens 2, requests r1,r2,r3 => admitted [r1 r2], throttled [r3]
//	tokens 0, requests r1       => admitted nil,     throttled [r1]
//	tokens 5, requests r1       => admitted [r1],    throttled nil
func AdmitRequests(tokens chan struct{}, requests []string) (admitted, throttled []string) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
