package uploadresume

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errStoreRejected = errors.New("object store rejected the part")

func parts(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("part-%d", i)
	}
	return out
}

func liveUpload() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func abortedUpload() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func expiredUpload() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

// storing models an object store that accepts every part it is handed, whether
// or not the caller still wants it.
func storing(_ context.CancelFunc, stored *[]string) PutPart {
	return func(_ context.Context, part string) error {
		*stored = append(*stored, part)
		return nil
	}
}

// abortingAtPart2 models the client aborting the upload while part-2 is in
// flight; that part is still stored durably.
func abortingAtPart2(abort context.CancelFunc, stored *[]string) PutPart {
	return func(_ context.Context, part string) error {
		*stored = append(*stored, part)
		if part == "part-2" {
			abort()
		}
		return nil
	}
}

func rejectingPart3(_ context.CancelFunc, stored *[]string) PutPart {
	return func(_ context.Context, part string) error {
		if part == "part-3" {
			return errStoreRejected
		}
		*stored = append(*stored, part)
		return nil
	}
}

func TestResumeUpload(t *testing.T) {
	cases := []struct {
		name         string
		upload       func() (context.Context, context.CancelFunc)
		parts        []string
		put          func(context.CancelFunc, *[]string) PutPart
		wantUploaded int
		wantErr      error
		wantStored   int
	}{
		{"all_parts", liveUpload, parts(5), storing, 5, nil, 5},
		{"no_parts_left", liveUpload, nil, storing, 0, nil, 0},
		{"already_aborted", abortedUpload, parts(5), storing, 0, context.Canceled, 0},
		{"upload_expired", expiredUpload, parts(5), storing, 0, context.DeadlineExceeded, 0},
		{"aborted_mid_upload", liveUpload, parts(5), abortingAtPart2, 3, context.Canceled, 3},
		{"store_rejects_a_part", liveUpload, parts(5), rejectingPart3, 3, errStoreRejected, 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.upload()
			defer cancel()

			var stored []string
			uploaded, err := ResumeUpload(ctx, tc.parts, tc.put(cancel, &stored))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ResumeUpload() error = %v, want %v", err, tc.wantErr)
			}
			if uploaded != tc.wantUploaded {
				t.Errorf("ResumeUpload() uploaded = %d, want %d", uploaded, tc.wantUploaded)
			}
			if len(stored) != tc.wantStored {
				t.Errorf("object store received %d parts (%v), want %d", len(stored), stored, tc.wantStored)
			}
		})
	}
}
