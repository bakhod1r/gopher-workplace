# Path Builder

## Intuition

The separator problem only exists because every caller decides for itself. Once the
builder owns the join, the segments can arrive in any shape — `"api"`, `"/api"`,
`"/api/"` are all the same input to it.

Storing raw and normalising in `Build` (rather than normalising in `Add`) keeps
`Add` trivial and `Build` the single source of truth for the format.

## Approach

1. `Add` appends to `p.segments` and returns `p`.
2. `Build` trims `/` from both ends of each segment.
3. Skip whatever is empty after trimming.
4. Join the survivors with `/` and prepend one `/`.

## Solution

```go
func NewPath() *Path { return &Path{} }

func (p *Path) Add(segments ...string) *Path {
	p.segments = append(p.segments, segments...)
	return p
}

func (p *Path) Build() string {
	parts := make([]string, 0, len(p.segments))
	for _, s := range p.segments {
		if s = strings.Trim(s, "/"); s != "" {
			parts = append(parts, s)
		}
	}
	return "/" + strings.Join(parts, "/")
}
```

## Walkthrough

`Add("/api/", "//v1//")` stores both strings untouched. `Build` trims them to
`"api"` and `"v1"`, joins to `"api/v1"`, and prepends `/`. For `Add("/", "//")`
both trim to `""`, the parts slice stays empty, `Join` returns `""`, and the
result is exactly `"/"` — the root case falls out of the same code path.

## Pitfalls

- `strings.TrimPrefix`/`TrimSuffix`, which strip one slash and leave `"//v1"` broken.
- Skipping the trim and relying on `path.Clean` — close, but `Clean("/api/")`
  keeps different edge behaviour than the spec here, and `Clean("")` returns `"."`.
- Appending `/` between segments manually, producing a trailing separator.
- Trimming in `Add`, which throws away the caller's input before `Build` can define
  the format, and makes the rule harder to change later.
- Returning `""` for an empty builder instead of `"/"`.
