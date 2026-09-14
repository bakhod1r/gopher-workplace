package certrenewal

import (
	"errors"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

var errACME = errors.New("acme challenge failed")

// renewer issues a 90 day cert unless the domain is parked on the expired list.
func renewer(expired []string, calls *int64) func(string) (int, error) {
	set := map[string]bool{}
	for _, d := range expired {
		set[d] = true
	}
	return func(domain string) (int, error) {
		atomic.AddInt64(calls, 1)
		if set[domain] {
			return 0, errACME
		}
		if strings.HasPrefix(domain, "short.") {
			return 30, nil
		}
		return 90, nil
	}
}

func TestRenewCerts(t *testing.T) {
	cases := []struct {
		name       string
		domains    []string
		expired    []string
		wantDays   []int
		wantFailed []string
	}{
		{"all_renewed", []string{"a.com", "b.com"}, nil, []int{90, 90}, []string{}},
		{"one_failed", []string{"a.com", "b.com"}, []string{"b.com"}, []int{90, -1}, []string{"b.com"}},
		{"failures_sorted", []string{"z.com", "a.com", "m.com"}, []string{"z.com", "a.com"},
			[]int{-1, -1, 90}, []string{"a.com", "z.com"}},
		{"mixed_validity", []string{"short.a.com", "b.com"}, nil, []int{30, 90}, []string{}},
		{"all_failed", []string{"x.com"}, []string{"x.com"}, []int{-1}, []string{"x.com"}},
		{"no_domains", nil, nil, []int{}, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			days, failed := RenewCerts(tc.domains, renewer(tc.expired, &calls))
			if !reflect.DeepEqual(days, tc.wantDays) {
				t.Errorf("days = %v, want %v", days, tc.wantDays)
			}
			if !reflect.DeepEqual(failed, tc.wantFailed) {
				t.Errorf("failed = %v, want %v", failed, tc.wantFailed)
			}
			if calls != int64(len(tc.domains)) {
				t.Errorf("renew called %d times, want %d", calls, len(tc.domains))
			}
		})
	}
}
