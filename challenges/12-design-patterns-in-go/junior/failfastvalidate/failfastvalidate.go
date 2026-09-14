// Package failfastvalidate — Gopher Workplace challenge.
package failfastvalidate

import "errors"

// Config is the service configuration read at start-up.
type Config struct {
	Name     string
	Port     int
	Workers  int
	Endpoint string
}

// The validation failures Validate can report.
var (
	ErrMissingName = errors.New("name is required")
	ErrBadPort     = errors.New("port must be between 1 and 65535")
	ErrNoWorkers   = errors.New("workers must be at least 1")
	ErrBadEndpoint = errors.New("endpoint must start with https://")
)

// Validate checks the whole configuration up front and reports every problem it
// finds, not just the first one.
//
// The rules are:
//
//   - Name must not be empty            -> ErrMissingName
//   - Port must be in the range 1..65535 -> ErrBadPort
//   - Workers must be at least 1        -> ErrNoWorkers
//   - Endpoint must start with "https://" -> ErrBadEndpoint
//
// A valid configuration returns nil. An invalid one returns a single error that
// joins every rule that failed, in the field order above, so that
// errors.Is(err, ErrBadPort) reports whether that particular rule failed.
//
// Examples:
//
//	Validate(Config{"api", 8080, 4, "https://x"})     => nil
//	Validate(Config{"", 8080, 4, "https://x"})        => err, errors.Is(err, ErrMissingName)
//	Validate(Config{"", 0, 0, "http://x"})            => err matching all four sentinels
func Validate(c Config) error {
	// TODO(candidate): check every rule, collect the failures, join them.
	panic("not implemented")
}
