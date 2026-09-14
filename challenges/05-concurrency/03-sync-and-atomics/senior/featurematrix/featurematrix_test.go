package featurematrix

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
)

func TestMatrix(t *testing.T) {
	cases := []struct {
		name      string
		enabled   []string
		records   []string
		flag      string
		wantOn    bool
		wantCount int
	}{
		{"enabled_flag", []string{"new-ui"}, nil, "new-ui", true, 0},
		{"disabled_flag", []string{"new-ui"}, nil, "old-ui", false, 0},
		{"one_exposure", []string{"new-ui"}, []string{"new-ui"}, "new-ui", true, 1},
		{"repeated_exposures", []string{"new-ui"}, []string{"new-ui", "new-ui", "new-ui"}, "new-ui", true, 3},
		{"exposure_of_disabled_flag", nil, []string{"beta"}, "beta", false, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMatrix(tc.enabled)
			for _, f := range tc.records {
				m.Record(f)
			}
			if got := m.Enabled(tc.flag); got != tc.wantOn {
				t.Errorf("Enabled(%q) = %v, want %v", tc.flag, got, tc.wantOn)
			}
			if got := m.Exposures(tc.flag); got != tc.wantCount {
				t.Errorf("Exposures(%q) = %d, want %d", tc.flag, got, tc.wantCount)
			}
		})
	}
}

func TestFlags(t *testing.T) {
	m := NewMatrix(nil)
	for _, f := range []string{"z", "a", "z", "m"} {
		m.Record(f)
	}
	want := []string{"a", "m", "z"}
	if got := m.Flags(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Flags() = %v, want %v", got, want)
	}
}

// TestConcurrentExposures is the regression test: every request goroutine
// records exposures while the request path keeps reading the flag states.
func TestConcurrentExposures(t *testing.T) {
	const (
		workers = 24
		perWork = 200
		flags   = 4
	)
	m := NewMatrix([]string{"f-0", "f-1"})

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers * 2)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			for j := 0; j < perWork; j++ {
				m.Record(fmt.Sprintf("f-%d", j%flags))
			}
		}(i)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < perWork; j++ {
				m.Enabled("f-0")
			}
		}()
	}
	close(start)
	wg.Wait()

	want := workers * perWork / flags
	for i := 0; i < flags; i++ {
		flag := fmt.Sprintf("f-%d", i)
		if got := m.Exposures(flag); got != want {
			t.Errorf("Exposures(%q) = %d, want %d", flag, got, want)
		}
	}
}
