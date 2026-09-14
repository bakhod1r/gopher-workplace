# Logger Options

## Intuition

Two constructors compete in most Go APIs: `New(...)` and the zero value. When the
defaults *are* the zero value, they stop competing — `New` becomes a thin option
runner, and code that never calls it still gets a working logger.

That is why `LevelInfo` is `iota`'s zero: a `Logger{}` filters nothing and prints
`INFO`, which is exactly what an unconfigured caller wants.

## Approach

1. Each `With…` returns a closure writing one field.
2. `New` declares `var l Logger`, applies the options, and returns it by value.
3. `Log` compares `level < l.Min` first and returns `""` early.
4. Format with the prefix only when it is non-empty.

## Solution

```go
func WithMin(min Level) Option       { return func(l *Logger) { l.Min = min } }
func WithPrefix(prefix string) Option { return func(l *Logger) { l.Prefix = prefix } }

func New(opts ...Option) Logger {
	var l Logger
	for _, opt := range opts {
		opt(&l)
	}
	return l
}

func (l Logger) Log(level Level, msg string) string {
	if level < l.Min {
		return ""
	}
	if l.Prefix == "" {
		return level.String() + ": " + msg
	}
	return "[" + l.Prefix + "] " + level.String() + ": " + msg
}
```

## Walkthrough

`New(WithMin(LevelWarn)).Log(LevelInfo, "chatty")`: the option sets `Min` to
`LevelWarn` (1), the call passes `LevelInfo` (0), `0 < 1` holds, so the line is
dropped before any formatting happens.

## Pitfalls

- Giving `New` explicit defaults that differ from the zero value, so `New()` and
  `Logger{}` behave differently.
- Using `level <= l.Min`, which silently drops lines at exactly the minimum.
- Emitting `"[] INFO: up"` when the prefix is empty.
- Making `Log` a pointer method, which breaks `Logger{}.Log(...)` on a non-addressable value.
- Ordering the constants with `LevelDebug` first, which makes the zero value the
  chattiest possible logger.
