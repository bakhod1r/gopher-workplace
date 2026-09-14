// Package optlogger — Gopher Workplace challenge.
package optlogger

// Level is a log severity. The zero value is LevelInfo.
type Level int

// Severities, ordered from least to most severe.
const (
	LevelInfo Level = iota
	LevelWarn
	LevelError
)

// String renders the level as it appears in a log line.
func (l Level) String() string {
	switch l {
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "INFO"
	}
}

// Logger formats log lines. Its zero value is a usable logger: minimum level
// LevelInfo and no prefix.
type Logger struct {
	Min    Level
	Prefix string
}

// Option customises a Logger during construction.
type Option func(*Logger)

// WithMin sets the minimum level a line must reach to be rendered.
func WithMin(min Level) Option {
	// TODO(candidate): return an Option that sets Min.
	panic("not implemented")
}

// WithPrefix sets the prefix rendered before the level.
func WithPrefix(prefix string) Option {
	// TODO(candidate): return an Option that sets Prefix.
	panic("not implemented")
}

// New builds a Logger from the zero value, then applies every option in order.
//
// Examples:
//
//	New()                    => Logger{LevelInfo, ""}
//	New(WithMin(LevelWarn))  => Logger{LevelWarn, ""}
//	New(WithPrefix("app"))   => Logger{LevelInfo, "app"}
func New(opts ...Option) Logger {
	// TODO(candidate): apply opts in order to a zero Logger.
	panic("not implemented")
}

// Log renders one line, or "" when level is below the logger's minimum.
//
// The line is "LEVEL: msg", or "[prefix] LEVEL: msg" when a prefix is set.
//
// Examples:
//
//	Logger{}.Log(LevelInfo, "up")                         => "INFO: up"
//	Logger{Min: LevelError}.Log(LevelWarn, "slow")        => ""
//	Logger{Prefix: "api"}.Log(LevelError, "boom")         => "[api] ERROR: boom"
func (l Logger) Log(level Level, msg string) string {
	// TODO(candidate): drop lines below l.Min, then format the rest.
	panic("not implemented")
}
