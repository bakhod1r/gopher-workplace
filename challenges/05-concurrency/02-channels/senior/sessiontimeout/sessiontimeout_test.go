package sessiontimeout

import (
	"testing"
	"time"
)

func sessions(closed []string, open []string) map[string]chan struct{} {
	out := make(map[string]chan struct{}, len(closed)+len(open))
	for _, id := range closed {
		ch := make(chan struct{})
		close(ch)
		out[id] = ch
	}
	for _, id := range open {
		out[id] = make(chan struct{})
	}
	return out
}

func TestAwaitLogout(t *testing.T) {
	cases := []struct {
		name   string
		closed []string
		open   []string
		id     string
		budget time.Duration
		want   bool
	}{
		{"session_logged_out", []string{"s1"}, nil, "s1", time.Second, true},
		{"session_still_active", nil, []string{"s1"}, "s1", 40 * time.Millisecond, false},
		{"unknown_session", nil, []string{"s1"}, "s9", 30 * time.Second, false},
		{"unknown_session_empty_map", nil, nil, "s1", 30 * time.Second, false},
		{"one_of_many", []string{"s1"}, []string{"s2", "s3"}, "s1", time.Second, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			done := make(chan bool, 1)
			go func() { done <- AwaitLogout(sessions(tc.closed, tc.open), tc.id, tc.budget) }()

			select {
			case got := <-done:
				if got != tc.want {
					t.Errorf("AwaitLogout = %v, want %v", got, tc.want)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("AwaitLogout never returned")
			}
		})
	}
}

func TestUnknownSessionAnswersImmediately(t *testing.T) {
	done := make(chan bool, 1)
	go func() {
		done <- AwaitLogout(sessions(nil, []string{"s1"}), "missing", 30*time.Second)
	}()

	select {
	case got := <-done:
		if got {
			t.Error("AwaitLogout = true, want false for an unknown session")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("AwaitLogout waited out the budget for an unknown session: it is waiting on a nil channel")
	}
}

func TestKnownSessionStillHonoursTheBudget(t *testing.T) {
	start := time.Now()
	if AwaitLogout(sessions(nil, []string{"s1"}), "s1", 60*time.Millisecond) {
		t.Fatal("AwaitLogout = true, want false while the session is active")
	}
	if elapsed := time.Since(start); elapsed < 50*time.Millisecond {
		t.Errorf("returned after %v, want it to wait out the 60ms budget", elapsed)
	}
}

func TestLogoutDuringTheWaitIsSeen(t *testing.T) {
	s := sessions(nil, []string{"s1"})
	done := make(chan bool, 1)

	go func() { done <- AwaitLogout(s, "s1", 10*time.Second) }()

	time.AfterFunc(30*time.Millisecond, func() { close(s["s1"]) })

	select {
	case got := <-done:
		if !got {
			t.Error("AwaitLogout = false, want true after the session logged out")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("AwaitLogout did not notice the logout")
	}
}
