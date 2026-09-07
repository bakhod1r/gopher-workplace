package bufferpool

import (
	"bytes"
	"runtime"
	"strconv"
	"sync"
	"testing"
)

func TestEncode(t *testing.T) {
	cases := []struct {
		name   string
		record string
		want   string
	}{
		{"word", "hello", "<hello>"},
		{"empty", "", "<>"},
		{"punctuation", "a,b", "<a,b>"},
		{"long_record", string(bytes.Repeat([]byte("x"), 300)), "<" + string(bytes.Repeat([]byte("x"), 300)) + ">"},
		{"unicode", "héllo", "<héllo>"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var e Encoder
			if got := string(e.Encode(tc.record)); got != tc.want {
				t.Errorf("Encode(%q) = %q, want %q", tc.record, got, tc.want)
			}
		})
	}
}

// TestFrameSurvivesLaterEncodes is the ownership test: a frame handed to the
// caller must not be rewritten by the next record to pass through the encoder.
func TestFrameSurvivesLaterEncodes(t *testing.T) {
	var e Encoder

	first := e.Encode("alpha")
	if string(first) != "<alpha>" {
		t.Fatalf("first frame = %q, want <alpha>", first)
	}

	for i := 0; i < 8; i++ {
		e.Encode("bravo-" + strconv.Itoa(i))
	}

	if string(first) != "<alpha>" {
		t.Fatalf("the first frame became %q: the buffer was handed back to the pool while the caller still owned it", first)
	}
}

func TestTwoFramesAreIndependent(t *testing.T) {
	var e Encoder

	a := e.Encode("one")
	b := e.Encode("two")

	if string(a) != "<one>" || string(b) != "<two>" {
		t.Fatalf("frames = %q and %q, want <one> and <two>", a, b)
	}
	if &a[0] == &b[0] {
		t.Error("two frames share the same backing array")
	}
}

// TestConcurrentEncodesStayIntact is the pressure test: 100_000 frames across
// every core, each one still readable after the encoder has moved on.
func TestConcurrentEncodesStayIntact(t *testing.T) {
	const frames = 100_000

	workers := runtime.GOMAXPROCS(0)
	if workers < 2 {
		workers = 2
	}
	perWorker := frames / workers

	var e Encoder
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				record := "w" + strconv.Itoa(w) + "-" + strconv.Itoa(i)
				want := "<" + record + ">"

				frame := e.Encode(record)
				if string(frame) != want {
					t.Errorf("frame = %q, want %q", frame, want)
					return
				}
				// Encode again, then re-read the frame we still own.
				e.Encode("interference")
				if string(frame) != want {
					t.Errorf("frame became %q, want %q — the buffer was reused under the caller", frame, want)
					return
				}
			}
		}(w)
	}
	close(start)
	wg.Wait()
}

// TestEncodeKeepsTheScratchBufferPooled: the frame itself is a fresh
// allocation, but the scratch space must still come from the pool.
func TestEncodeKeepsTheScratchBufferPooled(t *testing.T) {
	var e Encoder
	e.Encode("warm")

	if allocs := testing.AllocsPerRun(200, func() { e.Encode("steady") }); allocs > 1 {
		t.Errorf("Encode allocates %.1f times per call, want at most 1 (the returned frame)", allocs)
	}
}
