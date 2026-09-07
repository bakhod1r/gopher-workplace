package stockreplenish

import (
	"reflect"
	"strings"
	"testing"
)

func feed(skus ...string) <-chan string {
	ch := make(chan string, len(skus))
	for _, s := range skus {
		ch <- s
	}
	close(ch)
	return ch
}

func drain(ch <-chan string) []string {
	var got []string
	for s := range ch {
		got = append(got, s)
	}
	return got
}

func prefix(p string) func(string) string {
	return func(s string) string { return p + s }
}

func TestReplenishPipeline(t *testing.T) {
	cases := []struct {
		name   string
		skus   []string
		stages []func(string) string
		want   []string
	}{
		{"single_stage", []string{"a", "b"}, []func(string) string{strings.ToUpper}, []string{"A", "B"}},
		{"two_stages_in_order", []string{"a"}, []func(string) string{strings.ToUpper, prefix("x")}, []string{"xA"}},
		{"stage_order_matters", []string{"a"}, []func(string) string{prefix("x"), strings.ToUpper}, []string{"XA"}},
		{"no_stages_forwards", []string{"a", "b"}, nil, []string{"a", "b"}},
		{"empty_input", nil, []func(string) string{strings.ToUpper}, nil},
		{"three_stages", []string{"a"}, []func(string) string{prefix("1"), prefix("2"), prefix("3")}, []string{"321a"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := drain(ReplenishPipeline(feed(tc.skus...), tc.stages...))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("pipeline = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOrderIsPreserved(t *testing.T) {
	skus := make([]string, 0, 100)
	for i := 0; i < 100; i++ {
		skus = append(skus, strings.Repeat("s", i%9)+string(rune('a'+i%26)))
	}
	got := drain(ReplenishPipeline(feed(skus...), prefix("p"), strings.ToUpper))
	if len(got) != len(skus) {
		t.Fatalf("len = %d, want %d", len(got), len(skus))
	}
	for i, s := range skus {
		if want := strings.ToUpper("p" + s); got[i] != want {
			t.Fatalf("out[%d] = %q, want %q", i, got[i], want)
		}
	}
}

func TestOutputIsClosed(t *testing.T) {
	out := ReplenishPipeline(feed("a"), strings.ToUpper)
	drain(out)
	if _, ok := <-out; ok {
		t.Error("output channel was not closed")
	}
}

func TestReturnedChannelIsNotTheInput(t *testing.T) {
	in := make(chan string)
	out := ReplenishPipeline(in)

	go func() {
		in <- "a"
		close(in)
	}()

	if got := drain(out); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("pipeline = %v, want [a]", got)
	}
}

func TestStagesRunConcurrently(t *testing.T) {
	in := make(chan string)
	entered := make(chan struct{}, 1)
	release := make(chan struct{})

	slow := func(s string) string {
		entered <- struct{}{}
		<-release
		return s
	}

	out := ReplenishPipeline(in, slow, strings.ToUpper)

	go func() {
		in <- "a"
		in <- "b" // must be accepted while "a" is still inside the slow stage
		close(in)
	}()

	<-entered
	close(release)

	if got := drain(out); !reflect.DeepEqual(got, []string{"A", "B"}) {
		t.Errorf("pipeline = %v, want [A B]", got)
	}
}
