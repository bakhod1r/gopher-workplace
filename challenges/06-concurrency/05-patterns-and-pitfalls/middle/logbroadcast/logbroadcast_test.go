package logbroadcast

import (
	"reflect"
	"strconv"
	"testing"
)

func write(subscriber, line string) string { return subscriber + "<" + line }

func closedDone() chan struct{} {
	done := make(chan struct{})
	close(done)
	return done
}

func TestBroadcastLog(t *testing.T) {
	open := make(chan struct{})
	defer close(open)

	cases := []struct {
		name        string
		done        <-chan struct{}
		lines       []string
		subscribers []string
		want        map[string][]string
	}{
		{"two_subscribers", open, []string{"l1"}, []string{"archive", "live"},
			map[string][]string{"archive": {"archive<l1"}, "live": {"live<l1"}}},
		{"stream_order_kept", open, []string{"l1", "l2", "l3"}, []string{"archive"},
			map[string][]string{"archive": {"archive<l1", "archive<l2", "archive<l3"}}},
		{"three_subscribers", open, []string{"l1", "l2"}, []string{"a", "b", "c"},
			map[string][]string{
				"a": {"a<l1", "a<l2"},
				"b": {"b<l1", "b<l2"},
				"c": {"c<l1", "c<l2"},
			}},
		{"no_lines", open, nil, []string{"archive"},
			map[string][]string{"archive": {}}},
		{"no_subscribers", open, []string{"l1"}, nil, map[string][]string{}},
		{"tail_stopped", closedDone(), []string{"l1", "l2"}, []string{"archive", "live"},
			map[string][]string{"archive": {}, "live": {}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := BroadcastLog(tc.done, tc.lines, tc.subscribers, write)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("BroadcastLog() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBroadcastLogReachesEverySubscriber(t *testing.T) {
	const nLines, nSubs = 400, 7

	lines := make([]string, nLines)
	for i := range lines {
		lines[i] = "line-" + strconv.Itoa(i)
	}
	subscribers := make([]string, nSubs)
	for i := range subscribers {
		subscribers[i] = "sub-" + strconv.Itoa(i)
	}

	open := make(chan struct{})
	defer close(open)

	got := BroadcastLog(open, lines, subscribers, write)
	if len(got) != nSubs {
		t.Fatalf("got %d subscribers, want %d", len(got), nSubs)
	}
	for _, sub := range subscribers {
		written := got[sub]
		if len(written) != nLines {
			t.Fatalf("subscriber %q wrote %d lines, want %d", sub, len(written), nLines)
		}
		for i, line := range lines {
			if want := write(sub, line); written[i] != want {
				t.Fatalf("subscriber %q line %d = %q, want %q", sub, i, written[i], want)
			}
		}
	}
}
