package checkoutsplitter

import (
	"reflect"
	"strconv"
	"sync"
	"testing"
)

func feed(orders ...Order) <-chan Order {
	ch := make(chan Order, len(orders))
	for _, o := range orders {
		ch <- o
	}
	close(ch)
	return ch
}

// split consumes both lanes concurrently, as the contract requires.
func split(in <-chan Order) (expressIDs, standardIDs []string) {
	express, standard := SplitByPriority(in)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for o := range express {
			expressIDs = append(expressIDs, o.ID)
		}
	}()
	go func() {
		defer wg.Done()
		for o := range standard {
			standardIDs = append(standardIDs, o.ID)
		}
	}()
	wg.Wait()

	return expressIDs, standardIDs
}

func TestSplitByPriority(t *testing.T) {
	cases := []struct {
		name         string
		orders       []Order
		wantExpress  []string
		wantStandard []string
	}{
		{
			"mixed_stream",
			[]Order{{"o1", true}, {"o2", false}, {"o3", true}},
			[]string{"o1", "o3"},
			[]string{"o2"},
		},
		{"standard_only", []Order{{"o1", false}}, nil, []string{"o1"}},
		{"express_only", []Order{{"o1", true}, {"o2", true}}, []string{"o1", "o2"}, nil},
		{"empty_stream", nil, nil, nil},
		{
			"alternating",
			[]Order{{"a", true}, {"b", false}, {"c", true}, {"d", false}},
			[]string{"a", "c"},
			[]string{"b", "d"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotExpress, gotStandard := split(feed(tc.orders...))
			if !reflect.DeepEqual(gotExpress, tc.wantExpress) {
				t.Errorf("express = %v, want %v", gotExpress, tc.wantExpress)
			}
			if !reflect.DeepEqual(gotStandard, tc.wantStandard) {
				t.Errorf("standard = %v, want %v", gotStandard, tc.wantStandard)
			}
		})
	}
}

func TestBothLanesAreClosed(t *testing.T) {
	express, standard := SplitByPriority(feed(Order{"o1", true}))

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range express {
		}
	}()
	go func() {
		defer wg.Done()
		for range standard {
		}
	}()
	wg.Wait()

	if _, ok := <-express; ok {
		t.Error("express lane was not closed")
	}
	if _, ok := <-standard; ok {
		t.Error("standard lane was not closed")
	}
}

func TestLanesAreIndependentlyOrdered(t *testing.T) {
	var orders []Order
	for i := 0; i < 200; i++ {
		orders = append(orders, Order{ID: strconv.Itoa(i), Express: i%2 == 0})
	}

	gotExpress, gotStandard := split(feed(orders...))
	if len(gotExpress) != 100 || len(gotStandard) != 100 {
		t.Fatalf("lanes = %d express, %d standard, want 100 and 100", len(gotExpress), len(gotStandard))
	}
	for i, id := range gotExpress {
		if want := strconv.Itoa(i * 2); id != want {
			t.Fatalf("express[%d] = %q, want %q", i, id, want)
		}
	}
	for i, id := range gotStandard {
		if want := strconv.Itoa(i*2 + 1); id != want {
			t.Fatalf("standard[%d] = %q, want %q", i, id, want)
		}
	}
}

func TestStreamingInput(t *testing.T) {
	in := make(chan Order)
	go func() {
		in <- Order{"o1", true}
		in <- Order{"o2", false}
		close(in)
	}()

	gotExpress, gotStandard := split(in)
	if !reflect.DeepEqual(gotExpress, []string{"o1"}) || !reflect.DeepEqual(gotStandard, []string{"o2"}) {
		t.Errorf("lanes = %v / %v, want [o1] / [o2]", gotExpress, gotStandard)
	}
}
