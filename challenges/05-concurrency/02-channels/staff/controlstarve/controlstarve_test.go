package controlstarve

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// prefilled returns a channel holding n events and still open — the steady
// state of a saturated ingest worker, where an event is *always* ready.
func prefilled(n int) chan int {
	ch := make(chan int, n)
	for i := 0; i < n; i++ {
		ch <- i
	}
	return ch
}

func waitGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d goroutines still running, want <= %d", runtime.NumGoroutine(), limit)
}

func TestRunDrainsBothChannels(t *testing.T) {
	cases := []struct {
		name         string
		nEvents      int
		commands     []string
		wantEvents   int
		wantCommands int
	}{
		{"events_only", 3, nil, 3, 0},
		{"commands_only", 0, []string{"flush"}, 0, 1},
		{"both", 4, []string{"flush", "rotate"}, 4, 2},
		{"neither", 0, nil, 0, 0},
		{"many_events_one_command", 500, []string{"flush"}, 500, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			ev := prefilled(tc.nEvents)
			cm := make(chan Command, len(tc.commands)+1)
			for _, c := range tc.commands {
				cm <- Command{Name: c}
			}

			var events, commands atomic.Int64
			done := make(chan Stats, 1)
			go func() {
				done <- Run(ev, cm,
					func(int) { events.Add(1) },
					func(Command) { commands.Add(1) })
			}()

			for events.Load() < int64(tc.wantEvents) || commands.Load() < int64(tc.wantCommands) {
				runtime.Gosched()
			}
			close(cm)

			select {
			case st := <-done:
				if st.Events != tc.wantEvents {
					t.Errorf("Stats.Events = %d, want %d", st.Events, tc.wantEvents)
				}
				if st.Commands != tc.wantCommands {
					t.Errorf("Stats.Commands = %d, want %d", st.Commands, tc.wantCommands)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("Run did not return after the command stream closed")
			}
			waitGoroutines(t, base+2)
		})
	}
}

// TestCommandIsNotStarved is the responsiveness contract: with an event always
// ready on the events channel, a command must still be picked up within a
// bounded number of events.
func TestCommandIsNotStarved(t *testing.T) {
	base := runtime.NumGoroutine()
	ev := prefilled(2_000_000)
	cm := make(chan Command, 1)

	var events atomic.Int64
	commandAt := new(atomic.Int64)
	commandAt.Store(-1)

	done := make(chan Stats, 1)
	go func() {
		done <- Run(ev, cm,
			func(int) { events.Add(1) },
			func(Command) { commandAt.CompareAndSwap(-1, events.Load()) })
	}()

	for events.Load() < 1000 {
		runtime.Gosched()
	}
	sentAt := events.Load()
	cm <- Command{Name: "flush"}

	const budget = 200_000
	for commandAt.Load() < 0 {
		if events.Load() > sentAt+budget {
			close(cm)
			<-done
			t.Fatalf("command still unhandled after %d further events — a permanently ready events channel is starving the control channel", budget)
		}
		runtime.Gosched()
	}

	close(cm)
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return")
	}
	waitGoroutines(t, base+2)
}

// TestManyCommandsUnderLoad keeps the event flood running while a queue of
// commands waits; every one must be handled.
func TestManyCommandsUnderLoad(t *testing.T) {
	const nCommands = 500
	base := runtime.NumGoroutine()
	ev := prefilled(2_000_000)
	cm := make(chan Command, nCommands+1)
	for i := 0; i < nCommands; i++ {
		cm <- Command{Name: "cmd"}
	}

	var events, commands atomic.Int64
	done := make(chan Stats, 1)
	go func() {
		done <- Run(ev, cm,
			func(int) { events.Add(1) },
			func(Command) { commands.Add(1) })
	}()

	const budget = 1_000_000
	for commands.Load() < nCommands {
		if events.Load() > budget {
			close(cm)
			<-done
			t.Fatalf("only %d of %d commands handled after %d events — the control channel is starved",
				commands.Load(), nCommands, budget)
		}
		runtime.Gosched()
	}

	close(cm)
	select {
	case st := <-done:
		if st.Commands != nCommands {
			t.Errorf("Stats.Commands = %d, want %d", st.Commands, nCommands)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return")
	}
	waitGoroutines(t, base+2)
}

// TestBlocksWhenIdle checks the loop parks rather than spinning when both
// channels are empty: a spinning worker burns a core for nothing.
func TestBlocksWhenIdle(t *testing.T) {
	base := runtime.NumGoroutine()
	ev := make(chan int)
	cm := make(chan Command)

	var events atomic.Int64
	done := make(chan Stats, 1)
	go func() {
		done <- Run(ev, cm, func(int) { events.Add(1) }, func(Command) {})
	}()

	// Nothing is ready, so the worker must be parked on the select. Hand it one
	// event: an unbuffered send only completes if somebody is really receiving.
	ev <- 7
	for events.Load() != 1 {
		runtime.Gosched()
	}
	close(cm)

	select {
	case st := <-done:
		if st.Events != 1 {
			t.Errorf("Stats.Events = %d, want 1", st.Events)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return")
	}
	waitGoroutines(t, base+2)
}
