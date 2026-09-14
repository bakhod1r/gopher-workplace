package auditbroadcast

import (
	"reflect"
	"strconv"
	"testing"
)

// ship runs ShipRecords against a roomy sink and reports a panic as a failure.
func ship(t *testing.T, records []string) []string {
	t.Helper()

	sink := make(chan string, len(records)+1)
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("ShipRecords panicked: %v", r)
			}
		}()
		ShipRecords(records, sink)
	}()

	var got []string
	for r := range sink {
		got = append(got, r)
	}
	return got
}

func TestShipRecords(t *testing.T) {
	cases := []struct {
		name    string
		records []string
		want    []string
	}{
		{"no_sentinel", []string{"r1", "r2"}, []string{"r1", "r2"}},
		{"sentinel_in_the_middle", []string{"r1", EndOfStream, "r2"}, []string{"r1"}},
		{"sentinel_first", []string{EndOfStream, "r1"}, nil},
		{"sentinel_last", []string{"r1", "r2", EndOfStream}, []string{"r1", "r2"}},
		{"empty_page", nil, nil},
		{"two_sentinels", []string{"r1", EndOfStream, EndOfStream}, []string{"r1"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ship(t, tc.records)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("sink = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSinkIsClosedExactlyOnce(t *testing.T) {
	sink := make(chan string, 8)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ShipRecords panicked: %v", r)
		}
	}()
	ShipRecords([]string{"r1", EndOfStream, "r2", "r3"}, sink)

	for range sink {
	}
	if _, open := <-sink; open {
		t.Error("sink was not closed")
	}
}

func TestConsumerRangesToCompletion(t *testing.T) {
	sink := make(chan string, 16)
	done := make(chan []string, 1)

	go func() {
		var got []string
		for r := range sink {
			got = append(got, r)
		}
		done <- got
	}()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ShipRecords panicked: %v", r)
		}
	}()

	var records []string
	for i := 0; i < 5; i++ {
		records = append(records, "r"+strconv.Itoa(i))
	}
	records = append(records, EndOfStream, "next-shipment")
	ShipRecords(records, sink)

	got := <-done
	if len(got) != 5 {
		t.Errorf("consumer saw %v, want the 5 records before the sentinel", got)
	}
}
