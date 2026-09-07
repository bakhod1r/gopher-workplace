package multipartabort

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errStore = errors.New("object store: 500 internal error")

func TestUploadObject(t *testing.T) {
	cases := []struct {
		name          string
		client        string // live | cancelled | expired
		parts         int
		failAt        int // 1-based part whose upload fails, 0 = never
		cancelAt      int // 1-based part after whose upload the client leaves, 0 = never
		completeFails bool
		wantUploaded  int
		wantErr       error
		wantCompletes int
		wantAborts    int
	}{
		{"uploads_and_completes", "live", 3, 0, 0, false, 3, nil, 1, 0},
		{"part_upload_fails", "live", 3, 2, 0, false, 1, errStore, 0, 1},
		{"client_leaves_mid_upload", "live", 3, 0, 2, false, 2, context.Canceled, 0, 1},
		{"completion_fails", "live", 3, 0, 0, true, 3, errStore, 1, 1},
		{"no_parts_to_upload", "live", 0, 0, 0, false, 0, nil, 0, 0},
		{"client_already_gone", "cancelled", 3, 0, 0, false, 0, context.Canceled, 0, 0},
		{"upload_budget_expired", "expired", 3, 0, 0, false, 0, context.DeadlineExceeded, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, disconnect := context.WithCancel(context.Background())
			defer disconnect()
			switch tc.client {
			case "cancelled":
				disconnect()
			case "expired":
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 0)
				defer stop()
			}

			uploaded := 0
			upload := func(uctx context.Context, part int) (string, error) {
				uploaded++
				if tc.failAt == part {
					return "", errStore
				}
				if tc.cancelAt == part {
					disconnect()
				}
				return fmt.Sprintf("etag-%d", part), nil
			}

			completes, completedETags := 0, 0
			complete := func(cctx context.Context, etags []string) error {
				completes++
				completedETags = len(etags)
				if tc.completeFails {
					return errStore
				}
				return nil
			}

			aborts := 0
			abortSawErr := error(nil)
			abortHadDeadline := false
			abort := func(actx context.Context) error {
				aborts++
				abortSawErr = actx.Err()
				_, abortHadDeadline = actx.Deadline()
				return nil
			}

			parts, err := UploadObject(ctx, tc.parts, upload, complete, abort, time.Hour)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("UploadObject() error = %v, want %v", err, tc.wantErr)
			}
			if parts != tc.wantUploaded {
				t.Errorf("UploadObject() parts = %d, want %d", parts, tc.wantUploaded)
			}
			if completes != tc.wantCompletes {
				t.Errorf("complete called %d times, want %d", completes, tc.wantCompletes)
			}
			if completes > 0 && completedETags != tc.wantUploaded {
				t.Errorf("complete received %d etags, want %d", completedETags, tc.wantUploaded)
			}
			if aborts != tc.wantAborts {
				t.Fatalf("abort called %d times, want %d", aborts, tc.wantAborts)
			}
			if aborts == 0 {
				return
			}
			if abortSawErr != nil {
				t.Errorf("abort context Err() = %v, want nil — cleanup must outlive the cancelled request", abortSawErr)
			}
			if !abortHadDeadline {
				t.Error("abort context carried no deadline, want the abort budget")
			}
		})
	}
}
