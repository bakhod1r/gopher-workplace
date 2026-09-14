# One Read Is Not a Record

**Level:** senior  
**Topic:** 06-design-patterns-in-go — adapter

## Context

`Pump` reads fixed-size records from an `io.Reader` and hands each one to a legacy
`Sink`. It works perfectly against files and `strings.Reader`. Against a TLS socket
it drops most records, and against a slow upstream it drops all of them — with no
error anywhere.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[adaptershortreadbug.go](adaptershortreadbug.go). Find it and fix it.

A record is complete once `RecordSize` bytes have arrived, however many `Read` calls
that takes. A trailing partial record at end of stream is discarded silently; a real
read error is returned along with the count of records that made it.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Pump{R: iotest.OneByteReader(strings.NewReader("aabbcc")), RecordSize: 2}.Run()

Want: 3, nil; sink holds "aa", "bb", "cc"
Got:  0, nil; sink is empty
```

**Example 2:**

```
Pump{R: iotest.HalfReader(strings.NewReader("abcdefgh")), RecordSize: 4}.Run()

Want: 2, nil; sink holds "abcd", "efgh"
Got:  0, nil
```

**Example 3:**

```
Pump{R: strings.NewReader("aabbc"), RecordSize: 2}.Run()
Output: 2, nil      // the trailing "c" is dropped: already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Adapter pattern** | The adapter owns the impedance mismatch: byte-stream chunking on one side, whole records on the other. |
| 2 | **io.Reader contract** | `Read` may return fewer bytes than requested with a nil error, at any time, for any reason. |
| 3 | **io.ReadFull** | It loops until the buffer is full, reporting `io.ErrUnexpectedEOF` for a partial tail and `io.EOF` for none at all. |
| 4 | **Error translation** | A partial tail is a normal end here, so `io.ErrUnexpectedEOF` has to be turned into a clean stop. |
| 5 | **Test readers** | `iotest.OneByteReader` and `iotest.HalfReader` reproduce short reads that a file-backed test never will. |
| 6 | **Silent data loss** | Nothing errors when a record is dropped — only the count reveals it. |

## Hint

The standard library already has the "keep reading until the buffer is full" loop.

## Validate

```bash
make verify
```
