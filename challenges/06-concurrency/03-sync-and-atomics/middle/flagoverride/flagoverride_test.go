package flagoverride

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
)

func TestFlagsResolution(t *testing.T) {
	cases := []struct {
		name      string
		defaults  map[string]bool
		override  *bool
		kill      bool
		flag      string
		user      string
		want      bool
		wantCount int
	}{
		{"default_on", map[string]bool{"newui": true}, nil, false, "newui", "u1", true, 0},
		{"default_off", map[string]bool{"newui": false}, nil, false, "newui", "u1", false, 0},
		{"unknown_flag", map[string]bool{"newui": true}, nil, false, "other", "u1", false, 0},
		{"nil_defaults", nil, nil, false, "newui", "u1", false, 0},
		{"override_turns_on", map[string]bool{"newui": false}, boolp(true), false, "newui", "u1", true, 1},
		{"override_turns_off", map[string]bool{"newui": true}, boolp(false), false, "newui", "u1", false, 1},
		{"kill_beats_default", map[string]bool{"newui": true}, nil, true, "newui", "u1", false, 0},
		{"kill_beats_override", map[string]bool{"newui": false}, boolp(true), true, "newui", "u1", false, 1},
		{"empty_user", map[string]bool{"newui": true}, nil, false, "newui", "", true, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := NewFlags(tc.defaults)
			if tc.override != nil {
				f.SetOverride(tc.flag, tc.user, *tc.override)
			}
			f.KillSwitch(tc.kill)
			if got := f.Enabled(tc.flag, tc.user); got != tc.want {
				t.Errorf("Enabled(%q, %q) = %v, want %v", tc.flag, tc.user, got, tc.want)
			}
			if got := f.Overrides(); got != tc.wantCount {
				t.Errorf("Overrides() = %d, want %d", got, tc.wantCount)
			}
			if got := f.Killed(); got != tc.kill {
				t.Errorf("Killed() = %v, want %v", got, tc.kill)
			}
			if got := f.Lookups(); got != 1 {
				t.Errorf("Lookups() = %d, want 1", got)
			}
		})
	}
}

func boolp(b bool) *bool { return &b }

func TestFlagsOverrideIsPerUser(t *testing.T) {
	f := NewFlags(map[string]bool{"newui": false})
	f.SetOverride("newui", "beta-user", true)

	if !f.Enabled("newui", "beta-user") {
		t.Error("Enabled for the overridden user = false, want true")
	}
	if f.Enabled("newui", "other-user") {
		t.Error("the override leaked to another user")
	}
	if f.Enabled("otherflag", "beta-user") {
		t.Error("the override leaked to another flag")
	}
}

func TestFlagsClearOverride(t *testing.T) {
	f := NewFlags(map[string]bool{"newui": true})
	if f.ClearOverride("newui", "u1") {
		t.Error("ClearOverride on a missing override = true, want false")
	}
	f.SetOverride("newui", "u1", false)
	if got := f.Enabled("newui", "u1"); got {
		t.Error("override was not applied")
	}
	if !f.ClearOverride("newui", "u1") {
		t.Error("ClearOverride on an existing override = false, want true")
	}
	if got := f.Enabled("newui", "u1"); !got {
		t.Error("Enabled after clearing the override = false, want the default true")
	}
	if got := f.Overrides(); got != 0 {
		t.Errorf("Overrides() = %d, want 0", got)
	}
}

func TestFlagsKillSwitchIsReversible(t *testing.T) {
	f := NewFlags(map[string]bool{"newui": true})
	f.KillSwitch(true)
	if f.Enabled("newui", "u1") {
		t.Error("Enabled while killed = true, want false")
	}
	f.KillSwitch(false)
	if !f.Enabled("newui", "u1") {
		t.Error("Enabled after un-killing = false, want true")
	}
}

// TestFlagsConcurrentReadsAndWrites runs the hot read path against support
// staff setting overrides and a release engineer moving defaults.
func TestFlagsConcurrentReadsAndWrites(t *testing.T) {
	const readers, writers, perWriter = 32, 8, 30
	f := NewFlags(map[string]bool{"newui": true, "checkout": false})

	start := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(writers)
	for w := 0; w < writers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWriter; i++ {
				user := "u" + strconv.Itoa(w) + "-" + strconv.Itoa(i)
				f.SetOverride("newui", user, i%2 == 0)
				if !f.Enabled("newui", user) && i%2 == 0 {
					t.Errorf("override for %q did not take effect", user)
					return
				}
			}
		}(w)
	}

	var on atomic.Int64
	wg.Add(readers)
	for r := 0; r < readers; r++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 60; i++ {
				if f.Enabled("newui", "stable-user") {
					on.Add(1)
				}
				if f.Enabled("nonexistent", "stable-user") {
					t.Error("Enabled for an unknown flag = true, want false")
					return
				}
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 40; i++ {
			f.SetDefault("checkout", i%2 == 0)
		}
	}()

	close(start)
	wg.Wait()

	if got, want := on.Load(), int64(readers*60); got != want {
		t.Errorf("stable-user saw the flag on %d times, want %d", got, want)
	}
	if got, want := f.Overrides(), writers*perWriter; got != want {
		t.Errorf("Overrides() = %d, want %d", got, want)
	}
	if got := f.Lookups(); got < int64(readers*60) {
		t.Errorf("Lookups() = %d, want at least %d", got, readers*60)
	}
}

// TestFlagsKillSwitchUnderLoad flips the global switch while readers resolve.
func TestFlagsKillSwitchUnderLoad(t *testing.T) {
	const readers = 24
	f := NewFlags(map[string]bool{"newui": true})

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(readers + 1)
	for r := 0; r < readers; r++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 100; i++ {
				f.Enabled("newui", "u1")
			}
		}()
	}
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 100; i++ {
			f.KillSwitch(i%2 == 0)
		}
	}()
	close(start)
	wg.Wait()

	f.KillSwitch(true)
	if f.Enabled("newui", "u1") {
		t.Error("Enabled while killed = true, want false")
	}
}
