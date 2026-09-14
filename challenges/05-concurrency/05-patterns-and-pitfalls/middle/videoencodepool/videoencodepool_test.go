package videoencodepool

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var errEncode = errors.New("unreadable source clip")

// encode fails for any clip whose name starts with "bad".
func encode(clip string) (string, error) {
	if strings.HasPrefix(clip, "bad") {
		return "", errEncode
	}
	return clip + ".h264", nil
}

func ok(clip string) EncodeOutcome {
	return EncodeOutcome{Clip: clip, Profile: clip + ".h264"}
}

func failed(clip string) EncodeOutcome {
	return EncodeOutcome{Clip: clip, Err: errEncode}
}

func TestEncodeClips(t *testing.T) {
	cases := []struct {
		name    string
		clips   []string
		workers int
		want    []EncodeOutcome
	}{
		{"one_of_each", []string{"a", "bad-b"}, 2, []EncodeOutcome{ok("a"), failed("bad-b")}},
		{"queue_order_kept", []string{"z", "a", "m"}, 3, []EncodeOutcome{ok("z"), ok("a"), ok("m")}},
		{"single_worker", []string{"p", "q"}, 1, []EncodeOutcome{ok("p"), ok("q")}},
		{"worker_count_floored", []string{"solo"}, 0, []EncodeOutcome{ok("solo")}},
		{"all_unreadable", []string{"bad-1", "bad-2"}, 2, []EncodeOutcome{failed("bad-1"), failed("bad-2")}},
		{"empty_queue", nil, 4, []EncodeOutcome{}},
		{"more_workers_than_clips", []string{"a", "b"}, 16, []EncodeOutcome{ok("a"), ok("b")}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := EncodeClips(tc.clips, tc.workers, encode)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("EncodeClips() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestEncodeClipsEncodesEveryClipOnce(t *testing.T) {
	const n = 500
	clips := make([]string, n)
	for i := range clips {
		clips[i] = "clip-" + strconv.Itoa(i)
		if i%7 == 0 {
			clips[i] = "bad-" + strconv.Itoa(i)
		}
	}

	var calls atomic.Int64
	got := EncodeClips(clips, 6, func(clip string) (string, error) {
		calls.Add(1)
		return encode(clip)
	})

	if calls.Load() != int64(n) {
		t.Fatalf("encode called %d times, want %d", calls.Load(), n)
	}
	if len(got) != n {
		t.Fatalf("got %d outcomes, want %d", len(got), n)
	}
	for i, out := range got {
		if out.Clip != clips[i] {
			t.Fatalf("outcome[%d].Clip = %q, want %q", i, out.Clip, clips[i])
		}
		if strings.HasPrefix(clips[i], "bad") {
			if !errors.Is(out.Err, errEncode) {
				t.Fatalf("outcome[%d].Err = %v, want %v", i, out.Err, errEncode)
			}
			continue
		}
		if out.Err != nil || out.Profile != clips[i]+".h264" {
			t.Fatalf("outcome[%d] = %+v, want a clean encode", i, out)
		}
	}
}
