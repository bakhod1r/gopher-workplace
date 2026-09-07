# Dead-Letter Queue Router

## Intuition

The dead-letter queue exists so that failure has somewhere to go that is not "block the pipeline". The concurrency shape mirrors that intent exactly: a second channel with a second reader. If both outcomes shared one channel and one reader, a slow dead-letter sink would apply back-pressure to the healthy jobs — which is the outage the DLQ was meant to prevent.

## Approach

1. Return an empty report for an empty queue; floor `workers` at 1.
2. Feeder goroutine sends every job on `jobs` and closes it.
3. Handler pool: `workers` goroutines ranging `jobs`, sending each job to `acked` or `dead` depending on `handle`.
4. Closer goroutine: `pool.Wait()`, then close both output channels.
5. Two collector goroutines append from their channel into their own slice; a `collectors` WaitGroup covers them.
6. `collectors.Wait()`, sort both slices, build the report.

## Solution

```go
func RouteJobs(jobs []string, workers int, handle func(job string) error) RouteReport {
	acked := []string{}
	dead := []string{}
	if len(jobs) == 0 {
		return RouteReport{Acked: acked, DeadLettered: dead}
	}
	if workers < 1 {
		workers = 1
	}

	queue := make(chan string)
	go func() {
		defer close(queue)
		for _, job := range jobs {
			queue <- job
		}
	}()

	ackCh := make(chan string)
	deadCh := make(chan string)

	var pool sync.WaitGroup
	for w := 0; w < workers; w++ {
		pool.Add(1)
		go func() {
			defer pool.Done()
			for job := range queue {
				if err := handle(job); err != nil {
					deadCh <- job
					continue
				}
				ackCh <- job
			}
		}()
	}

	go func() {
		pool.Wait()
		close(ackCh)
		close(deadCh)
	}()

	var collectors sync.WaitGroup
	collectors.Add(2)
	go func() {
		defer collectors.Done()
		for job := range ackCh {
			acked = append(acked, job)
		}
	}()
	go func() {
		defer collectors.Done()
		for job := range deadCh {
			dead = append(dead, job)
		}
	}()
	collectors.Wait()

	sort.Strings(acked)
	sort.Strings(dead)
	return RouteReport{Acked: acked, DeadLettered: dead}
}
```

## Walkthrough

The 800-job test contains a 400-job contiguous burst of poison. Six handlers hit it at the same time and all send on `deadCh`; because the dead-letter collector is a separate goroutine already ranging that channel, the handlers hand their failures off and immediately pull the next job. Every job is handled exactly once and the two slices together cover the queue.

Termination is a three-link chain: the feeder closes `queue`, which ends the handlers' `range`, which lets `pool.Wait()` return, which closes both outputs, which ends both collectors. Each channel is closed by exactly one goroutine, and never by one that also writes to it.

## Pitfalls

- Closing `ackCh` from a handler: the other five handlers panic on their next send.
- A single collector doing `select` over both channels: correct, but it must still handle each channel closing independently, and a naive version spins on a closed channel forever.
- Reading `acked` before `collectors.Wait()`: a race, and usually a short report.
- Making the handlers append to the slices directly under a mutex: it works, but the burst then serialises on the lock — the two-channel version is what keeps the paths independent.
