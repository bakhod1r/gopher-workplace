// Package factoryreflectbug — Gopher Workplace challenge.
package factoryreflectbug

import (
	"errors"
	"reflect"
)

// ErrUnknownKind is reported for a kind the factory does not build.
var ErrUnknownKind = errors.New("factoryreflectbug: unknown kind")

// Event is what the factory produces.
type Event interface {
	Kind() string
}

// Click is a click event.
type Click struct {
	X, Y int
}

// Kind implements Event.
func (*Click) Kind() string { return "click" }

// Scroll is a scroll event.
type Scroll struct {
	Delta int
}

// Kind implements Event.
func (*Scroll) Kind() string { return "scroll" }

// KeyPress is a key event.
type KeyPress struct {
	Code int
}

// Kind implements Event.
func (*KeyPress) Kind() string { return "key" }

// ctors maps a kind to its constructor, held as a reflect.Value so plugins can
// register constructors of any signature.
var ctors = map[string]reflect.Value{
	"click":  reflect.ValueOf(func() Event { return &Click{} }),
	"scroll": reflect.ValueOf(func() Event { return &Scroll{} }),
	"key":    reflect.ValueOf(func() Event { return &KeyPress{} }),
}

// New builds a zero-valued Event of the given kind.
//
// New is called once per event on the ingest path — millions per minute — so it
// must be allocation-lean: one allocation for the product it returns, and nothing
// else. An unknown kind reports ErrUnknownKind.
//
// Examples:
//
//	New("click")  => &Click{}, nil
//	New("scroll") => &Scroll{}, nil
//	New("nope")   => nil, ErrUnknownKind
func New(kind string) (Event, error) {
	// CHANGE CODE BELOW THIS LINE
	ctor, ok := ctors[kind]
	if !ok {
		return nil, ErrUnknownKind
	}
	out := ctor.Call(nil)
	return out[0].Interface().(Event), nil
	// CHANGE CODE ABOVE THIS LINE
}
