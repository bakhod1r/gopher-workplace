package payloadscratch

import (
	"fmt"
	"sync"
	"testing"
)

func TestEncode(t *testing.T) {
	cases := []struct {
		name   string
		fields []string
		want   string
	}{
		{"single_field", []string{"user=ana"}, "user=ana;"},
		{"two_fields", []string{"a", "b"}, "a;b;"},
		{"no_fields", nil, ""},
		{"empty_field", []string{""}, ";"},
		{"three_fields", []string{"x", "y", "z"}, "x;y;z;"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := NewEncoder()
			if got := e.Encode(tc.fields); got != tc.want {
				t.Fatalf("Encode(%v) = %q, want %q", tc.fields, got, tc.want)
			}
		})
	}
}

// TestSuccessiveRecordsAreIndependent is the regression test: a recycled
// scratch slice must not carry the previous audit record into the next one.
func TestSuccessiveRecordsAreIndependent(t *testing.T) {
	e := NewEncoder()
	for i := 0; i < 200; i++ {
		want := fmt.Sprintf("evt-%d;", i)
		if got := e.Encode([]string{fmt.Sprintf("evt-%d", i)}); got != want {
			t.Fatalf("record %d = %q, want %q (scratch slice carried earlier bytes)", i, got, want)
		}
	}
}

// TestConcurrentEncoders keeps the pool churning across goroutines.
func TestConcurrentEncoders(t *testing.T) {
	const workers = 16
	e := NewEncoder()

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			for j := 0; j < 50; j++ {
				field := fmt.Sprintf("w%d-%d", i, j)
				if got, want := e.Encode([]string{field}), field+";"; got != want {
					t.Errorf("Encode = %q, want %q", got, want)
					return
				}
			}
		}(i)
	}
	close(start)
	wg.Wait()
}
