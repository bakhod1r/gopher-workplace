// Package dnspropagation — Gopher Workplace challenge.
package dnspropagation

// CheckPropagation asks every resolver about every record — one goroutine per
// resolver, one nested goroutine per record — and reports whether the change
// has propagated everywhere. When it has not, the second return value lists the
// "resolver/record" pairs still serving stale data, sorted.
//
// Examples:
//
//	CheckPropagation([]string{"8.8.8.8"}, []string{"api"}, lookup)   => true, []
//	CheckPropagation([]string{"1.1.1.1"}, []string{"api"}, lookup)   => false, ["1.1.1.1/api"]
//	CheckPropagation(nil, []string{"api"}, lookup)                   => true, []
func CheckPropagation(resolvers, records []string, lookup func(resolver, record string) bool) (bool, []string) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
