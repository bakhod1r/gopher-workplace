package idempotentretry

import (
	"errors"
	"sync"
	"testing"
)

// provider is a payment provider that applies at most one charge per key.
type provider struct {
	mu       sync.Mutex
	applied  map[string]int
	calls    int
	failNext int
	// dropAfterApply makes the provider apply the charge and *then* fail, which
	// is the ambiguous case a retry has to survive.
	dropAfterApply bool
}

func newProvider(failNext int, dropAfterApply bool) *provider {
	return &provider{applied: make(map[string]int), failNext: failNext, dropAfterApply: dropAfterApply}
}

func (p *provider) charge(key string, cents int) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.calls++

	if _, done := p.applied[key]; done {
		return nil // the provider recognises the repeat
	}

	if p.failNext > 0 {
		p.failNext--
		if p.dropAfterApply {
			p.applied[key] = cents
		}
		return ErrTransient
	}

	p.applied[key] = cents
	return nil
}

func (p *provider) charges() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.applied)
}

func (p *provider) total() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	sum := 0
	for _, c := range p.applied {
		sum += c
	}
	return sum
}

func TestSuccessfulChargeIsAppliedOnce(t *testing.T) {
	p := newProvider(0, false)

	if err := Do(2500, 3, p.charge); err != nil {
		t.Fatalf("Do() = %v, want nil", err)
	}
	if got := p.charges(); got != 1 {
		t.Fatalf("the provider applied %d charges, want 1", got)
	}
	if got := p.total(); got != 2500 {
		t.Fatalf("the customer was charged %d, want 2500", got)
	}
}

// TestRetryAfterAnAmbiguousFailureChargesOnce is the discriminator: the charge
// went through and the response did not.
func TestRetryAfterAnAmbiguousFailureChargesOnce(t *testing.T) {
	p := newProvider(1, true) // applied, then the connection dropped

	if err := Do(2500, 3, p.charge); err != nil {
		t.Fatalf("Do() = %v, want nil", err)
	}
	if got := p.charges(); got != 1 {
		t.Fatalf("the provider applied %d charges, want 1 — the retry presented a new "+
			"idempotency key and the customer was charged twice", got)
	}
	if got := p.total(); got != 2500 {
		t.Fatalf("the customer was charged %d in total, want 2500", got)
	}
}

// TestRetryAfterALostRequestStillCharges keeps retries useful: when nothing was
// applied, the retry must go through.
func TestRetryAfterALostRequestStillCharges(t *testing.T) {
	p := newProvider(2, false) // never applied

	if err := Do(700, 3, p.charge); err != nil {
		t.Fatalf("Do() = %v, want nil", err)
	}
	if got := p.charges(); got != 1 {
		t.Fatalf("the provider applied %d charges, want 1", got)
	}
	if got := p.total(); got != 700 {
		t.Fatalf("the customer was charged %d, want 700", got)
	}
	if p.calls != 3 {
		t.Fatalf("the provider saw %d calls, want 3", p.calls)
	}
}

// TestSeparateCallsUseSeparateKeys keeps distinct charges distinct.
func TestSeparateCallsUseSeparateKeys(t *testing.T) {
	p := newProvider(0, false)

	if err := Do(100, 2, p.charge); err != nil {
		t.Fatalf("Do() = %v, want nil", err)
	}
	if err := Do(100, 2, p.charge); err != nil {
		t.Fatalf("Do() = %v, want nil", err)
	}

	if got := p.charges(); got != 2 {
		t.Fatalf("the provider applied %d charges for two separate calls, want 2 — the "+
			"second charge was swallowed as a repeat of the first", got)
	}
	if got := p.total(); got != 200 {
		t.Fatalf("the customer was charged %d, want 200", got)
	}
}

// TestExhaustedAttemptsReportTheError keeps the failure path honest.
func TestExhaustedAttemptsReportTheError(t *testing.T) {
	p := newProvider(10, false)

	err := Do(100, 3, p.charge)
	if !errors.Is(err, ErrTransient) {
		t.Fatalf("Do() = %v, want ErrTransient", err)
	}
	if p.calls != 3 {
		t.Fatalf("the provider saw %d calls, want 3", p.calls)
	}
}
