package healthpoller

import (
	"reflect"
	"strconv"
	"testing"
	"time"
)

func probes(spec map[string]string) map[string]chan string {
	out := make(map[string]chan string, len(spec))
	for name, status := range spec {
		ch := make(chan string, 1)
		if status != "" {
			ch <- status
		}
		out[name] = ch
	}
	return out
}

// poll calls PollHealth with a bounded wait, so a poller that blocks on a
// silent probe fails the test instead of hanging the suite.
func poll(t *testing.T, p map[string]chan string) map[string]string {
	t.Helper()

	done := make(chan map[string]string, 1)
	go func() { done <- PollHealth(p) }()

	select {
	case got := <-done:
		return got
	case <-time.After(3 * time.Second):
		t.Fatal("PollHealth never returned: it blocked waiting for a probe")
		return nil
	}
}

func TestPollHealth(t *testing.T) {
	cases := []struct {
		name string
		spec map[string]string
		want map[string]string
	}{
		{"one_silent_probe", map[string]string{"web": "ok", "db": ""}, map[string]string{"web": "ok", "db": "unknown"}},
		{"all_reporting", map[string]string{"web": "degraded"}, map[string]string{"web": "degraded"}},
		{"all_silent", map[string]string{"web": "", "db": ""}, map[string]string{"web": "unknown", "db": "unknown"}},
		{"no_probes", nil, map[string]string{}},
		{"three_probes", map[string]string{"web": "ok", "db": "ok", "cache": ""}, map[string]string{"web": "ok", "db": "ok", "cache": "unknown"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := poll(t, probes(tc.spec))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("PollHealth = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSnapshotConsumesTheWaitingStatus(t *testing.T) {
	p := probes(map[string]string{"web": "ok"})

	if got := poll(t, p); got["web"] != "ok" {
		t.Fatalf("web = %q, want ok", got["web"])
	}
	// The status has been consumed, so a second snapshot reports unknown.
	if got := poll(t, p); got["web"] != "unknown" {
		t.Errorf("second snapshot: web = %q, want unknown", got["web"])
	}
}

func TestManySilentProbesStillReturnPromptly(t *testing.T) {
	spec := make(map[string]string, 50)
	for i := 0; i < 50; i++ {
		spec["probe"+strconv.Itoa(i)] = ""
	}
	got := poll(t, probes(spec))
	if len(got) != 50 {
		t.Fatalf("got %d statuses, want 50", len(got))
	}
	for name, status := range got {
		if status != "unknown" {
			t.Fatalf("%s = %q, want unknown", name, status)
		}
	}
}
