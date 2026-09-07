package logshipper

import (
	"reflect"
	"strconv"
	"testing"
)

// ship feeds the agent's log lines and closes the stream from the producing
// side, exactly as the build agent does, then reports a panic as a failure.
func ship(t *testing.T, lines []string, keep int) (tail []string) {
	t.Helper()

	stream := make(chan string, len(lines)+1)
	for _, l := range lines {
		stream <- l
	}
	close(stream) // the agent owns this channel and closes it

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ShipTail panicked: %v", r)
		}
	}()
	return ShipTail(stream, keep)
}

func TestShipTail(t *testing.T) {
	cases := []struct {
		name  string
		lines []string
		keep  int
		want  []string
	}{
		{"last_two", []string{"a", "b", "c"}, 2, []string{"b", "c"}},
		{"shorter_than_keep", []string{"a"}, 5, []string{"a"}},
		{"keep_zero", []string{"a", "b"}, 0, nil},
		{"keep_negative", []string{"a"}, -2, nil},
		{"exact_length", []string{"a", "b"}, 2, []string{"a", "b"}},
		{"empty_stream", nil, 3, []string{}},
		{"keep_one", []string{"a", "b", "c"}, 1, []string{"c"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ship(t, tc.lines, tc.keep)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ShipTail = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAgentStillOwnsTheStream(t *testing.T) {
	stream := make(chan string)
	done := make(chan []string, 1)

	// The agent produces and closes; the shipper must only read.
	go func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("the build agent panicked closing its own stream: %v", r)
			}
		}()
		for i := 0; i < 5; i++ {
			stream <- "line" + strconv.Itoa(i)
		}
		close(stream)
	}()

	go func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("ShipTail panicked: %v", r)
				done <- nil
			}
		}()
		done <- ShipTail(stream, 2)
	}()

	if got := <-done; !reflect.DeepEqual(got, []string{"line3", "line4"}) {
		t.Errorf("ShipTail = %v, want [line3 line4]", got)
	}
}

func TestLongStream(t *testing.T) {
	var lines []string
	for i := 0; i < 1000; i++ {
		lines = append(lines, "l"+strconv.Itoa(i))
	}
	got := ship(t, lines, 3)
	want := []string{"l997", "l998", "l999"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ShipTail = %v, want %v", got, want)
	}
}
