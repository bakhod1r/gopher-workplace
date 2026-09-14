// Package failfastrequired — Gopher Workplace challenge.
package failfastrequired

// Job is an accepted unit of work.
type Job struct {
	ID       string
	Queue    string
	Attempts int
	Priority int
}

// MissingFieldError reports a required field that was left at its zero value.
type MissingFieldError struct {
	Field string
}

// Error implements error.
func (e *MissingFieldError) Error() string {
	// TODO(candidate): return `missing required field "<name>"`.
	panic("not implemented")
}

// Default values used for the optional fields when they are left at zero.
const (
	DefaultAttempts = 3
	DefaultPriority = 5
)

// NewJob builds a Job, refusing any required field that was left at its zero
// value. ID and Queue are required: an empty string is a missing field, not an
// empty one. Attempts and Priority are optional — zero means "unset", so it is
// replaced by the default; any other value, including a negative one, is kept as
// the caller wrote it.
//
// Required fields are checked in declaration order (ID, then Queue) and the first
// one missing is reported as a *MissingFieldError naming that field. No Job is
// returned when a field is missing.
//
// Examples:
//
//	NewJob("j1", "email", 0, 0)   => &Job{"j1", "email", 3, 5}, nil
//	NewJob("j1", "email", 1, -2)  => &Job{"j1", "email", 1, -2}, nil
//	NewJob("", "email", 1, 1)     => nil, &MissingFieldError{Field: "ID"}
func NewJob(id, queue string, attempts, priority int) (*Job, error) {
	// TODO(candidate): reject the missing required fields, then fill the defaults.
	panic("not implemented")
}
