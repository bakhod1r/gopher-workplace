# Pick a Format, Fit a Sink

**Level:** junior  
**Topic:** 06-design-patterns-in-go — adapter + factory

## Context

Two mismatches in one export path. The output format is chosen at run time from a
string — a config value, a request header — so something has to turn `"csv"` into
an encoder: that is a **factory**. And the destination is another team's `Sink`,
which takes whole lines and has never heard of `io.Writer`: that is an
**adapter**.

Neither type changes. The export code ends up depending on `Encoder` and
`io.Writer`, and nothing else.

## Task

Implement the stubs in [adapterfactorymix.go](adapterfactorymix.go):

1. `NewEncoder` — `"csv"` (fields by `,`, rows by `\n`), `"tsv"` (fields by `\t`),
   `"list"` (one field per line, rows separated by a blank line). Anything else is
   `nil, ErrUnknownFormat`.
2. `(*lineWriter).Write` — hand every complete line to the sink, keep the tail for
   the next call, and report `len(p), nil`.
3. `(*lineWriter).Close` — flush a pending partial line, once; nothing pending
   means nothing written.
4. `WriteRows` — resolve the format **first**, then encode and write through the
   adapter, closing it. An unknown format leaves the sink untouched.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
NewEncoder("csv").Encode([][]string{{"id","name"},{"1","ada"}})
Output: "id,name\n1,ada"
```

**Example 2:**

```
w := AsWriter(sink); w.Write([]byte("ab")); w.Write([]byte("cd\nef")); w.Close()
Output: sink.Lines == ["abcd", "ef"]
```

**Example 3:**

```
WriteRows(sink, "yaml", rows)
Output: ErrUnknownFormat — and sink.Lines is empty
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Factory pattern** | A name resolves to an implementation at run time; the caller depends on the interface, not on the variants. |
| 2 | **Refusing unknown names** | Falling back to a default for an unrecognised format turns a typo into silently wrong output. |
| 3 | **Adapter pattern** | Same data, different interface. `Sink` keeps its API; the rest of the program gets an `io.Writer`. |
| 4 | **Impedance mismatch** | Byte streams have no record boundaries. The adapter is where "bytes" become "lines", and where the leftover has to live. |
| 5 | **`Write` must accept everything** | Reporting `len(p)` with a nil error is the contract; buffered-but-not-emitted still counts as accepted. |
| 6 | **Close as flush** | A trailing line with no newline exists only if something flushes it — and closing twice must not duplicate it. |
| 7 | **Validate before side effects** | Resolving the encoder first is what keeps a failed export from leaving half a file in the sink. |

## Hint

`bytes.IndexByte(w.pending, '\n')` in a loop, or `strings.Split` on the joined
buffer — either way, the tail after the last `\n` is what stays in `pending`.

## Validate

```bash
make verify
```
