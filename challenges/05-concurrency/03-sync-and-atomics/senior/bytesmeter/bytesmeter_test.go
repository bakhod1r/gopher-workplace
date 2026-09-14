package bytesmeter

import (
	"sync"
	"testing"
)

func TestMeterSequential(t *testing.T) {
	cases := []struct {
		name       string
		adds       []int64
		rollAfter  int // roll once this many adds have been applied
		wantRolled int64
		wantTotal  int64
	}{
		{"no_traffic", nil, 0, 0, 0},
		{"single_add", []int64{120}, 1, 120, 0},
		{"add_then_roll_then_add", []int64{50, 70}, 1, 50, 70},
		{"roll_twice_worth", []int64{10, 20, 30}, 3, 60, 0},
		{"roll_before_traffic", []int64{40}, 0, 0, 40},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMeter()
			for i, n := range tc.adds {
				if i == tc.rollAfter {
					m.Roll()
				}
				m.Add(n)
			}
			if tc.rollAfter >= len(tc.adds) {
				m.Roll()
			}
			if got := m.Rolled(); got != tc.wantRolled {
				t.Errorf("Rolled() = %d, want %d", got, tc.wantRolled)
			}
			if got := m.Total(); got != tc.wantTotal {
				t.Errorf("Total() = %d, want %d", got, tc.wantTotal)
			}
		})
	}
}

// TestRollDuringTraffic is the regression test: the billing ticker rolls the
// window while connections are still forwarding bytes. Nothing may be lost —
// every byte is either still in the window or already billed.
func TestRollDuringTraffic(t *testing.T) {
	const (
		conns   = 16
		perConn = 500
		rolls   = 200
	)
	m := NewMeter()

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(conns + 1)
	for i := 0; i < conns; i++ {
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < perConn; j++ {
				m.Add(1)
			}
		}()
	}
	go func() {
		defer wg.Done()
		<-start
		for j := 0; j < rolls; j++ {
			m.Roll()
		}
	}()
	close(start)
	wg.Wait()

	want := int64(conns * perConn)
	if got := m.Rolled() + m.Total(); got != want {
		t.Errorf("Rolled()+Total() = %d, want %d — %d bytes went unbilled", got, want, want-got)
	}
}
