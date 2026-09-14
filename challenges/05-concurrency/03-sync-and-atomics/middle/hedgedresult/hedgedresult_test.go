package hedgedresult

import (
	"strconv"
	"sync"
	"testing"
)

type offer struct {
	replica string
	value   string
}

func TestRaceOffer(t *testing.T) {
	cases := []struct {
		name        string
		offers      []offer
		wantLast    bool
		wantReplica string
		wantValue   string
		wantDecided bool
		wantOffers  int64
		wantDropped int64
	}{
		{"first_wins", []offer{{"eu-1", "42"}}, true, "eu-1", "42", true, 1, 0},
		{"second_loses", []offer{{"eu-1", "42"}, {"us-1", "42"}}, false, "eu-1", "42", true, 2, 1},
		{"third_also_loses", []offer{{"eu-1", "a"}, {"us-1", "b"}, {"ap-1", "c"}}, false, "eu-1", "a", true, 3, 2},
		{"empty_replica_rejected", []offer{{"", "42"}}, false, "", "", false, 0, 0},
		{"empty_replica_then_real", []offer{{"", "x"}, {"eu-1", "42"}}, true, "eu-1", "42", true, 1, 0},
		{"empty_value_is_fine", []offer{{"eu-1", ""}}, true, "eu-1", "", true, 1, 0},
		{"no_offers", nil, false, "", "", false, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRace()
			var ok bool
			for _, o := range tc.offers {
				ok = r.Offer(o.replica, o.value)
			}
			if len(tc.offers) > 0 && ok != tc.wantLast {
				t.Errorf("last Offer = %v, want %v", ok, tc.wantLast)
			}
			if got := r.Decided(); got != tc.wantDecided {
				t.Errorf("Decided() = %v, want %v", got, tc.wantDecided)
			}
			res, found := r.Winner()
			if found != tc.wantDecided {
				t.Errorf("Winner() found = %v, want %v", found, tc.wantDecided)
			}
			if res.Replica != tc.wantReplica || res.Value != tc.wantValue {
				t.Errorf("Winner() = %+v, want replica %q value %q", res, tc.wantReplica, tc.wantValue)
			}
			if got := r.Offers(); got != tc.wantOffers {
				t.Errorf("Offers() = %d, want %d", got, tc.wantOffers)
			}
			if got := r.Dropped(); got != tc.wantDropped {
				t.Errorf("Dropped() = %d, want %d", got, tc.wantDropped)
			}
		})
	}
}

func TestRaceWinnerIsStable(t *testing.T) {
	r := NewRace()
	if !r.Offer("eu-1", "first") {
		t.Fatal("first Offer = false, want true")
	}
	for i := 0; i < 20; i++ {
		if r.Offer("late-"+strconv.Itoa(i), "late") {
			t.Fatalf("late offer %d won the race", i)
		}
	}
	res, ok := r.Winner()
	if !ok || res.Replica != "eu-1" || res.Value != "first" {
		t.Errorf("Winner() = %+v, %v; want the first answer", res, ok)
	}
	if got := r.Dropped(); got != 20 {
		t.Errorf("Dropped() = %d, want 20", got)
	}
}

func TestRaceWinnerIsACopy(t *testing.T) {
	r := NewRace()
	r.Offer("eu-1", "42")

	res, _ := r.Winner()
	res.Value = "tampered"
	res.Replica = "attacker"

	again, ok := r.Winner()
	if !ok || again.Value != "42" || again.Replica != "eu-1" {
		t.Errorf("Winner() = %+v after mutating a returned copy, want the original", again)
	}
}

// TestRaceExactlyOneWinner is the real test: many replicas answer at the same
// instant and exactly one Offer may report true.
func TestRaceExactlyOneWinner(t *testing.T) {
	const workers = 64
	r := NewRace()

	start := make(chan struct{})
	won := make([]bool, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			replica := "replica-" + strconv.Itoa(i)
			<-start
			won[i] = r.Offer(replica, "value-"+strconv.Itoa(i))
		}(i)
	}
	close(start)
	wg.Wait()

	winners := 0
	winnerIdx := -1
	for i, w := range won {
		if w {
			winners++
			winnerIdx = i
		}
	}
	if winners != 1 {
		t.Fatalf("%d offers reported winning, want exactly 1", winners)
	}

	res, ok := r.Winner()
	if !ok {
		t.Fatal("Winner() reported no result")
	}
	wantReplica := "replica-" + strconv.Itoa(winnerIdx)
	if res.Replica != wantReplica {
		t.Errorf("Winner().Replica = %q, want %q", res.Replica, wantReplica)
	}
	if res.Value != "value-"+strconv.Itoa(winnerIdx) {
		t.Errorf("Winner().Value = %q, does not match the winning replica", res.Value)
	}
	if got := r.Offers(); got != workers {
		t.Errorf("Offers() = %d, want %d", got, workers)
	}
	if got := r.Dropped(); got != workers-1 {
		t.Errorf("Dropped() = %d, want %d", got, workers-1)
	}
}

// TestRaceReadersSeeAConsistentWinner has readers polling while offers land.
// A reader must never see a half-written result.
func TestRaceReadersSeeAConsistentWinner(t *testing.T) {
	const offerers, readers = 32, 32
	r := NewRace()

	start := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(offerers)
	for i := 0; i < offerers; i++ {
		go func(i int) {
			defer wg.Done()
			id := strconv.Itoa(i)
			<-start
			r.Offer("replica-"+id, "value-"+id)
		}(i)
	}

	wg.Add(readers)
	for c := 0; c < readers; c++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 100; i++ {
				res, ok := r.Winner()
				if !ok {
					continue
				}
				// The replica and value are written together or not at all.
				want := "value-" + res.Replica[len("replica-"):]
				if res.Value != want {
					t.Errorf("torn result: %+v", res)
					return
				}
			}
		}()
	}

	close(start)
	wg.Wait()

	if !r.Decided() {
		t.Error("Decided() = false after 32 offers")
	}
	if got := r.Offers(); got != offerers {
		t.Errorf("Offers() = %d, want %d", got, offerers)
	}
}
