// Package adapterfactorymix — Gopher Workplace challenge.
package adapterfactorymix

import (
	"errors"
	"io"
)

// ErrUnknownFormat is returned by NewEncoder for a format nobody registered.
var ErrUnknownFormat = errors.New("adapterfactorymix: unknown format")

// Sink is the type from the other team's package: it takes whole lines, one call
// at a time, and has never heard of io.Writer.
type Sink struct {
	Lines []string
}

// WriteLine appends one line to the sink.
func (s *Sink) WriteLine(line string) {
	s.Lines = append(s.Lines, line)
}

// Encoder turns rows into text. Which encoder a caller gets is decided at run
// time from a format name — a config value, a request header, a CLI flag — which
// is what the factory is for.
type Encoder interface {
	Encode(rows [][]string) string
}

// EncoderFunc adapts a plain function to Encoder.
type EncoderFunc func(rows [][]string) string

// Encode implements Encoder.
func (f EncoderFunc) Encode(rows [][]string) string { return f(rows) }

// NewEncoder returns the encoder for a format name:
//
//	"csv"  — fields joined with ",", rows joined with "\n"
//	"tsv"  — fields joined with "\t", rows joined with "\n"
//	"list" — one field per line, rows separated by a blank line
//
// An unknown name is ErrUnknownFormat, with a nil Encoder — a factory that
// returns a "default" for a name it does not recognise turns a typo in
// configuration into silently wrong output.
//
// Examples:
//
//	NewEncoder("csv")   => a csv encoder, nil
//	NewEncoder("yaml")  => nil, ErrUnknownFormat
func NewEncoder(format string) (Encoder, error) {
	// TODO(candidate): return the encoder for the format, or refuse the name.
	panic("not implemented")
}

// lineWriter adapts a *Sink to io.Writer. Bytes arrive in whatever chunks the
// caller happens to use, so it holds the tail of an unfinished line until the
// newline that ends it arrives.
type lineWriter struct {
	sink    *Sink
	pending []byte
}

// AsWriter adapts a *Sink to an io.WriteCloser, so anything that writes bytes
// can write to it.
//
// Close flushes a trailing line that has no newline after it — the last line of
// a file usually does not.
//
// Examples:
//
//	w := AsWriter(sink)
//	io.WriteString(w, "a\nb")
//	w.Close()
//	sink.Lines  => ["a", "b"]
func AsWriter(s *Sink) io.WriteCloser {
	return &lineWriter{sink: s}
}

// Write implements io.Writer.
//
// Every complete line in p — everything before a '\n' — is handed to the sink;
// what is left over waits for the next Write. It always reports len(p) written
// and a nil error: the caller's bytes were all accepted, even the ones still
// waiting for their newline.
//
// Examples:
//
//	w.Write([]byte("ab"))      // nothing reaches the sink yet
//	w.Write([]byte("cd\nef"))  // "abcd" reaches the sink, "ef" waits
func (w *lineWriter) Write(p []byte) (int, error) {
	// TODO(candidate): emit the complete lines, keep the tail.
	panic("not implemented")
}

// Close flushes any pending partial line and reports nil. Closing twice is safe
// and flushes nothing the second time.
//
// Examples:
//
//	w.Write([]byte("tail")); w.Close()  // sink gets "tail"
//	w.Close()                           // nothing more
func (w *lineWriter) Close() error {
	// TODO(candidate): flush what is pending, once.
	panic("not implemented")
}

// WriteRows encodes rows in the named format and writes them into the sink,
// closing the adapter so the last line is not left behind.
//
// An unknown format fails before anything is written — the sink must not be left
// holding half an export.
//
// Examples:
//
//	WriteRows(sink, "csv", [][]string{{"a", "b"}})  => nil, sink.Lines == ["a,b"]
//	WriteRows(sink, "yaml", rows)                   => ErrUnknownFormat, sink untouched
func WriteRows(s *Sink, format string, rows [][]string) error {
	// TODO(candidate): resolve the encoder first, then write through the adapter.
	panic("not implemented")
}
