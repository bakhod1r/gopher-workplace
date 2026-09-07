package failoverswitch

import (
	"reflect"
	"strconv"
	"testing"
	"time"
)

func feed(ticks ...string) <-chan string {
	ch := make(chan string, len(ticks))
	for _, t := range ticks {
		ch <- t
	}
	close(ch)
	return ch
}

// read calls ReadWithFailover with a bounded wait, so a feed the reader can
// never receive from fails the test instead of hanging the suite.
func read(t *testing.T, primary, standby <-chan string) []string {
	t.Helper()

	done := make(chan []string, 1)
	go func() { done <- ReadWithFailover(primary, standby) }()

	select {
	case got := <-done:
		return got
	case <-time.After(3 * time.Second):
		t.Fatal("ReadWithFailover never returned: it is blocked on a channel that can never deliver")
		return nil
	}
}

func TestReadWithFailover(t *testing.T) {
	cases := []struct {
		name             string
		primary, standby []string
		want             []string
	}{
		{"primary_then_standby", []string{"t1", "t2"}, []string{"t3"}, []string{"t1", "t2", "t3"}},
		{"primary_empty", nil, []string{"t3"}, []string{"t3"}},
		{"standby_empty", []string{"t1"}, nil, []string{"t1"}},
		{"both_empty", nil, nil, nil},
		{"long_primary", []string{"a", "b", "c", "d"}, []string{"e"}, []string{"a", "b", "c", "d", "e"}},
		{"long_standby", []string{"a"}, []string{"b", "c", "d"}, []string{"a", "b", "c", "d"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := read(t, feed(tc.primary...), feed(tc.standby...))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ReadWithFailover = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPrimaryIsPreferredUntilItCloses(t *testing.T) {
	primary := make(chan string)
	standby := feed("standby-1")
	done := make(chan []string, 1)

	go func() { done <- ReadWithFailover(primary, standby) }()

	primary <- "primary-1"
	primary <- "primary-2"
	close(primary)

	select {
	case got := <-done:
		want := []string{"primary-1", "primary-2", "standby-1"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ReadWithFailover = %v, want %v", got, want)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ReadWithFailover never returned")
	}
}

func TestLongRunAcrossBothFeeds(t *testing.T) {
	var first, second []string
	for i := 0; i < 250; i++ {
		first = append(first, "p"+strconv.Itoa(i))
		second = append(second, "s"+strconv.Itoa(i))
	}
	got := read(t, feed(first...), feed(second...))
	if len(got) != 500 {
		t.Fatalf("read %d ticks, want 500", len(got))
	}
	if got[0] != "p0" || got[249] != "p249" || got[250] != "s0" {
		t.Errorf("feeds were not read primary-first: %v ...", got[:3])
	}
}
