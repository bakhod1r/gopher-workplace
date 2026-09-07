# Licence Audit

## Intuition

Every level of the tree owns a buffer sized by its own children. The team goroutine owns `flags`, the member goroutines own one index each, and the caller owns `perTeam`. Ownership drawn this cleanly is what removes the locks: two goroutines never look at the same word.

## Approach

1. `perTeam := make([][]string, len(teams))` — one slot per input row.
2. Team goroutine: allocate `flags := make([]bool, len(team.Members))`.
3. Member goroutine `j`: `flags[j] = !licensed(team.Name, member)`.
4. After `inner.Wait()`, walk `flags` in order, collecting names into `perTeam[i]`.
5. After `wg.Wait()`, append each `perTeam[i]` into `out[team.Name]`, then delete empty entries and sort the rest.

## Solution

```go
// Package licenseaudit — Gopher Workplace challenge.
package licenseaudit

import (
	"sort"
	"sync"
)

type Team struct {
	Name    string
	Members []string
}

func AuditSeats(teams []Team, licensed func(team, member string) bool) map[string][]string {
	perTeam := make([][]string, len(teams))
	var wg sync.WaitGroup
	for i, team := range teams {
		wg.Add(1)
		go func(i int, team Team) {
			defer wg.Done()
			flags := make([]bool, len(team.Members))
			var inner sync.WaitGroup
			for j, member := range team.Members {
				inner.Add(1)
				go func(j int, member string) {
					defer inner.Done()
					flags[j] = !licensed(team.Name, member)
				}(j, member)
			}
			inner.Wait()
			var unlicensed []string
			for j, bad := range flags {
				if bad {
					unlicensed = append(unlicensed, team.Members[j])
				}
			}
			perTeam[i] = unlicensed
		}(i, team)
	}
	wg.Wait()

	out := map[string][]string{}
	for i, team := range teams {
		out[team.Name] = append(out[team.Name], perTeam[i]...)
	}
	for name, members := range out {
		if len(members) == 0 {
			delete(out, name)
			continue
		}
		sort.Strings(members)
	}
	return out
}
```

## Walkthrough

- `one_unlicensed` runs two member goroutines; only slot 1 is flagged, so `core` maps to `[bo]`.
- `members_sorted` flags both members and sorts `[zoe ana]` into `[ana zoe]` — the directory order is not the ticket order.
- `clean_team_omitted` builds `core` with an empty list first, then the delete pass removes it; that is why the map is not simply "one key per team".
- `duplicate_team_rows_merged` keeps two separate `perTeam` slots and appends both into the same key.
- `empty_team` produces a nil `unlicensed`, appends nothing, and is deleted with the other clean teams.

## Pitfalls

- Writing `out[team.Name] = perTeam[i]` instead of appending, which drops the first of two duplicate rows.
- Building the map inside the goroutines — a concurrent map write, which is a fatal runtime error, not a race report.
- Sorting `perTeam[i]` inside the goroutine and then appending a second row: the merged list is no longer sorted.
- Emitting empty lists for clean teams, which makes the report noisy and fails the `reflect.DeepEqual`.
