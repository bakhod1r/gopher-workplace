# RPC Reply

**Level:** staff
**Topic:** 05-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

Every caller of this in-process RPC server carries a client timeout, and under
load a good share of them fire. A caller that times out stops reading its reply
channel and moves on — that is normal, expected traffic, not an error.

The server answers each request on the channel that came with it. The code in
[rpcreply.go](rpcreply.go) compiles and answers correctly while every caller is
still waiting. Exactly one defect is planted, between the
`// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect so that:

1. A caller that gets its reply still sees the right `Key` and `Value`.
2. A caller that walked away from its request costs the server nothing.
3. 2,000 abandoned requests do not stop the 201st caller from being served.
4. `Serve` still returns the exact number of requests it handled once its input
   closes.
5. Do not change the signatures or the tests.

Change only the code between the markers. Do **not** change the function
signatures or the tests.

## Examples

**Example 1:**

```
Call(in, "k", nil)                    => Response{"k", "K"}, true
```

**Example 2:**

```
cancel closed before the send          => Response{}, false
```

**Example 3:**

```
one caller abandons its request        => the next caller is still served
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Unbuffered send blocks** | A send on an unbuffered channel waits for a receiver that may never come back. |
| 2 | **Reply-channel ownership** | The caller supplies the channel, so the caller decides whether the server can ever be stuck on it. |
| 3 | **Capacity 1 as a mailbox** | One slot lets the answer be left behind for a reader who may never arrive. |
| 4 | **Abandoned work is normal** | Client timeouts are routine traffic; one of them must not take the server down. |

## Hint

The server sends the answer. Who has to be listening at that exact moment for
the send to complete?

## Validate

```bash
make verify
go test -race ./...
```
