# Stream Cancel

**Level:** staff
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The publisher streams query rows to a subscriber on the other end of a websocket. Browsers disconnect constantly — a tab closes, a laptop sleeps, a proxy times out — and when that happens the query behind the stream has to stop. Result sets run to millions of rows, so a publisher that keeps going holds a database cursor open for a full scan nobody will read.

The code in [streamcancel.go](streamcancel.go) compiles and streams every row to a subscriber that is listening. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Publish` so that:

1. Every row reaches a subscriber that keeps reading, and the count is returned.
2. A disconnected subscriber stops the stream promptly, with the rows published so far reported.
3. A deadline stops the stream too.
4. 500 connect-and-disconnect cycles leave no publisher parked.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
subscriber reads everything      => all rows published
```

**Example 2:**

```
subscriber leaves after 10 rows  => Publish returns ~10
```

**Example 3:**

```
20ms deadline on a huge scan     => Publish returns early
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A send blocks indefinitely** | Once parked on `out <- row`, only a receiver frees the goroutine — cancellation cannot. |
| 2 | **Cancellation as a `select` arm** | It has to race the send, not be checked around it. |
| 3 | **Report partial progress** | The count published so far is what the caller logs and bills. |
| 4 | **Leaks are per connection** | One parked publisher per disconnect, and browsers disconnect all day. |

## Hint

The subscriber stops reading. Where exactly is the publisher's goroutine at that moment, and what could possibly wake it?

## Validate

```bash
make verify
go test -race ./...
```
