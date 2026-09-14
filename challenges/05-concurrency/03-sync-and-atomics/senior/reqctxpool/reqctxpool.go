// Package reqctxpool — Gopher Workplace challenge.
package reqctxpool

import (
	"strings"
	"sync"
)

// Ctx is the per-request context the middleware chain passes around. It is
// pooled because the gateway builds one for every request.
type Ctx struct {
	Tenant string
	User   string
	Tags   []string
}

// Gateway handles requests using pooled contexts.
type Gateway struct {
	pool sync.Pool
}

// NewGateway returns a gateway with an empty context pool.
func NewGateway() *Gateway {
	return &Gateway{
		pool: sync.Pool{
			New: func() any { return new(Ctx) },
		},
	}
}

// Handle builds the audit line for one request. The context is borrowed from
// the pool and returned to it, so a line must never contain anything from the
// request that borrowed the context before.
//
// Examples:
//
//	g.Handle("acme", "ana", []string{"beta"})  => "acme/ana/beta"
//	g.Handle("acme", "", nil)                  => "acme//"
func (g *Gateway) Handle(tenant, user string, tags []string) string {
	c := g.pool.Get().(*Ctx)
	// CHANGE CODE BELOW THIS LINE
	c.Tenant = ""
	c.User = ""
	// CHANGE CODE ABOVE THIS LINE

	c.Tenant = tenant
	c.User = user
	c.Tags = append(c.Tags, tags...)

	line := c.Tenant + "/" + c.User + "/" + strings.Join(c.Tags, ",")
	g.pool.Put(c)
	return line
}
