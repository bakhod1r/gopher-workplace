package decoratepassthroughbug

import (
	"bufio"
	"bytes"
	"errors"
	"strconv"
	"testing"
)

type failFlusher struct {
	bytes.Buffer
	err error
}

func (f *failFlusher) Flush() error { return f.err }

var sinkErr error

func TestWriteCounts(t *testing.T) {
	var buf bytes.Buffer
	c := &Counter{W: &buf}
	if _, err := c.Write([]byte("hello")); err != nil {
		t.Fatalf("Write error = %v", err)
	}
	if c.Bytes != 5 || buf.String() != "hello" {
		t.Errorf("Bytes = %d, buffer = %q, want 5, \"hello\"", c.Bytes, buf.String())
	}
}

func TestFlushOnNonFlusherIsFine(t *testing.T) {
	c := &Counter{W: &bytes.Buffer{}}
	if err := c.Flush(); err != nil {
		t.Errorf("Flush() = %v, want nil for a writer that cannot flush", err)
	}
}

func TestFlushForwards(t *testing.T) {
	var sink bytes.Buffer
	bw := bufio.NewWriterSize(&sink, 64)
	c := &Counter{W: bw}

	if _, err := c.Write([]byte("buffered")); err != nil {
		t.Fatalf("Write error = %v", err)
	}
	if sink.Len() != 0 {
		t.Fatalf("sink got %d bytes before Flush, want 0", sink.Len())
	}
	if err := c.Flush(); err != nil {
		t.Fatalf("Flush error = %v", err)
	}
	if sink.String() != "buffered" {
		t.Errorf("sink = %q, want \"buffered\": Flush must reach the wrapped writer", sink.String())
	}
}

func TestFlushForwardsErrors(t *testing.T) {
	want := errors.New("device full")
	c := &Counter{W: &failFlusher{err: want}}
	if err := c.Flush(); !errors.Is(err, want) {
		t.Errorf("Flush() = %v, want %v", err, want)
	}
}

// TestNothingIsLostAtScale is the graded test: the tail that goes missing is the
// last partial buffer, so only a payload that is not a whole number of buffers
// reveals it.
func TestNothingIsLostAtScale(t *testing.T) {
	for _, n := range []int{1 << 12, 1 << 20} {
		payload := make([]byte, 0, n)
		for len(payload) < n {
			payload = append(payload, "line-"+strconv.Itoa(len(payload))+"\n"...)
		}

		var sink bytes.Buffer
		bw := bufio.NewWriterSize(&sink, 4096)
		c := &Counter{W: bw}

		for off := 0; off < len(payload); off += 100 {
			if _, err := c.Write(payload[off:min(off+100, len(payload))]); err != nil {
				t.Fatalf("Write error = %v", err)
			}
		}
		if err := c.Flush(); err != nil {
			t.Fatalf("Flush error = %v", err)
		}

		if sink.Len() != len(payload) {
			t.Errorf("payload %d bytes: sink got %d, want %d (%d bytes lost in the buffer)",
				n, sink.Len(), len(payload), len(payload)-sink.Len())
		}
		if !bytes.Equal(sink.Bytes(), payload) {
			t.Errorf("payload %d bytes: content differs", n)
		}
		if c.Bytes != int64(len(payload)) {
			t.Errorf("Bytes = %d, want %d", c.Bytes, len(payload))
		}
	}
}

func TestFlushDoesNotAllocate(t *testing.T) {
	c := &Counter{W: bufio.NewWriterSize(&bytes.Buffer{}, 64)}
	if got := testing.AllocsPerRun(100, func() { sinkErr = c.Flush() }); got > 0 {
		t.Errorf("Flush allocs = %.0f, want 0", got)
	}
}
