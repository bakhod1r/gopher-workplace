package buildfanout

import (
	"reflect"
	"testing"
)

// stream runs StreamBuildLog and reports a panic as a test failure.
func stream(t *testing.T, lines []string, out chan string, cancel <-chan struct{}) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("StreamBuildLog panicked: %v", r)
		}
	}()
	StreamBuildLog(lines, out, cancel)
}

func TestStreamBuildLog(t *testing.T) {
	cases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{"two_lines", []string{"l1", "l2"}, []string{"l1", "l2"}},
		{"single_line", []string{"l1"}, []string{"l1"}},
		{"no_lines", nil, nil},
		{"many_lines", []string{"a", "b", "c", "d"}, []string{"a", "b", "c", "d"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := make(chan string, len(tc.lines)+1)
			stream(t, tc.lines, out, make(chan struct{}))

			var got []string
			for l := range out {
				got = append(got, l)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("out = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCancelledStreamClosesOnce(t *testing.T) {
	out := make(chan string) // unbuffered and unread: only the cancel arm is ready
	cancel := make(chan struct{})
	close(cancel)

	stream(t, []string{"l1", "l2"}, out, cancel)

	if _, open := <-out; open {
		t.Error("out was not closed after cancellation")
	}
}

func TestFollowerRangesToCompletionAfterCancel(t *testing.T) {
	out := make(chan string)
	cancel := make(chan struct{})
	close(cancel)

	done := make(chan int, 1)
	go func() {
		count := 0
		for range out {
			count++
		}
		done <- count
	}()

	stream(t, []string{"l1", "l2", "l3"}, out, cancel)
	<-done
}

func TestUncancelledStreamAlsoClosesOnce(t *testing.T) {
	out := make(chan string, 4)
	stream(t, []string{"l1"}, out, make(chan struct{}))

	for range out {
	}
	if _, open := <-out; open {
		t.Error("out was not closed")
	}
}
