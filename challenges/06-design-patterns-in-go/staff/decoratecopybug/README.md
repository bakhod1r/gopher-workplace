# Copying Every Buffer

**Level:** staff  
**Topic:** 12-design-patterns-in-go — decorator

## Context

`Redactor` sits in front of the log shipper and blanks credentials before they leave
the process. Almost no record contains a secret, yet the decorator allocates and
copies on **every** write — at 64 KiB buffers that is the shipper's largest source
of garbage. A second report says a `Redactor` with no secret configured mangles
output.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[decoratecopybug.go](decoratecopybug.go). Find it and fix it.

Required behaviour:

- a payload without the secret is forwarded **untouched and without allocating**;
- a payload containing it is redacted, `Hits` counts the *call*, and at most 2
  allocations are used;
- an empty `Secret` redacts nothing;
- `Write` reports `len(p)` and forwards the wrapped writer's error.

The graded test measures allocations at 4 KiB and 64 KiB. Adjusting the import list
is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r.Write([]byte("all clear"))

Want: 9, nil; buffer "all clear"; 0 allocations
Got:  correct output, but the payload is copied twice per call
```

**Example 2:**

```
r := &Redactor{W: buf}          // no secret configured
r.Write([]byte("abc"))

Want: buffer "abc"
Got:  buffer "***a***b***c***"
```

**Example 3:**

```
r := &Redactor{W: buf, Secret: "hunter2"}
r.Write([]byte("pw=hunter2 ok"))
Output: 13, nil; buffer "pw=*** ok"      // redaction itself is correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Decorator pattern** | A pass-through decorator should cost nothing on the path where it changes nothing. |
| 2 | **string([]byte) conversions** | Each conversion copies the whole buffer onto the heap; doing it twice per write doubles the cost. |
| 3 | **bytes vs strings** | `bytes.Contains` and `bytes.ReplaceAll` work on the caller's slice with no conversion. |
| 4 | **Check before transform** | Testing for a match first turns "always copy" into "copy only when there is something to change". |
| 5 | **Empty-needle semantics** | `ReplaceAll` with an empty needle inserts the replacement between every byte — a real corruption case. |
| 6 | **Allocation-graded tests** | Measuring the clean and the dirty path separately shows which one carries the cost. |

## Hint

The common case has nothing to replace. Prove that before building anything.

## Validate

```bash
make verify
```
