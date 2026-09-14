# Name the Observers in Config

## Intuition

Both patterns exist to keep a name from becoming a dependency.

The factory is a lookup that returns behaviour rather than data. Its one
interesting decision is the unknown name: returning an error instead of a default
is what makes a typo in a config file fail at startup, where somebody is reading
the output, instead of at 3am as a listener that was never attached.

The subject is a slice of an interface and a loop. Everything it does not know is
the point — not the kind, not the recorder, not whether a handler wrote anything.
That ignorance is what lets a fourth handler kind ship without editing `Notify`.

`SubscribeKind` is the seam between them, and the seam is where the ordering rule
lives: build first, attach second. A build that fails must leave the observer list
exactly as it found it.

## Approach

1. `NewHandler`: refuse a nil recorder up front, then `switch kind` returning
   `HandlerFunc` closures that capture `rec`. Each closure is a whole handler
   implementation; no named type per kind is needed.
2. `Count`: `len(s.handlers)`.
3. `Subscribe`: `h == nil` is `ErrNilHandler`; otherwise append and return nil.
4. `SubscribeKind`: `NewHandler`, return its error before touching the slice, then
   delegate to `Subscribe`.
5. `Notify`: range over the slice calling `Handle`, return `len(s.handlers)`.

## Solution

```go
func NewHandler(kind string, rec *Recorder) (Handler, error) {
	if rec == nil {
		return nil, ErrNilRecorder
	}

	switch kind {
	case "log":
		return HandlerFunc(func(e Event) {
			rec.Lines = append(rec.Lines, e.Kind+": "+e.Payload)
		}), nil
	case "upper":
		return HandlerFunc(func(e Event) {
			rec.Lines = append(rec.Lines, strings.ToUpper(e.Payload))
		}), nil
	case "count":
		return HandlerFunc(func(e Event) {
			rec.Count++
		}), nil
	default:
		return nil, ErrUnknownKind
	}
}

func (s *Subject) Count() int {
	return len(s.handlers)
}

func (s *Subject) Subscribe(h Handler) error {
	if h == nil {
		return ErrNilHandler
	}

	s.handlers = append(s.handlers, h)
	return nil
}

func (s *Subject) SubscribeKind(kind string, rec *Recorder) error {
	h, err := NewHandler(kind, rec)
	if err != nil {
		return err
	}

	return s.Subscribe(h)
}

func (s *Subject) Notify(e Event) int {
	for _, h := range s.handlers {
		h.Handle(e)
	}
	return len(s.handlers)
}
```

## Walkthrough

`TestSubjectDoesNotKnowTheKind` is the observer pattern stated as an assertion.
One observer came from the factory, one is a closure the test wrote itself, and
`Notify` treats them identically — same loop, same order, same count. Nothing in
`Subject` mentions `"log"`.

`TestSubscribeKindUnknownAttachesNothing` is the ordering rule. If the append came
first — or if the error were checked after `s.handlers = append(...)` — `Count()`
would report an observer that does not exist, and the nil `Handler` in that slot
would panic inside `Notify`, a call away from the mistake.

`TestFactoryCount` pins that `count` records nothing in `Lines`. A handler that
both counts *and* logs is a handler somebody configured twice by accident; each
kind does one thing.

`TestNotifyInSubscriptionOrder` relies on Go 1.22+ loop-variable semantics: each
iteration gets its own `name`, so the three closures capture three different
strings. Under the old semantics all three would have appended `"third"`.

## Pitfalls

- Returning a default handler for an unknown kind, so a misspelled config entry
  silently attaches the wrong listener.
- Appending in `SubscribeKind` before checking the factory's error — a nil
  `Handler` in the slice, and a panic on the next `Notify`.
- Checking `h == nil` *after* the append in `Subscribe`, which leaves the slice
  one element longer than `Count()` should report.
- Building the handler with a nil recorder and letting it panic on the first
  event instead of refusing at construction time.
- Returning the number of handlers that "did something" from `Notify`; the
  contract is how many were called, and a handler's effect is not the subject's
  business.
- Uppercasing `e.Kind` as well as `e.Payload` in the `upper` handler.
- Iterating the slice by index and mutating `s.handlers` inside `Handle` — not
  required here, but the reason production subjects copy the slice before the
  loop.
