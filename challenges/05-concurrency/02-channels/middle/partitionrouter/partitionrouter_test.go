package partitionrouter

import (
	"reflect"
	"sync"
	"testing"
)

func feed(events ...Event) <-chan Event {
	ch := make(chan Event, len(events))
	for _, e := range events {
		ch <- e
	}
	close(ch)
	return ch
}

// drainAll consumes every regional stream concurrently, which is how a router
// with unbuffered outputs is meant to be used.
func drainAll(routes map[string]<-chan Event) map[string][]string {
	var mu sync.Mutex
	got := make(map[string][]string)

	var wg sync.WaitGroup
	for region, ch := range routes {
		wg.Add(1)
		go func(region string, ch <-chan Event) {
			defer wg.Done()
			var ids []string
			for e := range ch {
				ids = append(ids, e.ID)
			}
			mu.Lock()
			got[region] = ids
			mu.Unlock()
		}(region, ch)
	}
	wg.Wait()
	return got
}

func TestRouteByRegion(t *testing.T) {
	cases := []struct {
		name    string
		events  []Event
		regions []string
		want    map[string][]string
	}{
		{
			"splits_by_region",
			[]Event{{"e1", "eu"}, {"e2", "us"}, {"e3", "eu"}},
			[]string{"eu", "us"},
			map[string][]string{"eu": {"e1", "e3"}, "us": {"e2"}},
		},
		{
			"unknown_region_dropped",
			[]Event{{"e1", "ap"}, {"e2", "eu"}},
			[]string{"eu"},
			map[string][]string{"eu": {"e2"}},
		},
		{
			"region_with_no_events",
			[]Event{{"e1", "eu"}},
			[]string{"eu", "us"},
			map[string][]string{"eu": {"e1"}, "us": nil},
		},
		{
			"empty_stream",
			nil,
			[]string{"eu"},
			map[string][]string{"eu": nil},
		},
		{
			"no_regions_drains_input",
			[]Event{{"e1", "eu"}},
			nil,
			map[string][]string{},
		},
		{
			"duplicate_region_names",
			[]Event{{"e1", "eu"}},
			[]string{"eu", "eu"},
			map[string][]string{"eu": {"e1"}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			routes := RouteByRegion(feed(tc.events...), tc.regions)
			got := drainAll(routes)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("routes = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEveryRouteIsClosed(t *testing.T) {
	routes := RouteByRegion(feed(Event{"e1", "eu"}), []string{"eu", "us"})
	drainAll(routes)
	for region, ch := range routes {
		if _, ok := <-ch; ok {
			t.Errorf("route %q was not closed", region)
		}
	}
}

func TestStreamingInput(t *testing.T) {
	in := make(chan Event)
	routes := RouteByRegion(in, []string{"eu", "us"})

	go func() {
		in <- Event{"e1", "eu"}
		in <- Event{"e2", "us"}
		in <- Event{"e3", "eu"}
		close(in)
	}()

	got := drainAll(routes)
	want := map[string][]string{"eu": {"e1", "e3"}, "us": {"e2"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("routes = %v, want %v", got, want)
	}
}
