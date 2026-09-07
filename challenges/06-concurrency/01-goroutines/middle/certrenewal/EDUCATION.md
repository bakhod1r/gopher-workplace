# Cert Renewal

## Intuition

A mutex is the answer when goroutines share one piece of memory. Here they do not have to: goroutine `i` owns `days[i]` and `failedAt[i]` and touches nothing else. Sorted output is still required, but sorting is a job for the single-threaded tail of the function, after everybody has gone home.

## Approach

1. Allocate `days := make([]int, len(domains))` and a parallel `failedAt := make([]bool, len(domains))`.
2. One goroutine per domain, `defer wg.Done()` first.
3. On error, write `-1` and `true`; otherwise write the returned day count.
4. After `wg.Wait()`, iterate in index order collecting the failed domain names into a non-nil slice.
5. `sort.Strings` the failures and return both slices.

## Solution

```go
// Package certrenewal — Gopher Workplace challenge.
package certrenewal

import (
	"sort"
	"sync"
)

func RenewCerts(domains []string, renew func(domain string) (int, error)) ([]int, []string) {
	days := make([]int, len(domains))
	failedAt := make([]bool, len(domains))
	var wg sync.WaitGroup
	for i, domain := range domains {
		wg.Add(1)
		go func(i int, domain string) {
			defer wg.Done()
			d, err := renew(domain)
			if err != nil {
				days[i] = -1
				failedAt[i] = true
				return
			}
			days[i] = d
		}(i, domain)
	}
	wg.Wait()

	failed := []string{}
	for i, bad := range failedAt {
		if bad {
			failed = append(failed, domains[i])
		}
	}
	sort.Strings(failed)
	return days, failed
}
```

## Walkthrough

- `one_failed` puts `-1` in slot 1 and `b.com` in the alert list; slot 0 is untouched by that goroutine.
- `failures_sorted` fails `z.com` (index 0) and `a.com` (index 1); the day slice keeps input order while the alert list is re-sorted to `[a.com z.com]`.
- `mixed_validity` shows that the day value is whatever `renew` reports — 30 is a success, not a failure.
- `no_domains` returns `make([]int, 0)` and a literal `[]string{}`; both are non-nil, which `reflect.DeepEqual` distinguishes from nil.

## Pitfalls

- Appending failures from inside the goroutines, which both races and scrambles order.
- Using `0` instead of `-1` as the failure marker — indistinguishable from a cert that expires today.
- Deriving failures from `days[i] == -1` is fine here, but breaks the moment a real API can legitimately return -1; the explicit flag says what you mean.
- Forgetting that `days` is already ordered and sorting it too.
