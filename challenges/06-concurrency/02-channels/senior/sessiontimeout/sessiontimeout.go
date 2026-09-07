// Package sessiontimeout — Gopher Workplace challenge.
package sessiontimeout

import "time"

// AwaitLogout waits up to budget for the named session to be closed by the
// session manager, which signals by closing that session's channel. An unknown
// session ID is answered immediately with false — there is nothing to wait for.
//
// Examples:
//
//	sessions {s1: closed} id s1 => true
//	sessions {s1: open}   id s1 => false after the budget
//	sessions {s1: open}   id s9 => false immediately
func AwaitLogout(sessions map[string]chan struct{}, id string, budget time.Duration) bool {
	// CHANGE CODE BELOW THIS LINE
	logout := sessions[id]
	// CHANGE CODE ABOVE THIS LINE

	timer := time.NewTimer(budget)
	defer timer.Stop()

	select {
	case <-logout:
		return true
	case <-timer.C:
		return false
	}
}
