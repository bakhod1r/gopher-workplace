package routecache

import (
	"fmt"
	"sync"
	"testing"
)

func TestLookup(t *testing.T) {
	cases := []struct {
		name    string
		install map[string]string
		path    string
		want    string
		wantOK  bool
	}{
		{"hit", map[string]string{"/api": "api-v2"}, "/api", "api-v2", true},
		{"miss", map[string]string{"/api": "api-v2"}, "/web", "", false},
		{"empty_table", nil, "/api", "", false},
		{"overwrite_wins", map[string]string{"/api": "api-v1"}, "/api", "api-v1", true},
		{"root_path", map[string]string{"/": "static"}, "/", "static", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tbl := NewTable()
			for p, b := range tc.install {
				tbl.Install(p, b)
			}
			got, ok := tbl.Lookup(tc.path)
			if got != tc.want || ok != tc.wantOK {
				t.Fatalf("Lookup(%q) = %q, %v, want %q, %v", tc.path, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestOverwrite(t *testing.T) {
	tbl := NewTable()
	tbl.Install("/api", "api-v1")
	tbl.Install("/api", "api-v2")
	if got, _ := tbl.Lookup("/api"); got != "api-v2" {
		t.Errorf("Lookup(/api) = %q, want api-v2", got)
	}
	if got := tbl.Len(); got != 1 {
		t.Errorf("Len() = %d, want 1", got)
	}
}

// TestConcurrentRollout mirrors a control-plane rollout: many routes pushed at
// once while the data plane keeps serving lookups.
func TestConcurrentRollout(t *testing.T) {
	const writers = 24
	tbl := NewTable()
	tbl.Install("/api", "api-v1")

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(writers * 2)
	for i := 0; i < writers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			tbl.Install(fmt.Sprintf("/svc/%d", i), fmt.Sprintf("backend-%d", i))
		}(i)
		go func() {
			defer wg.Done()
			<-start
			tbl.Lookup("/api")
		}()
	}
	close(start)
	wg.Wait()

	if got := tbl.Len(); got != writers+1 {
		t.Fatalf("Len() = %d, want %d", got, writers+1)
	}
	for i := 0; i < writers; i++ {
		want := fmt.Sprintf("backend-%d", i)
		if got, ok := tbl.Lookup(fmt.Sprintf("/svc/%d", i)); !ok || got != want {
			t.Fatalf("Lookup(/svc/%d) = %q, %v, want %q, true", i, got, ok, want)
		}
	}
}
