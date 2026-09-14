// Package flagoverride — Gopher Workplace challenge.
package flagoverride

import (
	"sync"
	"sync/atomic"
)

// Flags answers "is this feature on for this user?" on every request. Three
// layers decide the answer, and each gets the synchronisation its access
// pattern deserves: a global kill switch read on every single call (atomic), a
// per-user override map written by support staff and read constantly
// (sync.Map, which is built for exactly this disjoint-keys workload), and the
// rollout defaults, replaced rarely and read often (RWMutex).
type Flags struct {
	mu        sync.RWMutex
	defaults  map[string]bool
	overrides sync.Map // "flag\x00user" -> bool
	kill      atomic.Bool
	lookups   atomic.Int64
}

// overrideKey builds the composite key for one user's override of one flag.
func overrideKey(flag, user string) string {
	return flag + "\x00" + user
}

// NewFlags returns a Flags seeded with a copy of defaults.
//
// Examples:
//
//	NewFlags(map[string]bool{"newui": true}).Enabled("newui", "u1") => true
//	NewFlags(nil).Enabled("newui", "u1")                            => false
func NewFlags(defaults map[string]bool) *Flags {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Enabled resolves a flag for a user: the kill switch wins over everything, a
// per-user override wins over the default, and an unknown flag is off.
//
// Examples:
//
//	f := NewFlags(map[string]bool{"newui": true}); f.Enabled("newui", "u1") => true
//	f.SetOverride("newui", "u1", false); f.Enabled("newui", "u1")           => false
//	f.KillSwitch(true); f.Enabled("newui", "u2")                            => false
func (f *Flags) Enabled(flag, user string) bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// SetOverride pins a flag on or off for one user.
//
// Examples:
//
//	f := NewFlags(nil); f.SetOverride("newui", "u1", true); f.Enabled("newui", "u1") => true
func (f *Flags) SetOverride(flag, user string, on bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// ClearOverride removes a user's override and reports whether one existed.
//
// Examples:
//
//	f.SetOverride("newui", "u1", true); f.ClearOverride("newui", "u1") => true
//	NewFlags(nil).ClearOverride("newui", "u1")                         => false
func (f *Flags) ClearOverride(flag, user string) bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// KillSwitch turns every flag off at once, or restores normal resolution.
//
// Examples:
//
//	f := NewFlags(map[string]bool{"newui": true}); f.KillSwitch(true); f.Enabled("newui", "u1") => false
func (f *Flags) KillSwitch(on bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// SetDefault changes a flag's rollout default.
func (f *Flags) SetDefault(flag string, on bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.defaults[flag] = on
}

// Killed reports whether the kill switch is engaged.
func (f *Flags) Killed() bool { return f.kill.Load() }

// Lookups returns how many times a flag has been resolved.
func (f *Flags) Lookups() int64 { return f.lookups.Load() }

// Overrides returns how many per-user overrides are stored.
func (f *Flags) Overrides() int {
	n := 0
	f.overrides.Range(func(_, _ any) bool {
		n++
		return true
	})
	return n
}
