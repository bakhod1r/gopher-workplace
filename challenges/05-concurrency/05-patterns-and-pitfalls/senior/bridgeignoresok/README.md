# Warehouse Manifest Bridge

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Shipping receives orders as per-warehouse manifest batches, one batch at a time, and the label printer wants a single uninterrupted stream. A bridge stage consumes a channel of channels and republishes everything on one channel, so the printer never learns that batches exist.

The code in [bridgeignoresok.go](bridgeignoresok.go) compiles, labels every order correctly, and never returns. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ShipManifests` so that:

1. Orders come back in batch order, then order-within-batch order.
2. When the stream of batches ends, the bridge stops and closes its output.
3. Empty batches contribute nothing, and an empty input returns an empty non-nil slice.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ShipManifests([["o1" "o2"] ["o3"]], label) => ["lbl:o1" "lbl:o2" "lbl:o3"]
```

**Example 2:**

```
ShipManifests([nil ["o1"] []], label) => ["lbl:o1"]
```

**Example 3:**

```
ShipManifests(nil, label) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Receiving from a closed channel** | It succeeds forever, returning the zero value — for a channel-typed element, that zero value is `nil`. |
| 2 | **`v, ok := <-ch`** | The second result is the only way to distinguish "a value" from "the channel is closed". |
| 3 | **Ranging a nil channel** | Blocks forever, so the bridge stops republishing and its output is never closed. |
| 4 | **Bridge pattern** | A `chan (<-chan T)` flattens a sequence of streams — the outer loop needs its own termination check. |

## Hint

What is the zero value of `<-chan string`, and what does `range` do with it?

## Validate

```bash
make verify
go test -race ./...
```
