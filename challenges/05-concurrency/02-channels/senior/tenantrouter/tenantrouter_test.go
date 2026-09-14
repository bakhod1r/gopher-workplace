package tenantrouter

import (
	"reflect"
	"testing"
)

// route runs RouteEvents over the named tenants and reports a panic as a
// failure instead of tearing the binary down.
func route(t *testing.T, events []Event, tenants ...string) map[string][]string {
	t.Helper()

	routes := make(map[string]chan string, len(tenants))
	for _, tenant := range tenants {
		routes[tenant] = make(chan string, len(events)+1)
	}
	// Keep our own handles: RouteEvents may remove entries from the map.
	handles := make(map[string]chan string, len(routes))
	for tenant, ch := range routes {
		handles[tenant] = ch
	}

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("RouteEvents panicked: %v", r)
			}
		}()
		RouteEvents(events, routes)
	}()

	got := make(map[string][]string, len(handles))
	for tenant, ch := range handles {
		var payloads []string
		for p := range ch {
			payloads = append(payloads, p)
		}
		got[tenant] = payloads
	}
	return got
}

func TestRouteEvents(t *testing.T) {
	cases := []struct {
		name    string
		events  []Event
		tenants []string
		want    map[string][]string
	}{
		{
			"final_then_more",
			[]Event{{"a", "p1", false}, {"a", "p2", true}, {"a", "p3", false}},
			[]string{"a"},
			map[string][]string{"a": {"p1", "p2"}},
		},
		{
			"no_final_event",
			[]Event{{"a", "p1", false}},
			[]string{"a"},
			map[string][]string{"a": {"p1"}},
		},
		{
			"two_tenants",
			[]Event{{"a", "p1", false}, {"b", "q1", true}, {"b", "q2", false}, {"a", "p2", false}},
			[]string{"a", "b"},
			map[string][]string{"a": {"p1", "p2"}, "b": {"q1"}},
		},
		{
			"unknown_tenant_dropped",
			[]Event{{"c", "x", false}, {"a", "p1", false}},
			[]string{"a"},
			map[string][]string{"a": {"p1"}},
		},
		{
			"no_events",
			nil,
			[]string{"a", "b"},
			map[string][]string{"a": nil, "b": nil},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := route(t, tc.events, tc.tenants...)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("routes = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEveryRouteEndsClosed(t *testing.T) {
	routes := map[string]chan string{
		"a": make(chan string, 4),
		"b": make(chan string, 4),
	}
	handles := map[string]chan string{"a": routes["a"], "b": routes["b"]}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("RouteEvents panicked: %v", r)
		}
	}()
	RouteEvents([]Event{{"a", "p1", true}, {"b", "q1", false}}, routes)

	for tenant, ch := range handles {
		for range ch {
		}
		if _, open := <-ch; open {
			t.Errorf("route %q was not closed", tenant)
		}
	}
}

func TestSubscriberRangesToCompletion(t *testing.T) {
	ch := make(chan string, 8)
	routes := map[string]chan string{"a": ch}
	done := make(chan []string, 1)

	go func() {
		var got []string
		for p := range ch {
			got = append(got, p)
		}
		done <- got
	}()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("RouteEvents panicked: %v", r)
		}
	}()
	RouteEvents([]Event{{"a", "p1", false}, {"a", "p2", true}, {"a", "p3", false}}, routes)

	if got := <-done; !reflect.DeepEqual(got, []string{"p1", "p2"}) {
		t.Errorf("subscriber saw %v, want [p1 p2]", got)
	}
}
