package reqctxpool

import (
	"fmt"
	"sync"
	"testing"
)

func TestHandle(t *testing.T) {
	cases := []struct {
		name   string
		tenant string
		user   string
		tags   []string
		want   string
	}{
		{"full_context", "acme", "ana", []string{"beta"}, "acme/ana/beta"},
		{"two_tags", "acme", "ana", []string{"beta", "eu"}, "acme/ana/beta,eu"},
		{"no_tags", "acme", "ana", nil, "acme/ana/"},
		{"anonymous_user", "acme", "", nil, "acme//"},
		{"empty_tenant", "", "ana", []string{"x"}, "/ana/x"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGateway()
			if got := g.Handle(tc.tenant, tc.user, tc.tags); got != tc.want {
				t.Fatalf("Handle() = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestPooledContextIsClean is the regression test: a recycled context must not
// leak the previous request's tags into the next audit line.
func TestPooledContextIsClean(t *testing.T) {
	g := NewGateway()
	for i := 0; i < 200; i++ {
		tag := fmt.Sprintf("t%d", i)
		want := fmt.Sprintf("acme/ana/%s", tag)
		if got := g.Handle("acme", "ana", []string{tag}); got != want {
			t.Fatalf("request %d = %q, want %q (pooled context carried earlier state)", i, got, want)
		}
	}
}

// TestUntaggedRequestAfterTagged pins the worst case: an untagged request must
// not inherit the tags of the request before it.
func TestUntaggedRequestAfterTagged(t *testing.T) {
	g := NewGateway()
	if got, want := g.Handle("acme", "ana", []string{"beta", "eu"}), "acme/ana/beta,eu"; got != want {
		t.Fatalf("Handle() = %q, want %q", got, want)
	}
	if got, want := g.Handle("globex", "bo", nil), "globex/bo/"; got != want {
		t.Fatalf("Handle() = %q, want %q (tags leaked from the previous request)", got, want)
	}
}

// TestConcurrentRequests keeps the pool churning across goroutines.
func TestConcurrentRequests(t *testing.T) {
	const workers = 16
	g := NewGateway()

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			for j := 0; j < 50; j++ {
				tag := fmt.Sprintf("w%d-%d", i, j)
				want := fmt.Sprintf("acme/ana/%s", tag)
				if got := g.Handle("acme", "ana", []string{tag}); got != want {
					t.Errorf("Handle() = %q, want %q", got, want)
					return
				}
			}
		}(i)
	}
	close(start)
	wg.Wait()
}
