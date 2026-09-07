# Receipt Tee Split

## Intuition

A tee cannot just send to output one and then output two: whichever consumer is slower would dictate the order and could deadlock the other. Instead it offers the value to both and takes whichever accepts first, then offers it to the one that is left. Disabling the taken arm is the trick — assigning `nil` to the local channel variable makes that `select` case block forever, so the second iteration can only pick the other one.

## Approach

1. Source goroutine: send each receipt on `src`, `select`ing on `done`; `defer close(src)`.
2. Tee goroutine: for each value from `src`, run the two-round `select` above; `defer close(out1)` and `defer close(out2)`.
3. Two consumer goroutines: `range` their output channel, appending `archive(r)` / `score(r)` to their own slice.
4. `wg.Wait()` and return both slices — each was written by exactly one goroutine and is read only after the wait, so no mutex is needed.

## Solution

```go
func SplitReceipts(done <-chan struct{}, receipts []string, archive func(string) string, score func(string) string) ([]string, []string) {
	src := make(chan string)
	go func() {
		defer close(src)
		for _, r := range receipts {
			select {
			case <-done:
				return
			case src <- r:
			}
		}
	}()

	out1 := make(chan string)
	out2 := make(chan string)
	go func() {
		defer close(out1)
		defer close(out2)
		for r := range src {
			a, b := out1, out2
			for i := 0; i < 2; i++ {
				select {
				case <-done:
					return
				case a <- r:
					a = nil
				case b <- r:
					b = nil
				}
			}
		}
	}()

	archived := []string{}
	scored := []string{}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for r := range out1 {
			archived = append(archived, archive(r))
		}
	}()
	go func() {
		defer wg.Done()
		for r := range out2 {
			scored = append(scored, score(r))
		}
	}()
	wg.Wait()

	return archived, scored
}
```

## Walkthrough

For receipt `r1` the tee's first `select` has three live arms. Say the analytics consumer is ready first: `b <- r` fires and `b` becomes `nil`. The second iteration now has only `<-done` and `a <- r`, so it must wait for the archive consumer. Only then does the tee loop back for `r2`. Both consumers therefore see every receipt, in the same order, and the slowest one sets the pace — which is the correct back-pressure for a till you cannot afford to lose records from.

With `done` already closed, the source's very first `select` returns, `src` closes, the tee's `range` ends, both outputs close, and the two consumers finish with empty slices. Nothing leaks.

## Pitfalls

- `out1 <- r` followed by `out2 <- r`: if the second consumer is busy the tee stalls, and a `done` close in between strands the goroutine.
- Reusing `out1`/`out2` directly instead of the local `a`/`b` copies: you cannot nil them out, and the same consumer can take the value twice.
- Closing the outputs from the consumers: the tee then panics sending on a closed channel.
- Returning `var archived []string` (nil) rather than `[]string{}`: `reflect.DeepEqual` distinguishes the two, and the empty case fails.
