// Package adapterfuncsig — Gopher Workplace challenge.
package adapterfuncsig

import "errors"

// ErrNotFound is returned by a Store when the key is absent.
var ErrNotFound = errors.New("adapterfuncsig: not found")

// Handler is the interface the dispatcher accepts.
type Handler interface {
	Handle(req string) (string, error)
}

// HandlerFunc adapts a plain function to Handler, the way http.HandlerFunc adapts
// a function to http.Handler.
type HandlerFunc func(req string) (string, error)

// Handle implements Handler.
func (f HandlerFunc) Handle(req string) (string, error) {
	// TODO(candidate): call the function.
	panic("not implemented")
}

// Store is the legacy dependency: it takes a bucket and a key, and its error is
// the only signal that a key is missing.
type Store interface {
	Fetch(bucket, key string) (string, error)
}

// MapStore is a Store over an in-memory map keyed by "bucket/key".
type MapStore struct {
	Data map[string]string
}

// Fetch implements Store.
func (m MapStore) Fetch(bucket, key string) (string, error) {
	v, ok := m.Data[bucket+"/"+key]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

// BucketHandler adapts a Store to a Handler bound to one bucket: the request is
// the key, and the response is the stored value.
//
// A nil Store makes every request fail with ErrNotFound.
func BucketHandler(s Store, bucket string) Handler {
	// TODO(candidate): return a Handler that fetches from that bucket.
	panic("not implemented")
}

// Fallback adapts two Handlers into one: it tries primary, and on ErrNotFound
// falls back to secondary. Any other error is returned as-is, without trying
// secondary. A nil handler behaves as one that always reports ErrNotFound.
//
// Examples:
//
//	Fallback(missing, found).Handle("k") => the value from found
//	Fallback(found, other).Handle("k")   => the value from found
func Fallback(primary, secondary Handler) Handler {
	// TODO(candidate): return the composed Handler.
	panic("not implemented")
}
