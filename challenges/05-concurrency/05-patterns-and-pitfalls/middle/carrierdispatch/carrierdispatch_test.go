package carrierdispatch

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
)

var errSend = errors.New("gateway rejected message")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// send fails for any body starting with "bad".
func send(_ context.Context, m Message) (string, error) {
	if strings.HasPrefix(m.Body, "bad") {
		return "", errSend
	}
	return m.Carrier + "/" + m.Body, nil
}

func outbox(pairs ...string) []Message {
	out := make([]Message, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, Message{Carrier: pairs[i], Body: pairs[i+1]})
	}
	return out
}

func TestDispatchByCarrier(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name    string
		ctx     context.Context
		outbox  []Message
		want    map[string][]string
		wantErr error
	}{
		{"two_carriers", live, outbox("att", "a", "tmo", "b", "att", "c"),
			map[string][]string{"att": {"att/a", "att/c"}, "tmo": {"tmo/b"}}, nil},
		{"single_carrier_keeps_order", live, outbox("att", "p1", "att", "p2", "att", "p3"),
			map[string][]string{"att": {"att/p1", "att/p2", "att/p3"}}, nil},
		{"one_message_each", live, outbox("att", "a", "tmo", "b", "vzw", "c"),
			map[string][]string{"att": {"att/a"}, "tmo": {"tmo/b"}, "vzw": {"vzw/c"}}, nil},
		{"single_message", live, outbox("att", "solo"),
			map[string][]string{"att": {"att/solo"}}, nil},
		{"gateway_rejection", live, outbox("att", "a", "tmo", "bad-x"), nil, errSend},
		{"empty_outbox", live, nil, nil, nil},
		{"campaign_cancelled", cancelled(), outbox("att", "a"), nil, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DispatchByCarrier(tc.ctx, tc.outbox, send)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("DispatchByCarrier() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if got != nil {
					t.Fatalf("DispatchByCarrier() = %v, want nil map on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("DispatchByCarrier() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDispatchByCarrierSerialisesPerCarrier(t *testing.T) {
	const carriers, perCarrier = 6, 100

	names := make([]string, carriers)
	for c := range names {
		names[c] = "carrier-" + strconv.Itoa(c)
	}

	var box []Message
	for i := 0; i < perCarrier; i++ {
		for _, name := range names {
			box = append(box, Message{Carrier: name, Body: "m" + strconv.Itoa(i)})
		}
	}

	var mu sync.Mutex
	inFlight := map[string]int{}
	order := map[string][]string{}

	got, err := DispatchByCarrier(context.Background(), box, func(ctx context.Context, m Message) (string, error) {
		mu.Lock()
		inFlight[m.Carrier]++
		overlap := inFlight[m.Carrier]
		order[m.Carrier] = append(order[m.Carrier], m.Body)
		mu.Unlock()

		if overlap > 1 {
			mu.Lock()
			inFlight[m.Carrier]--
			mu.Unlock()
			return "", errors.New("two sends in flight for " + m.Carrier)
		}

		mu.Lock()
		inFlight[m.Carrier]--
		mu.Unlock()
		return send(ctx, m)
	})
	if err != nil {
		t.Fatalf("DispatchByCarrier() error = %v", err)
	}
	if len(got) != carriers {
		t.Fatalf("got %d carriers, want %d", len(got), carriers)
	}

	for _, name := range names {
		if len(got[name]) != perCarrier {
			t.Fatalf("carrier %q got %d receipts, want %d", name, len(got[name]), perCarrier)
		}
		for i, body := range order[name] {
			if want := "m" + strconv.Itoa(i); body != want {
				t.Fatalf("carrier %q sent %q at position %d, want %q — outbox order must hold", name, body, i, want)
			}
		}
	}
}
