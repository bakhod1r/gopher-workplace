# The Outage That Never Ended

**Level:** senior  
**Topic:** 12-design-patterns-in-go — proxy

## Context

The origin was unreachable for ninety seconds this morning. It has been healthy
for six hours since. The service is still returning empty strings — with no
error — for every key that happened to be requested during those ninety seconds,
and it will keep doing so until someone restarts the process.

The proxy in front of it caches what the subject answers. During the outage the
subject answered "nothing, and here is why"; the cache heard only the "nothing".

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[proxynegativecachebug.go](proxynegativecachebug.go). Find it and fix it.

Required behaviour:

- a successful load is cached and every later call for that key is a hit;
- a **failed** load caches nothing: the error goes back to the caller and the
  next call for that key consults the subject again;
- `Len()` counts only keys that genuinely loaded;
- an empty string is a value like any other — a key that really loads to `""` is
  cached, because what must not be cached is the *failure*, not the emptiness.

This is graded at scale too: `TestAtScale` puts 20 000 keys through a full outage
and recovery and requires the cache to hold nothing from the outage and to serve
the origin's real value for every key afterwards.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
origin down:  Load("x") -> "", errDown
origin up:    Load("x")

Want: "x-v2", nil     // the failure was not sticky
Got:  "", nil         // the outage was cached as if it were the value
```

**Example 2:**

```
origin down: Load("x"), Load("x"), Load("x")

Want: three attempts on the subject, three errDown, Len() == 0
Got:  one attempt, then two silent "" hits, Len() == 1
```

**Example 3:**

```
subject that really returns "": Load("blank") x3
Output: "", nil each time; origin called once     // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Proxy pattern (caching proxy)** | The proxy decides what is worth remembering; a wrong answer to that question is invisible at the call site. |
| 2 | **Errors describe the call, not the key** | `err` says "the origin is unwell right now" — it is not a property of the key and has no place in a keyed store. |
| 3 | **Ordering of write and error check** | Writing the entry before checking `err` stores the zero value that came back with the error. |
| 4 | **Zero values are real values** | `""` from a failed load and `""` from a successful one are indistinguishable once the error is dropped. |
| 5 | **Negative caching done deliberately** | Caching failures is sometimes correct — but only with its own short TTL and its own error preserved, never silently as a value. |
| 6 | **Blast radius at scale** | 20 000 keys touched during a 90-second outage become 20 000 permanently poisoned entries; the cache has quietly become a fork of nothing. |

## Hint

Look at the order of the two statements after the subject answers. Which one
runs when `err != nil`, and what exactly does it store?

## Validate

```bash
make verify
```
