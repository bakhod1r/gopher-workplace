// Package facadeseqbug — Gopher Workplace challenge.
package facadeseqbug

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Fetcher is one independent backend the dashboard reads from.
type Fetcher interface {
	// Name identifies the backend in the result map and in error messages.
	Name() string
	// Fetch reads this backend's panel. It does not depend on any other Fetcher.
	Fetch(ctx context.Context) (string, error)
}

// FetcherFunc adapts a name and a function to Fetcher.
type FetcherFunc struct {
	N string
	F func(ctx context.Context) (string, error)
}

// Name implements Fetcher.
func (f FetcherFunc) Name() string { return f.N }

// Fetch implements Fetcher.
func (f FetcherFunc) Fetch(ctx context.Context) (string, error) { return f.F(ctx) }

// Dashboard is the facade over the backends that make up one page render.
type Dashboard struct {
	fetchers []Fetcher
}

// NewDashboard builds a Dashboard over the given independent backends.
func NewDashboard(fetchers ...Fetcher) *Dashboard {
	return &Dashboard{fetchers: fetchers}
}

// Collect renders the whole dashboard in a single call.
//
// The backends are independent of one another, so the page costs as long as the
// slowest one, not as long as all of them added up.
//
// Every backend is asked, even when an earlier one failed: the map holds a panel
// for each backend that answered, and the returned error joins the failures in
// fetcher order, each wrapped as "facadeseqbug: <name>: <error>" with the cause
// still reachable through errors.Is.
//
// Collect returns a nil error only when every backend succeeded.
//
// Examples:
//
//	NewDashboard(orders, traffic).Collect(ctx)  => {"orders": …, "traffic": …}, nil
//	traffic fails                               => {"orders": …}, error naming traffic
func (d *Dashboard) Collect(ctx context.Context) (map[string]string, error) {
	panels := make([]string, len(d.fetchers))
	errs := make([]error, len(d.fetchers))

	// CHANGE CODE BELOW THIS LINE
	var wg sync.WaitGroup
	for i, f := range d.fetchers {
		wg.Add(1)
		func() {
			defer wg.Done()
			panel, err := f.Fetch(ctx)
			if err != nil {
				errs[i] = fmt.Errorf("facadeseqbug: %s: %w", f.Name(), err)
				return
			}
			panels[i] = panel
		}()
	}
	wg.Wait()
	// CHANGE CODE ABOVE THIS LINE

	out := make(map[string]string, len(d.fetchers))
	for i, f := range d.fetchers {
		if errs[i] == nil {
			out[f.Name()] = panels[i]
		}
	}
	return out, errors.Join(errs...)
}
