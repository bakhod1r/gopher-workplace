package stateevents

import (
	"errors"
	"testing"
)

func lifecycle() *Machine {
	return New("idle", map[State]map[Event]State{
		"idle":    {"start": "running", "ping": "idle"},
		"running": {"stop": "idle", "start": "running"},
	})
}

func TestFireMoves(t *testing.T) {
	m := lifecycle()
	if err := m.Fire("start"); err != nil {
		t.Fatalf("Fire = %v, want nil", err)
	}
	if got := m.State(); got != "running" {
		t.Errorf("State() = %q, want \"running\"", got)
	}
}

func TestChangeCarriesFromToEventAndSeq(t *testing.T) {
	m := lifecycle()
	var got []Change
	m.Subscribe(func(c Change) { got = append(got, c) })

	if err := m.Fire("start"); err != nil {
		t.Fatal(err)
	}
	if err := m.Fire("stop"); err != nil {
		t.Fatal(err)
	}

	want := []Change{
		{From: "idle", To: "running", Event: "start", Seq: 1},
		{From: "running", To: "idle", Event: "stop", Seq: 2},
	}
	if len(got) != len(want) {
		t.Fatalf("changes = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("change %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestListenerSeesTheNewState(t *testing.T) {
	m := lifecycle()
	var seen State
	m.Subscribe(func(Change) { seen = m.State() })

	if err := m.Fire("start"); err != nil {
		t.Fatal(err)
	}
	if seen != "running" {
		t.Errorf("listener saw State() = %q, want \"running\": the move happens first", seen)
	}
}

func TestListenersNotifiedInSubscriptionOrder(t *testing.T) {
	m := lifecycle()
	var order []string
	for _, name := range []string{"a", "b", "c"} {
		m.Subscribe(func(Change) { order = append(order, name) })
	}

	if err := m.Fire("start"); err != nil {
		t.Fatal(err)
	}
	if len(order) != 3 || order[0] != "a" || order[1] != "b" || order[2] != "c" {
		t.Errorf("order = %v, want [a b c]", order)
	}
}

func TestSelfTransitionIsReported(t *testing.T) {
	m := lifecycle()
	var got []Change
	m.Subscribe(func(c Change) { got = append(got, c) })

	if err := m.Fire("ping"); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("changes = %v, want one change: a self-transition is still a transition", got)
	}
	if got[0] != (Change{From: "idle", To: "idle", Event: "ping", Seq: 1}) {
		t.Errorf("change = %+v, want {idle idle ping 1}", got[0])
	}
}

func TestRejectedEventNotifiesNobody(t *testing.T) {
	m := lifecycle()
	n := 0
	m.Subscribe(func(Change) { n++ })

	err := m.Fire("stop") // "idle" has no "stop"
	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("Fire = %v, want an error wrapping ErrInvalidTransition", err)
	}
	if n != 0 {
		t.Errorf("listener called %d times on a rejected event, want 0", n)
	}
	if got := m.State(); got != "idle" {
		t.Errorf("State() = %q, want \"idle\"", got)
	}

	if err := m.Fire("start"); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("listener called %d times, want 1", n)
	}
}

func TestSeqSkipsRejectedEvents(t *testing.T) {
	m := lifecycle()
	var seqs []int
	m.Subscribe(func(c Change) { seqs = append(seqs, c.Seq) })

	_ = m.Fire("stop") // rejected
	_ = m.Fire("start")
	_ = m.Fire("nope") // rejected
	_ = m.Fire("stop")

	if len(seqs) != 2 || seqs[0] != 1 || seqs[1] != 2 {
		t.Errorf("seqs = %v, want [1 2]: rejected events do not consume a number", seqs)
	}
}

func TestCancelStopsFurtherNotifications(t *testing.T) {
	m := lifecycle()
	n := 0
	cancel := m.Subscribe(func(Change) { n++ })

	if err := m.Fire("start"); err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := m.Fire("stop"); err != nil {
		t.Fatal(err)
	}

	if n != 1 {
		t.Errorf("listener called %d times, want 1", n)
	}
}

func TestCancelIsIdempotent(t *testing.T) {
	m := lifecycle()
	n := 0
	cancel := m.Subscribe(func(Change) { n++ })
	cancel()
	cancel()
	cancel()

	if err := m.Fire("start"); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("listener called %d times after cancel, want 0", n)
	}
}

func TestCancelOtherListenerDuringNotify(t *testing.T) {
	m := lifecycle()
	var order []string
	var cancelB func()

	m.Subscribe(func(Change) {
		order = append(order, "a")
		cancelB()
	})
	cancelB = m.Subscribe(func(Change) { order = append(order, "b") })

	if err := m.Fire("start"); err != nil {
		t.Fatal(err)
	}
	if len(order) != 2 || order[1] != "b" {
		t.Errorf("order = %v, want [a b]: the set is fixed when the notification starts", order)
	}

	order = nil
	if err := m.Fire("stop"); err != nil {
		t.Fatal(err)
	}
	if len(order) != 1 || order[0] != "a" {
		t.Errorf("order = %v, want [a]: the cancel takes effect from the next transition", order)
	}
}

func TestSubscribeDuringNotifyWaitsForTheNextEvent(t *testing.T) {
	m := lifecycle()
	late := 0
	added := false

	m.Subscribe(func(Change) {
		if !added {
			added = true
			m.Subscribe(func(Change) { late++ })
		}
	})

	if err := m.Fire("start"); err != nil {
		t.Fatal(err)
	}
	if late != 0 {
		t.Errorf("late listener called %d times, want 0 for the current event", late)
	}
	if err := m.Fire("stop"); err != nil {
		t.Fatal(err)
	}
	if late != 1 {
		t.Errorf("late listener called %d times, want 1", late)
	}
}

func TestNilListenerIgnored(t *testing.T) {
	m := lifecycle()
	cancel := m.Subscribe(nil)
	if cancel == nil {
		t.Fatal("Subscribe(nil) returned a nil cancel function")
	}
	if err := m.Fire("start"); err != nil {
		t.Fatalf("Fire = %v, want nil: a nil listener must not be called", err)
	}
	cancel()
}

func TestTableIsCopied(t *testing.T) {
	table := map[State]map[Event]State{"idle": {"start": "running"}}
	m := New("idle", table)
	table["idle"]["start"] = "hacked"

	if err := m.Fire("start"); err != nil {
		t.Fatal(err)
	}
	if got := m.State(); got != "running" {
		t.Errorf("State() = %q, want \"running\": the machine must own its table", got)
	}
}
