package observertyped

import (
	"slices"
	"testing"
)

func TestFailureWatcherRecordsFailures(t *testing.T) {
	w := &FailureWatcher{}
	w.OnEvent(JobFailed{ID: "7", Reason: "timeout"})
	w.OnEvent(JobFailed{ID: "8", Reason: "oom"})

	if !slices.Equal(w.Reasons, []string{"timeout", "oom"}) {
		t.Errorf("reasons = %v, want [timeout oom]", w.Reasons)
	}
}

func TestFailureWatcherIgnoresOtherEvents(t *testing.T) {
	w := &FailureWatcher{}
	w.OnEvent(JobStarted{ID: "7"})
	if len(w.Reasons) != 0 {
		t.Errorf("reasons = %v, want none", w.Reasons)
	}
}

func TestTopicCounter(t *testing.T) {
	c := &TopicCounter{}
	c.OnEvent(JobStarted{ID: "1"})
	c.OnEvent(JobStarted{ID: "2"})
	c.OnEvent(JobFailed{ID: "3"})

	if c.Counts["job.started"] != 2 {
		t.Errorf("job.started = %d, want 2", c.Counts["job.started"])
	}
	if c.Counts["job.failed"] != 1 {
		t.Errorf("job.failed = %d, want 1", c.Counts["job.failed"])
	}
}

func TestTopicCounterZeroValue(t *testing.T) {
	var c TopicCounter // nil map
	c.OnEvent(JobStarted{ID: "1"})
	if c.Counts["job.started"] != 1 {
		t.Errorf("count = %d, want 1: the zero counter must be usable", c.Counts["job.started"])
	}
}

func TestPublishReachesEveryObserver(t *testing.T) {
	var s Subject
	w := &FailureWatcher{}
	c := &TopicCounter{}
	s.Attach(w)
	s.Attach(c)

	s.Publish(JobFailed{ID: "7", Reason: "timeout"})
	s.Publish(JobStarted{ID: "8"})

	if !slices.Equal(w.Reasons, []string{"timeout"}) {
		t.Errorf("reasons = %v, want [timeout]", w.Reasons)
	}
	if c.Counts["job.started"] != 1 || c.Counts["job.failed"] != 1 {
		t.Errorf("counts = %v, want one of each", c.Counts)
	}
}

func TestPublishNilEvent(t *testing.T) {
	var s Subject
	c := &TopicCounter{}
	s.Attach(c)

	s.Publish(nil) // must not panic

	if len(c.Counts) != 0 {
		t.Errorf("counts = %v, want none: a nil event is not published", c.Counts)
	}
}

func TestPublishAll(t *testing.T) {
	var s Subject
	c := &TopicCounter{}
	s.Attach(c)

	s.PublishAll(JobStarted{ID: "1"}, nil, JobFailed{ID: "2"}, JobStarted{ID: "3"})

	if c.Counts["job.started"] != 2 || c.Counts["job.failed"] != 1 {
		t.Errorf("counts = %v, want 2 started and 1 failed", c.Counts)
	}
}

func TestPublishAllEmpty(t *testing.T) {
	var s Subject
	s.PublishAll() // must not panic
}

func TestPublishOrder(t *testing.T) {
	var s Subject
	var order []string
	s.Attach(observerFunc(func(Event) { order = append(order, "a") }))
	s.Attach(observerFunc(func(Event) { order = append(order, "b") }))

	s.Publish(JobStarted{})

	if !slices.Equal(order, []string{"a", "b"}) {
		t.Errorf("order = %v, want [a b]", order)
	}
}

type observerFunc func(Event)

func (f observerFunc) OnEvent(e Event) { f(e) }
