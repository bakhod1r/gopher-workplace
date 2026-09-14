package cartlock

import (
	"errors"
	"sync"
	"testing"
)

func TestAdd(t *testing.T) {
	cases := []struct {
		name       string
		checkout   bool
		items      []Item
		wantErr    error
		wantCount  int
		wantUnits  int
		errAtIndex int
	}{
		{"single_item", false, []Item{{"sku-1", 2}}, nil, 1, 2, -1},
		{"several_items", false, []Item{{"a", 1}, {"b", 3}}, nil, 2, 4, -1},
		{"zero_quantity", false, []Item{{"a", 0}}, ErrBadQuantity, 0, 0, 0},
		{"negative_quantity", false, []Item{{"a", -2}}, ErrBadQuantity, 0, 0, 0},
		{"checked_out_cart", true, []Item{{"a", 1}}, ErrCheckedOut, 0, 0, 0},
		{"checked_out_bad_qty", true, []Item{{"a", 0}}, ErrBadQuantity, 0, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCart()
			if tc.checkout {
				c.Checkout()
			}
			for i, it := range tc.items {
				err := c.Add(it)
				if i == tc.errAtIndex {
					if !errors.Is(err, tc.wantErr) {
						t.Fatalf("Add(%v) err = %v, want %v", it, err, tc.wantErr)
					}
					continue
				}
				if err != nil {
					t.Fatalf("Add(%v) err = %v, want nil", it, err)
				}
			}
			if got := c.Count(); got != tc.wantCount {
				t.Errorf("Count() = %d, want %d", got, tc.wantCount)
			}
			if got := c.Units(); got != tc.wantUnits {
				t.Errorf("Units() = %d, want %d", got, tc.wantUnits)
			}
		})
	}
}

// TestAddAfterCheckoutIsSafe is the regression test: the app keeps trying to
// add lines after checkout has started, which is ordinary user behaviour.
func TestAddAfterCheckoutIsSafe(t *testing.T) {
	c := NewCart()
	if err := c.Add(Item{"sku-1", 1}); err != nil {
		t.Fatalf("Add err = %v, want nil", err)
	}
	c.Checkout()

	for i := 0; i < 5; i++ {
		if err := c.Add(Item{"sku-2", 1}); !errors.Is(err, ErrCheckedOut) {
			t.Fatalf("Add after checkout err = %v, want ErrCheckedOut", err)
		}
	}
	if got := c.Count(); got != 1 {
		t.Errorf("Count() = %d, want 1", got)
	}
}

// TestConcurrentShoppers runs both clients against one basket while checkout
// freezes it underneath them.
func TestConcurrentShoppers(t *testing.T) {
	const workers = 24
	c := NewCart()

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			if i == workers/2 {
				c.Checkout()
				return
			}
			if err := c.Add(Item{"sku", 1}); err != nil && !errors.Is(err, ErrCheckedOut) {
				t.Errorf("Add err = %v, want nil or ErrCheckedOut", err)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if got := c.Count(); got > workers-1 {
		t.Errorf("Count() = %d, want at most %d", got, workers-1)
	}
}
