# Licence Audit

**Level:** middle
**Topic:** 05-concurrency → 01-goroutines

## Context

Finance reconciles paid seats against the directory every month. Each check is a call to the licence vendor's API, so the audit fans out over teams and, beneath each team, over members. The output is a per-team list of people using the product without a seat — sorted, because it is pasted straight into a ticket, and merged when the directory export lists a team twice.

## Task

Implement the exported function(s) in [licenseaudit.go](licenseaudit.go) so that:

1. Spawn one goroutine per team, and inside it one goroutine per member.
2. Have each member goroutine write into its own `flags[j]` slot of a slice private to that team's goroutine.
3. After the inner `Wait`, assemble that team's unlicensed members in member order into `perTeam[i]`.
4. Build the map after the outer `Wait`: append per team name, so duplicate rows merge, then sort each list.
5. Omit teams with no unlicensed members, and return an empty non-nil map when there are no teams.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  AuditSeats([]Team{{"core", []string{"ana", "bo"}}}, licensed)   // bo revoked
Output: map[core:[bo]]
```

**Example 2:**

```
Input:  AuditSeats([]Team{{"core", []string{"zoe"}}, {"core", []string{"ana"}}}, licensed)  // both revoked
Output: map[core:[ana zoe]]
```

**Example 3:**

```
Input:  AuditSeats(nil, licensed)
Output: map[]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Nested trees with private buffers** | The `flags` slice lives inside the team goroutine, so no lock crosses the tree. |
| 2 | **Never write a map concurrently** | Assemble the map single-threaded after the join. |
| 3 | **Merging duplicate keys** | `out[name] = append(out[name], ...)` merges; a plain assignment would overwrite. |
| 4 | **Deleting while ranging** | Deleting the current key during a `range` over a map is explicitly allowed in Go. |

## Hint

Two levels of per-index slots — `perTeam[i]` outside and `flags[j]` inside — mean this whole audit runs without a single mutex.

## Validate

```bash
make verify
```
