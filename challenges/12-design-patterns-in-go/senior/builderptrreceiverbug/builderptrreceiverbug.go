// Package builderptrreceiverbug — Gopher Workplace challenge.
package builderptrreceiverbug

import "strings"

// Request is the built product.
type Request struct {
	Method  string
	URL     string
	Headers []string
	Body    string
}

// Builder accumulates a Request across chained calls.
type Builder struct {
	method  string
	url     string
	headers []string
	body    string
}

// NewBuilder returns a builder for a GET request.
func NewBuilder(url string) *Builder {
	return &Builder{method: "GET", url: url}
}

// Method sets the HTTP method, upper-cased.
func (b *Builder) Method(m string) *Builder {
	b.method = strings.ToUpper(m)
	return b
}

// Header adds one "Key: Value" header.
func (b *Builder) Header(key, value string) *Builder {
	b.headers = append(b.headers, key+": "+value)
	return b
}

// Body sets the request body.
//
// CHANGE CODE BELOW THIS LINE
func (b Builder) Body(s string) *Builder {
	b.body = s
	return &b
}

// CHANGE CODE ABOVE THIS LINE

// Query appends a query string to the URL.
func (b *Builder) Query(raw string) *Builder {
	if raw == "" {
		return b
	}
	sep := "?"
	if strings.Contains(b.url, "?") {
		sep = "&"
	}
	b.url += sep + raw
	return b
}

// Build renders the accumulated request. The returned Request owns its slice.
//
// Examples:
//
//	NewBuilder("/x").Build()                       => Request{"GET", "/x", nil, ""}
//	NewBuilder("/x").Method("post").Build()        => Request{"POST", "/x", nil, ""}
//	NewBuilder("/x").Body("hi").Build()            => Request{"GET", "/x", nil, "hi"}
func (b *Builder) Build() Request {
	return Request{
		Method:  b.method,
		URL:     b.url,
		Headers: append([]string(nil), b.headers...),
		Body:    b.body,
	}
}
