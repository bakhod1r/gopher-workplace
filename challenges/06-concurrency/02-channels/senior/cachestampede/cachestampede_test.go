package cachestampede

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// drain ranges over the entries with a bounded wait, so a channel that is
// never closed fails the test instead of hanging the suite.
func drain(t *testing.T, entries <-chan Entry) []Entry {
	t.Helper()

	done := make(chan []Entry, 1)
	go func() {
		var got []Entry
		for e := range entries {
			got = append(got, e)
		}
		done <- got
	}()

	select {
	case got := <-done:
		return got
	case <-time.After(3 * time.Second):
		t.Fatal("ranging over the warmed entries never finished: the channel is not closed")
		return nil
	}
}

func TestWarmKeys(t *testing.T) {
	cases := []struct {
		name string
		keys []string
		want []Entry
	}{
		{"two_keys", []string{"a", "b"}, []Entry{{"a", "A"}, {"b", "B"}}},
		{"single_key", []string{"a"}, []Entry{{"a", "A"}}},
		{"no_keys", nil, nil},
		{"empty_slice", []string{}, nil},
		{"duplicates_loaded_once", []string{"a", "a", "b"}, []Entry{{"a", "A"}, {"b", "B"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := drain(t, WarmKeys(tc.keys, strings.ToUpper))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("WarmKeys = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEmptyWarmPassClosesImmediately(t *testing.T) {
	entries := WarmKeys(nil, strings.ToUpper)

	select {
	case _, open := <-entries:
		if open {
			t.Error("an empty warm pass produced an entry")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("an empty warm pass never closed its channel")
	}
}

func TestChannelIsClosedAfterTheLastEntry(t *testing.T) {
	entries := WarmKeys([]string{"a", "b"}, strings.ToUpper)
	drain(t, entries)

	select {
	case _, open := <-entries:
		if open {
			t.Error("channel was not closed")
		}
	case <-time.After(time.Second):
		t.Fatal("receiving from the drained channel blocked: it was never closed")
	}
}
