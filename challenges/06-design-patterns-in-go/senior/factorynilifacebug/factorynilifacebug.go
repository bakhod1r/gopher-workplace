// Package factorynilifacebug — Gopher Workplace challenge.
package factorynilifacebug

import "errors"

// ErrUnknownKind is reported for a kind the factory does not build.
var ErrUnknownKind = errors.New("factorynilifacebug: unknown kind")

// Reporter is what the factory produces.
type Reporter interface {
	Report(event string) string
}

// LogReporter writes events to a prefix.
type LogReporter struct{ Prefix string }

// Report implements Reporter.
func (l *LogReporter) Report(event string) string { return l.Prefix + event }

// NullReporter discards events.
type NullReporter struct{}

// Report implements Reporter.
func (NullReporter) Report(string) string { return "" }

// New builds a Reporter for kind.
//
// "log" and "null" are supported. For any other kind New reports ErrUnknownKind
// and returns a Reporter that is nil in every sense — callers write
//
//	r, err := New(kind)
//	if r == nil { … }
//
// and that check must hold.
//
// Examples:
//
//	New("log")    => &LogReporter{Prefix: "log: "}, nil
//	New("null")   => NullReporter{}, nil
//	New("syslog") => nil, ErrUnknownKind
func New(kind string) (Reporter, error) {
	// CHANGE CODE BELOW THIS LINE
	var missing *LogReporter

	switch kind {
	case "log":
		return &LogReporter{Prefix: "log: "}, nil
	case "null":
		return NullReporter{}, nil
	default:
		return missing, ErrUnknownKind
	}
	// CHANGE CODE ABOVE THIS LINE
}

// ReportAll sends the event through every reporter that is present.
func ReportAll(reporters []Reporter, event string) []string {
	out := make([]string, 0, len(reporters))
	for _, r := range reporters {
		if r == nil {
			continue
		}
		out = append(out, r.Report(event))
	}
	return out
}
