// Package adaptershortreadbug — Gopher Workplace challenge.
package adaptershortreadbug

import "io"

// Sink is the legacy consumer: it takes whole records, never partial ones.
type Sink interface {
	Put(record []byte) error
}

// SliceSink collects records.
type SliceSink struct {
	Records []string
}

// Put implements Sink.
func (s *SliceSink) Put(record []byte) error {
	s.Records = append(s.Records, string(record))
	return nil
}

// Pump adapts an io.Reader to a Sink: it reads fixed-size records from the reader
// and hands each complete record to the sink.
type Pump struct {
	R          io.Reader
	S          Sink
	RecordSize int
}

// Run reads records until the reader is exhausted.
//
// A reader may return fewer bytes than asked for without an error, so a record is
// only complete once RecordSize bytes have arrived. Run returns the number of
// complete records handed to the sink. A trailing partial record at end of stream
// is discarded — and never handed over half-filled. io.EOF ends the run without
// being reported as an error.
//
// Examples:
//
//	Pump{R: strings.NewReader("aabbcc"), S: sink, RecordSize: 2}.Run()
//	  => 3, nil; sink holds "aa", "bb", "cc"
func (p *Pump) Run() (int, error) {
	if p.RecordSize <= 0 {
		return 0, nil
	}
	buf := make([]byte, p.RecordSize)
	count := 0
	for {
		// CHANGE CODE BELOW THIS LINE
		n, err := p.R.Read(buf)
		if n == p.RecordSize {
			if perr := p.S.Put(buf); perr != nil {
				return count, perr
			}
			count++
		}
		// CHANGE CODE ABOVE THIS LINE
		if err == io.EOF {
			return count, nil
		}
		if err != nil {
			return count, err
		}
	}
}
