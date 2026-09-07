package uploadresume

import (
	"reflect"
	"testing"
	"time"
)

// uploader produces the part IDs and closes the stream, as the real uploader
// does, reporting a panic on its own side as a test failure.
func uploader(t *testing.T, parts []string) (chan string, <-chan struct{}) {
	t.Helper()

	progress := make(chan string, len(parts)+1)
	finished := make(chan struct{})

	go func() {
		defer close(finished)
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("the uploader panicked on its own progress stream: %v", r)
			}
		}()
		for _, p := range parts {
			progress <- p
		}
		close(progress)
	}()

	return progress, finished
}

func TestResumeFrom(t *testing.T) {
	cases := []struct {
		name  string
		parts []string
		upTo  string
		want  []string
	}{
		{"checkpoint_in_the_middle", []string{"p1", "p2", "p3"}, "p2", []string{"p1", "p2"}},
		{"checkpoint_absent", []string{"p1", "p2"}, "p9", []string{"p1", "p2"}},
		{"checkpoint_first", []string{"p1", "p2", "p3"}, "p1", []string{"p1"}},
		{"checkpoint_last", []string{"p1", "p2"}, "p2", []string{"p1", "p2"}},
		{"empty_stream", nil, "p1", nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			progress, finished := uploader(t, tc.parts)

			var got []string
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("ResumeFrom panicked: %v", r)
					}
				}()
				got = ResumeFrom(progress, tc.upTo)
			}()

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ResumeFrom = %v, want %v", got, tc.want)
			}

			select {
			case <-finished:
			case <-time.After(3 * time.Second):
				t.Fatal("the uploader never finished")
			}
		})
	}
}

func TestUploaderKeepsOwnershipOfTheStream(t *testing.T) {
	progress := make(chan string)
	uploaded := make(chan struct{})

	go func() {
		defer close(uploaded)
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("the uploader panicked sending its own parts: %v", r)
			}
		}()
		for _, p := range []string{"p1", "p2", "p3", "p4"} {
			progress <- p
		}
		close(progress)
	}()

	done := make(chan []string, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("ResumeFrom panicked: %v", r)
				done <- nil
			}
		}()
		done <- ResumeFrom(progress, "p2")
	}()

	select {
	case got := <-done:
		if !reflect.DeepEqual(got, []string{"p1", "p2"}) {
			t.Errorf("ResumeFrom = %v, want [p1 p2]", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ResumeFrom never returned")
	}

	// Drain whatever the uploader still has, so it can finish cleanly.
	for range progress {
	}

	select {
	case <-uploaded:
	case <-time.After(3 * time.Second):
		t.Fatal("the uploader never finished")
	}
}
