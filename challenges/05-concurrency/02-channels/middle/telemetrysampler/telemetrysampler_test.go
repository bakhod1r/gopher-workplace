package telemetrysampler

import (
	"reflect"
	"strconv"
	"testing"
)

func feed(spans ...string) <-chan string {
	ch := make(chan string, len(spans))
	for _, s := range spans {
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

func TestSampleEvery(t *testing.T) {
	five := []string{"s1", "s2", "s3", "s4", "s5"}

	cases := []struct {
		name  string
		spans []string
		n     int
		want  []string
	}{
		{"every_second", five, 2, []string{"s1", "s3", "s5"}},
		{"every_third", []string{"s1", "s2", "s3"}, 3, []string{"s1"}},
		{"keep_all", []string{"s1", "s2"}, 1, []string{"s1", "s2"}},
		{"zero_keeps_all", []string{"s1", "s2"}, 0, []string{"s1", "s2"}},
		{"negative_keeps_all", []string{"s1"}, -5, []string{"s1"}},
		{"n_larger_than_stream", five, 99, []string{"s1"}},
		{"empty_stream", nil, 2, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := drain(SampleEvery(feed(tc.spans...), tc.n))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("sampled = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOutputIsClosed(t *testing.T) {
	out := SampleEvery(feed("s1", "s2"), 2)
	drain(out)
	if _, ok := <-out; ok {
		t.Error("output channel was not closed after the input drained")
	}
}

func TestSamplingRateOverALongStream(t *testing.T) {
	var spans []string
	for i := 0; i < 1000; i++ {
		spans = append(spans, "s"+strconv.Itoa(i))
	}
	got := drain(SampleEvery(feed(spans...), 10))
	if len(got) != 100 {
		t.Fatalf("kept %d spans, want 100", len(got))
	}
	for i, s := range got {
		if want := "s" + strconv.Itoa(i*10); s != want {
			t.Fatalf("kept[%d] = %q, want %q", i, s, want)
		}
	}
}

func TestDroppedSpansDoNotBlockTheProducer(t *testing.T) {
	spans := make(chan string)
	out := SampleEvery(spans, 3)

	go func() {
		for i := 1; i <= 6; i++ {
			spans <- "s" + strconv.Itoa(i)
		}
		close(spans)
	}()

	// s1 is kept; s2 and s3 must be dropped without a consumer receiving them.
	if first := <-out; first != "s1" {
		t.Fatalf("first = %q, want s1", first)
	}
	if second := <-out; second != "s4" {
		t.Fatalf("second = %q, want s4", second)
	}
	if rest := drain(out); rest != nil {
		t.Errorf("rest = %v, want nothing more", rest)
	}
}
