package firehosetee

import (
	"reflect"
	"strconv"
	"sync"
	"testing"
)

func feed(events ...string) <-chan string {
	ch := make(chan string, len(events))
	for _, e := range events {
		ch <- e
	}
	close(ch)
	return ch
}

func teeBoth(in <-chan string) (archived, shown []string) {
	archive, live := TeeStream(in)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for e := range archive {
			archived = append(archived, e)
		}
	}()
	go func() {
		defer wg.Done()
		for e := range live {
			shown = append(shown, e)
		}
	}()
	wg.Wait()

	return archived, shown
}

func TestTeeStream(t *testing.T) {
	cases := []struct {
		name   string
		events []string
		want   []string
	}{
		{"two_events", []string{"e1", "e2"}, []string{"e1", "e2"}},
		{"single_event", []string{"e1"}, []string{"e1"}},
		{"empty_stream", nil, nil},
		{"repeated_values", []string{"e1", "e1", "e1"}, []string{"e1", "e1", "e1"}},
		{"longer_stream", []string{"a", "b", "c", "d", "e"}, []string{"a", "b", "c", "d", "e"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			archived, shown := teeBoth(feed(tc.events...))
			if !reflect.DeepEqual(archived, tc.want) {
				t.Errorf("archive = %v, want %v", archived, tc.want)
			}
			if !reflect.DeepEqual(shown, tc.want) {
				t.Errorf("live = %v, want %v", shown, tc.want)
			}
		})
	}
}

func TestBothOutputsAreClosed(t *testing.T) {
	archive, live := TeeStream(feed("e1"))
	teeDrain := func(ch <-chan string) {
		for range ch {
		}
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); teeDrain(archive) }()
	go func() { defer wg.Done(); teeDrain(live) }()
	wg.Wait()

	if _, ok := <-archive; ok {
		t.Error("archive channel was not closed")
	}
	if _, ok := <-live; ok {
		t.Error("live channel was not closed")
	}
}

func TestEitherSideMayReadFirst(t *testing.T) {
	// The live consumer takes e1 before the archiver does. A tee that always
	// sends to the archive first would deadlock here.
	archive, live := TeeStream(feed("e1", "e2"))

	if got := <-live; got != "e1" {
		t.Fatalf("live first = %q, want e1", got)
	}
	if got := <-archive; got != "e1" {
		t.Fatalf("archive first = %q, want e1", got)
	}
	if got := <-archive; got != "e2" {
		t.Fatalf("archive second = %q, want e2", got)
	}
	if got := <-live; got != "e2" {
		t.Fatalf("live second = %q, want e2", got)
	}
}

func TestLongStreamStaysInOrderOnBothSides(t *testing.T) {
	var events []string
	for i := 0; i < 500; i++ {
		events = append(events, "e"+strconv.Itoa(i))
	}
	archived, shown := teeBoth(feed(events...))
	if !reflect.DeepEqual(archived, events) {
		t.Error("archive stream is not the input stream in order")
	}
	if !reflect.DeepEqual(shown, events) {
		t.Error("live stream is not the input stream in order")
	}
}
