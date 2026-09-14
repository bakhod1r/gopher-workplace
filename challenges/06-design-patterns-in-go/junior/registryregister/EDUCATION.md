# Plugin Registry

## Intuition

A registry is a map with a policy. The map gives lookup by name; the policy says
what happens on a duplicate, on a nil value, and on an empty name. Here the policy
is the simplest one that is still useful: last registration wins, junk is dropped.

The only piece of Go machinery that matters is that a nil map is readable but not
writable. So `Lookup` and `Len` can ignore the question entirely, and `Register`
creates the map the first time it is asked to store something.

## Approach

1. `Register` rejects an empty name or a nil plugin first.
2. If `r.plugins` is nil, allocate it.
3. Assign — the map handles replacement.
4. `Lookup` returns the comma-ok result of indexing the map.
5. `Len` returns `len(r.plugins)`, which is `0` for a nil map.

## Solution

```go
func (r *Registry) Register(name string, p *Plugin) {
	if name == "" || p == nil {
		return
	}
	if r.plugins == nil {
		r.plugins = make(map[string]*Plugin)
	}
	r.plugins[name] = p
}

func (r *Registry) Lookup(name string) (*Plugin, bool) {
	p, ok := r.plugins[name]
	return p, ok
}

func (r *Registry) Len() int { return len(r.plugins) }
```

## Walkthrough

`var r Registry` gives `plugins == nil`. The first `Register("gzip", …)` passes the
guards, sees the nil map, allocates one, and stores the pointer. `Register("gzip", …)`
again finds the key present and overwrites the value, so `Len` stays `1`.
`Lookup("brotli")` indexes a live map, misses, and returns the zero `*Plugin` — nil —
together with `false`, which is exactly the required miss result.

## Pitfalls

- Writing to the nil map without creating it: `assignment to entry in nil map` panics
  on the very first registration.
- Declaring the methods on a value receiver `(r Registry)` — the map created inside
  is stored in a copy and vanishes when the method returns.
- Creating the map in `Lookup` or `Len` too: harmless but pointless, and it turns two
  read-only methods into mutators.
- Returning `p != nil` instead of the comma-ok `ok`: a name registered with a valid
  plugin is indistinguishable from a miss if the value is ever nil.
- Guarding replacement with `if _, ok := r.plugins[name]; !ok` — that makes the *first*
  registration win, and the tests require the last one to.
- Sharing one package-level map between registries, so two `Registry` values see each
  other's entries.
