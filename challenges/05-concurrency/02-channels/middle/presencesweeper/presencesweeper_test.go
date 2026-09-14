package presencesweeper

import (
	"reflect"
	"testing"
	"time"
)

// script drives joins and ticks from one goroutine over unbuffered channels,
// so exactly one of the two select arms is ever ready at a time.
type step struct {
	user string // empty means "tick"
}

func run(steps ...step) [][]string {
	joins := make(chan string)
	ticks := make(chan time.Time)
	done := make(chan [][]string, 1)

	go func() { done <- SweepPresence(joins, ticks) }()

	for _, s := range steps {
		if s.user == "" {
			ticks <- time.Now()
			continue
		}
		joins <- s.user
	}
	close(joins)

	return <-done
}

func join(user string) step { return step{user: user} }
func tick() step            { return step{} }

func TestSweepPresence(t *testing.T) {
	cases := []struct {
		name  string
		steps []step
		want  [][]string
	}{
		{"two_windows", []step{join("a"), join("b"), tick(), join("c"), tick()}, [][]string{{"a", "b"}, {"c"}}},
		{"empty_tick_publishes_nothing", []step{join("a"), tick(), tick()}, [][]string{{"a"}}},
		{"tail_flushed_on_close", []step{join("a"), tick(), join("b")}, [][]string{{"a"}, {"b"}}},
		{"no_ticks_one_snapshot", []step{join("a"), join("b")}, [][]string{{"a", "b"}}},
		{"no_joins_at_all", []step{tick(), tick()}, nil},
		{"join_order_kept", []step{join("c"), join("a"), join("b"), tick()}, [][]string{{"c", "a", "b"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := run(tc.steps...)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("snapshots = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNilTickerDisablesSweeping(t *testing.T) {
	joins := make(chan string, 3)
	joins <- "a"
	joins <- "b"
	close(joins)

	got := SweepPresence(joins, nil)
	want := [][]string{{"a", "b"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("snapshots = %v, want %v", got, want)
	}
}

func TestSnapshotsDoNotShareBackingArrays(t *testing.T) {
	got := run(join("a"), join("b"), tick(), join("c"), join("d"), tick())
	if len(got) != 2 {
		t.Fatalf("snapshots = %v, want 2", got)
	}
	got[0][0] = "mutated"
	if got[1][0] != "c" {
		t.Errorf("snapshots share a backing array: second = %v", got[1])
	}
}

func TestRealTickerDrivesSnapshots(t *testing.T) {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	joins := make(chan string, 2)
	joins <- "a"
	joins <- "b"
	close(joins)

	got := SweepPresence(joins, ticker.C)
	var users []string
	for _, snap := range got {
		users = append(users, snap...)
	}
	if !reflect.DeepEqual(users, []string{"a", "b"}) {
		t.Errorf("users = %v, want [a b]", users)
	}
}
