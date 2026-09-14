package orderdedupe

import (
	"reflect"
	"strconv"
	"testing"
)

func feed(ids ...string) <-chan string {
	ch := make(chan string, len(ids))
	for _, id := range ids {
		ch <- id
	}
	close(ch)
	return ch
}

func drain(ch <-chan string) []string {
	var got []string
	for id := range ch {
		got = append(got, id)
	}
	return got
}

func TestDedupeOrderEvents(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{"repeat_after_gap", []string{"o1", "o2", "o1"}, []string{"o1", "o2"}},
		{"all_same", []string{"o1", "o1", "o1"}, []string{"o1"}},
		{"already_unique", []string{"o1", "o2", "o3"}, []string{"o1", "o2", "o3"}},
		{"adjacent_repeats", []string{"o1", "o1", "o2", "o2"}, []string{"o1", "o2"}},
		{"empty_stream", nil, nil},
		{"empty_id_is_an_id", []string{"", "", "o1"}, []string{"", "o1"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := drain(DedupeOrderEvents(feed(tc.in...)))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("deduped = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOutputIsClosed(t *testing.T) {
	out := DedupeOrderEvents(feed("o1", "o1"))
	drain(out)
	if _, ok := <-out; ok {
		t.Error("output channel was not closed after the input drained")
	}
}

func TestFirstArrivalOrderIsKept(t *testing.T) {
	var in []string
	for i := 0; i < 300; i++ {
		in = append(in, "o"+strconv.Itoa(i%50))
	}
	got := drain(DedupeOrderEvents(feed(in...)))
	if len(got) != 50 {
		t.Fatalf("len = %d, want 50", len(got))
	}
	for i, id := range got {
		if want := "o" + strconv.Itoa(i); id != want {
			t.Fatalf("out[%d] = %q, want %q", i, id, want)
		}
	}
}

func TestStreamingInputIsNotBuffered(t *testing.T) {
	in := make(chan string)
	out := DedupeOrderEvents(in)

	go func() {
		in <- "o1"
		in <- "o1"
		in <- "o2"
		close(in)
	}()

	if first := <-out; first != "o1" {
		t.Fatalf("first = %q, want o1", first)
	}
	if second := <-out; second != "o2" {
		t.Fatalf("second = %q, want o2", second)
	}
	if _, ok := <-out; ok {
		t.Error("expected the stream to end after o2")
	}
}
