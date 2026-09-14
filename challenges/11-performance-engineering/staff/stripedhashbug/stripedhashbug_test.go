package stripedhashbug

import (
	"strconv"
	"sync"
	"testing"
)

func TestAddAndGet(t *testing.T) {
	s := New(8)
	s.Add("main;work", 3)
	s.Add("main;work", 4)
	if got := s.Get("main;work"); got != 7 {
		t.Errorf("Get = %d, want 7", got)
	}
}

func TestGetMissingKey(t *testing.T) {
	s := New(8)
	if got := s.Get("absent"); got != 0 {
		t.Errorf("Get = %d, want 0", got)
	}
}

func TestEmptyMapHasNoKeys(t *testing.T) {
	s := New(4)
	if s.Len() != 0 {
		t.Errorf("Len = %d, want 0", s.Len())
	}
}

func TestKeyAlwaysLandsInTheSameStripe(t *testing.T) {
	s := New(16)
	for i := 0; i < 100; i++ {
		if s.stripe("main;work;alloc") != s.stripe("main;work;alloc") {
			t.Fatal("stripe is not stable for one key")
		}
	}
}

func TestKeysSpreadOverEveryStripe(t *testing.T) {
	const stripes, n = 8, 4096
	s := New(stripes)
	for i := 0; i < n; i++ {
		s.Add("key"+strconv.Itoa(i), 1)
	}
	if s.Len() != n {
		t.Fatalf("Len = %d, want %d", s.Len(), n)
	}
	limit := 2 * n / stripes
	for i := 0; i < stripes; i++ {
		got := s.StripeLen(i)
		if got == 0 {
			t.Errorf("stripe %d is empty — the keys must spread over every shard", i)
		}
		if got > limit {
			t.Errorf("stripe %d holds %d of %d keys, want at most %d — sharding gives no concurrency if the keys pile up on a few shards", i, got, n, limit)
		}
	}
}

func TestConcurrentWritersAreSafe(t *testing.T) {
	const writers, per = 8, 2000
	s := New(16)
	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < per; i++ {
				s.Add("w"+strconv.Itoa(w)+"k"+strconv.Itoa(i), 1)
			}
		}(w)
	}
	wg.Wait()
	if s.Len() != writers*per {
		t.Errorf("Len = %d, want %d", s.Len(), writers*per)
	}
}
