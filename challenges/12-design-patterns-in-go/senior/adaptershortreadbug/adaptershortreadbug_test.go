package adaptershortreadbug

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func TestFullReads(t *testing.T) {
	sink := &SliceSink{}
	p := &Pump{R: strings.NewReader("aabbcc"), S: sink, RecordSize: 2}

	n, err := p.Run()
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if n != 3 {
		t.Errorf("n = %d, want 3", n)
	}
	if !slices.Equal(sink.Records, []string{"aa", "bb", "cc"}) {
		t.Errorf("records = %v, want [aa bb cc]", sink.Records)
	}
}

func TestShortReadsStillFormWholeRecords(t *testing.T) {
	sink := &SliceSink{}
	// OneByteReader hands over a single byte per Read — a legal reader.
	p := &Pump{R: iotest.OneByteReader(strings.NewReader("aabbcc")), S: sink, RecordSize: 2}

	n, err := p.Run()
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if n != 3 {
		t.Errorf("n = %d, want 3: a short read is not a missing record", n)
	}
	if !slices.Equal(sink.Records, []string{"aa", "bb", "cc"}) {
		t.Errorf("records = %v, want [aa bb cc]", sink.Records)
	}
}

func TestHalfReadsAcrossRecordBoundaries(t *testing.T) {
	sink := &SliceSink{}
	p := &Pump{R: iotest.HalfReader(strings.NewReader("abcdefgh")), S: sink, RecordSize: 4}

	n, err := p.Run()
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if n != 2 {
		t.Errorf("n = %d, want 2", n)
	}
	if !slices.Equal(sink.Records, []string{"abcd", "efgh"}) {
		t.Errorf("records = %v, want [abcd efgh]", sink.Records)
	}
}

func TestTrailingPartialRecordIsDropped(t *testing.T) {
	sink := &SliceSink{}
	p := &Pump{R: strings.NewReader("aabbc"), S: sink, RecordSize: 2}

	n, err := p.Run()
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if n != 2 {
		t.Errorf("n = %d, want 2", n)
	}
	if !slices.Equal(sink.Records, []string{"aa", "bb"}) {
		t.Errorf("records = %v, want [aa bb]: the partial tail must not be handed over", sink.Records)
	}
}

func TestEmptyReader(t *testing.T) {
	sink := &SliceSink{}
	n, err := (&Pump{R: strings.NewReader(""), S: sink, RecordSize: 4}).Run()
	if n != 0 || err != nil {
		t.Errorf("Run = %d, %v, want 0, nil", n, err)
	}
	if len(sink.Records) != 0 {
		t.Errorf("records = %v, want none", sink.Records)
	}
}

func TestReadErrorIsReported(t *testing.T) {
	boom := errors.New("boom")
	sink := &SliceSink{}
	r := io.MultiReader(strings.NewReader("aabb"), iotest.ErrReader(boom))

	n, err := (&Pump{R: r, S: sink, RecordSize: 2}).Run()
	if !errors.Is(err, boom) {
		t.Errorf("error = %v, want boom", err)
	}
	if n != 2 {
		t.Errorf("n = %d, want 2 (the records that made it)", n)
	}
}

func TestSinkErrorStopsTheRun(t *testing.T) {
	boom := errors.New("sink full")
	sink := failSink{err: boom}
	n, err := (&Pump{R: strings.NewReader("aabb"), S: sink, RecordSize: 2}).Run()
	if !errors.Is(err, boom) {
		t.Errorf("error = %v, want the sink's error", err)
	}
	if n != 0 {
		t.Errorf("n = %d, want 0", n)
	}
}

func TestRecordSizeZero(t *testing.T) {
	sink := &SliceSink{}
	if n, err := (&Pump{R: strings.NewReader("abc"), S: sink, RecordSize: 0}).Run(); n != 0 || err != nil {
		t.Errorf("Run = %d, %v, want 0, nil", n, err)
	}
}

type failSink struct{ err error }

func (f failSink) Put([]byte) error { return f.err }
