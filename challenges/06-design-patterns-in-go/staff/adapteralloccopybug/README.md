# Copying What You Already Own

**Level:** staff  
**Topic:** 12-design-patterns-in-go — adapter

## Context

The ingest adapter turns a block transport into an `io.Reader`. Profiles show one
allocation per block: 512 blocks in, 513 allocations out, and the copied bytes are
the service's largest GC source.

The transport documents that a block stays valid until the next `Next` call, and the
adapter only calls `Next` once the previous block has been fully handed to the
caller.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[adapteralloccopybug.go](adapteralloccopybug.go). Find it and fix it.

The graded test asserts a flat ceiling: **at most 1 allocation per full drain**, at
64 and at 512 blocks. Behaviour — including small buffers, empty blocks and
`io.EOF` — must not change.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  io.ReadAll(NewAdapter(&SliceBlocks{Data: [][]byte{[]byte("ab"), []byte("cd")}}))
Output: "abcd", nil
```

**Example 2:**

```
draining 512 blocks of 512 bytes

Want: <= 1 allocation
Got:  513
```

**Example 3:**

```
Input:  reading 5-byte blocks through a 3-byte buffer
Output: "helloworld"      // the leftover handling is already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Adapter pattern** | An adapter that copies is a converter; when both sides agree on lifetimes it can just forward the memory. |
| 2 | **Slice lifetimes** | The question is not "who allocated this" but "how long is it valid, and who writes to it next". |
| 3 | **Aliasing safely** | Referencing the block is correct here precisely because it is consumed before the next `Next`. |
| 4 | **Defensive copies** | Justified when a lifetime is unclear — but they must be justified, not reflexive. |
| 5 | **Allocation-graded tests** | Two sizes distinguish per-block cost from fixed cost. |
| 6 | **Documented contracts** | The transport's guarantee is what makes the cheap version legal; without it, the copy would be required. |

## Hint

Read the transport's guarantee, then read what the adapter does with each block
before it asks for another.

## Validate

```bash
make verify
```
