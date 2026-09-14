package pendingacks

import "testing"

const (
	messageCount = 100_000
	payloadSize  = 128
	maxPending   = 64
)

func payload() []byte { return make([]byte, payloadSize) }

func TestPublisherPendingSet(t *testing.T) {
	cases := []struct {
		name        string
		publish     int
		ack         int
		nackThenAck bool
		wantPending int
		wantResent  int
	}{
		{"published_and_acked", 4, 4, false, 0, 0},
		{"one_still_in_flight", 4, 3, false, 1, 0},
		{"nothing_published", 0, 0, false, 0, 0},
		{"nacked_then_acked", 4, 4, true, 0, 4},
		{"acked_twice", 1, 1, false, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewPublisher()
			sends := 0
			send := func(int, []byte) { sends++ }

			for i := 0; i < tc.publish; i++ {
				p.Publish(i, payload(), send)
			}
			if tc.nackThenAck {
				for i := 0; i < tc.publish; i++ {
					p.Nack(i, send)
				}
			}
			for i := 0; i < tc.ack; i++ {
				p.Ack(i)
			}
			if tc.name == "acked_twice" {
				p.Ack(0)
			}

			if got := p.Pending(); got != tc.wantPending {
				t.Fatalf("Pending() = %d, want %d — acknowledged payloads are still held", got, tc.wantPending)
			}
			if _, resent := p.Counts(); resent != tc.wantResent {
				t.Errorf("resent = %d, want %d", resent, tc.wantResent)
			}
		})
	}
}

// TestPublisherSteadyState is the load case: a publisher that acknowledges as
// it goes must hold a bounded set, not the whole stream.
func TestPublisherSteadyState(t *testing.T) {
	p := NewPublisher()
	send := func(int, []byte) {}

	peak := 0
	inFlight := make([]int, 0, maxPending)

	for i := 0; i < messageCount; i++ {
		p.Publish(i, payload(), send)
		inFlight = append(inFlight, i)

		if len(inFlight) == maxPending {
			for _, id := range inFlight {
				p.Ack(id)
			}
			inFlight = inFlight[:0]
		}
		if n := p.Pending(); n > peak {
			peak = n
		}
	}
	for _, id := range inFlight {
		p.Ack(id)
	}

	if peak > maxPending {
		t.Fatalf("peak pending set = %d payloads, want at most %d — the publisher retains every message it ever sent", peak, maxPending)
	}
	if got := p.Pending(); got != 0 {
		t.Fatalf("Pending() = %d after every message was acknowledged, want 0", got)
	}
	if sent, _ := p.Counts(); sent != messageCount {
		t.Errorf("sent = %d, want %d", sent, messageCount)
	}
}
