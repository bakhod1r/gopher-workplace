package certrotator

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
)

// minter builds an issue func that records how many certificates it minted.
func minter(calls *atomic.Int64) func(int64) Cert {
	return func(serial int64) Cert {
		calls.Add(1)
		return Cert{Serial: serial, PEM: "cert-" + strconv.FormatInt(serial, 10)}
	}
}

func TestRotatorLazyFirstIssue(t *testing.T) {
	var calls atomic.Int64
	r := NewRotator(minter(&calls))

	if got := calls.Load(); got != 0 {
		t.Errorf("issue ran %d times before any use, want 0", got)
	}
	if got := r.Issued(); got != 0 {
		t.Errorf("Issued() = %d, want 0", got)
	}
	if got := r.Serial(); got != 0 {
		t.Errorf("Serial() before first use = %d, want 0", got)
	}

	c := r.Current()
	if c.Serial != 1 || c.PEM != "cert-1" {
		t.Errorf("Current() = %+v, want serial 1", c)
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("issue ran %d times, want 1", got)
	}
	if got := r.Rotations(); got != 0 {
		t.Errorf("Rotations() = %d, want 0 — the first issue is not a rotation", got)
	}
}

func TestRotatorSequence(t *testing.T) {
	cases := []struct {
		name          string
		rotations     int
		wantSerial    int64
		wantIssued    int64
		wantRotations int64
	}{
		{"no_rotation", 0, 1, 1, 0},
		{"one_rotation", 1, 2, 2, 1},
		{"two_rotations", 2, 3, 3, 2},
		{"five_rotations", 5, 6, 6, 5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int64
			r := NewRotator(minter(&calls))
			r.Current()
			for i := 0; i < tc.rotations; i++ {
				got := r.Rotate()
				if got.Serial != int64(i+2) {
					t.Errorf("Rotate() #%d serial = %d, want %d", i, got.Serial, i+2)
				}
			}
			if got := r.Current(); got.Serial != tc.wantSerial {
				t.Errorf("Current().Serial = %d, want %d", got.Serial, tc.wantSerial)
			}
			if got := r.Serial(); got != tc.wantSerial {
				t.Errorf("Serial() = %d, want %d", got, tc.wantSerial)
			}
			if got := r.Issued(); got != tc.wantIssued {
				t.Errorf("Issued() = %d, want %d", got, tc.wantIssued)
			}
			if got := calls.Load(); got != tc.wantIssued {
				t.Errorf("issue ran %d times, want %d", got, tc.wantIssued)
			}
			if got := r.Rotations(); got != tc.wantRotations {
				t.Errorf("Rotations() = %d, want %d", got, tc.wantRotations)
			}
		})
	}
}

func TestRotatorRotateWithoutCurrent(t *testing.T) {
	var calls atomic.Int64
	r := NewRotator(minter(&calls))

	// Rotating before anybody read the certificate must still leave exactly
	// one lazily-minted first certificate behind it.
	c := r.Rotate()
	if c.Serial != 2 {
		t.Errorf("Rotate() serial = %d, want 2", c.Serial)
	}
	if got := r.Issued(); got != 2 {
		t.Errorf("Issued() = %d, want 2", got)
	}
	if got := r.Current().Serial; got != 2 {
		t.Errorf("Current().Serial = %d, want 2", got)
	}
}

// TestRotatorFirstIssueIsExactlyOnce races many handshakes against a cold
// rotator: the expensive issue call must happen exactly once.
func TestRotatorFirstIssueIsExactlyOnce(t *testing.T) {
	const workers = 64
	var calls atomic.Int64
	r := NewRotator(minter(&calls))

	start := make(chan struct{})
	got := make([]Cert, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			got[i] = r.Current()
		}(i)
	}
	close(start)
	wg.Wait()

	if n := calls.Load(); n != 1 {
		t.Errorf("issue ran %d times, want exactly 1", n)
	}
	for i, c := range got {
		if c.Serial != 1 || c.PEM != "cert-1" {
			t.Errorf("worker %d saw %+v, want serial 1", i, c)
		}
	}
	if n := r.Issued(); n != 1 {
		t.Errorf("Issued() = %d, want 1", n)
	}
}

// TestRotatorConcurrentRotations checks serials are never reused or skipped
// when renewals overlap, and that every published certificate is coherent.
func TestRotatorConcurrentRotations(t *testing.T) {
	const workers, perWorker = 8, 15
	var calls atomic.Int64
	r := NewRotator(minter(&calls))
	r.Current()

	var mu sync.Mutex
	seen := make(map[int64]bool)

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				c := r.Rotate()
				if c.PEM != "cert-"+strconv.FormatInt(c.Serial, 10) {
					t.Errorf("incoherent certificate %+v", c)
					return
				}
				mu.Lock()
				if seen[c.Serial] {
					t.Errorf("serial %d was issued twice", c.Serial)
				}
				seen[c.Serial] = true
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()

	total := int64(workers*perWorker) + 1
	if got := r.Issued(); got != total {
		t.Errorf("Issued() = %d, want %d", got, total)
	}
	if got := r.Rotations(); got != int64(workers*perWorker) {
		t.Errorf("Rotations() = %d, want %d", got, workers*perWorker)
	}
	if got := calls.Load(); got != total {
		t.Errorf("issue ran %d times, want %d", got, total)
	}
	if len(seen) != workers*perWorker {
		t.Errorf("%d distinct serials rotated, want %d", len(seen), workers*perWorker)
	}
	// Serials must be contiguous: 2..total.
	for s := int64(2); s <= total; s++ {
		if !seen[s] {
			t.Errorf("serial %d was skipped", s)
		}
	}
}

// TestRotatorHandshakesDuringRotation runs the hot read path against renewals.
func TestRotatorHandshakesDuringRotation(t *testing.T) {
	const readers, rotations = 32, 40
	var calls atomic.Int64
	r := NewRotator(minter(&calls))

	start := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(readers)
	for c := 0; c < readers; c++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 100; i++ {
				cert := r.Current()
				if cert.Serial < 1 {
					t.Errorf("Current() = %+v, want a minted certificate", cert)
					return
				}
				if cert.PEM != "cert-"+strconv.FormatInt(cert.Serial, 10) {
					t.Errorf("torn certificate %+v", cert)
					return
				}
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < rotations; i++ {
			r.Rotate()
		}
	}()

	close(start)
	wg.Wait()

	if got := r.Rotations(); got != rotations {
		t.Errorf("Rotations() = %d, want %d", got, rotations)
	}
	if got := r.Serial(); got != r.Issued() {
		t.Errorf("Serial() = %d but Issued() = %d — the newest certificate is not in force", got, r.Issued())
	}
}
