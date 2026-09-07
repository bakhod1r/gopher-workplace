package telemetrybatch

import (
	"reflect"
	"strconv"
	"testing"
)

func spanStream(spans ...string) <-chan string {
	ch := make(chan string, len(spans))
	for _, s := range spans {
		ch <- s
	}
	close(ch)
	return ch
}

func TestShipSpans(t *testing.T) {
	cases := []struct {
		name  string
		spans []string
		size  int
		want  [][]string
	}{
		{"trailing_partial", []string{"s1", "s2", "s3"}, 2, [][]string{{"s1", "s2"}, {"s3"}}},
		{"exact_fit", []string{"s1", "s2"}, 2, [][]string{{"s1", "s2"}}},
		{"single_partial_batch", []string{"s1"}, 5, [][]string{{"s1"}}},
		{"size_one", []string{"s1", "s2"}, 1, [][]string{{"s1"}, {"s2"}}},
		{"size_zero_means_one", []string{"s1"}, 0, [][]string{{"s1"}}},
		{"empty_stream", nil, 2, nil},
		{"two_full_one_partial", []string{"a", "b", "c", "d", "e"}, 2, [][]string{{"a", "b"}, {"c", "d"}, {"e"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ShipSpans(spanStream(tc.spans...), tc.size)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ShipSpans = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNoSpanIsLost(t *testing.T) {
	for _, size := range []int{2, 3, 4, 7} {
		var spans []string
		for i := 0; i < 10; i++ {
			spans = append(spans, "s"+strconv.Itoa(i))
		}

		shipped := ShipSpans(spanStream(spans...), size)

		var flat []string
		for _, batch := range shipped {
			flat = append(flat, batch...)
		}
		if !reflect.DeepEqual(flat, spans) {
			t.Errorf("size %d: shipped %v, want every span in order", size, flat)
		}
	}
}

func TestNoEmptyBatchIsShipped(t *testing.T) {
	for _, batch := range ShipSpans(spanStream("a", "b", "c", "d"), 2) {
		if len(batch) == 0 {
			t.Fatal("an empty batch was shipped")
		}
	}
}

func TestStreamingShutdown(t *testing.T) {
	spans := make(chan string)
	done := make(chan [][]string, 1)

	go func() { done <- ShipSpans(spans, 3) }()

	for i := 0; i < 4; i++ {
		spans <- "s" + strconv.Itoa(i)
	}
	close(spans) // the tracer shuts down mid-batch

	got := <-done
	want := [][]string{{"s0", "s1", "s2"}, {"s3"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ShipSpans = %v, want %v", got, want)
	}
}
