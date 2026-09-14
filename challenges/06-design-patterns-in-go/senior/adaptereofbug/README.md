# The Stream That Never Ends

**Level:** senior  
**Topic:** 06-design-patterns-in-go — adapter

## Context

The frame transport is adapted to `io.Reader` so the rest of the pipeline can use
it. Every byte arrives correctly — and then the request hangs. `io.ReadAll` never
returns, one CPU sits at 100%, and the goroutine dump shows it inside `Read`.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[adaptereofbug.go](adaptereofbug.go). Find it and fix it.

Once the transport is exhausted and nothing is buffered, `Read` must report the end
of the stream — every time it is called.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r := NewAdapter(&SliceFrames{Data: []string{"a"}})
r.Read(buf)   // 1, nil
r.Read(buf)

Want: 0, io.EOF
Got:  0, nil      // and again, and again
```

**Example 2:**

```
Input:  io.ReadAll(NewAdapter(&SliceFrames{}))
Want:   "", nil
Got:    spins forever
```

**Example 3:**

```
r := NewAdapter(&SliceFrames{Data: []string{"ab", "cd"}})
r.Read(make([]byte, 8))
Output: 2, nil      // reading data is already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Adapter pattern** | Adapting is not just moving bytes: the target interface's *signals* have to be produced too. |
| 2 | **io.Reader contract** | `(0, nil)` means "no progress, try again" — it is explicitly not the end of the stream. |
| 3 | **io.EOF** | The end of a stream is an error value, and callers like `io.ReadAll` and `io.Copy` rely on receiving it. |
| 4 | **Sticky termination** | Once exhausted, every subsequent `Read` must report `io.EOF` again, not just the first one. |
| 5 | **Diagnosing a spin** | An infinite loop inside a consumer usually means the producer never signalled termination. |

## Hint

The transport says "no more frames". `Read` has to say the same thing in the
language its caller speaks.

## Validate

```bash
make verify
```
