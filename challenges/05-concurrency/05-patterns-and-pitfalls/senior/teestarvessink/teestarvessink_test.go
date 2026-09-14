package teestarvessink

import (
	"reflect"
	"strconv"
	"testing"
	"time"
)

func archive(r string) string { return "arch:" + r }
func score(r string) string   { return "score:" + r }

// split runs SplitReceipts with a bound so a wedged tee fails the test instead
// of hanging until the timeout kills the binary.
func split(t *testing.T, receipts []string) ([]string, []string) {
	t.Helper()

	var gotArch, gotScore []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		gotArch, gotScore = SplitReceipts(receipts, archive, score)
	}()

	select {
	case <-done:
		return gotArch, gotScore
	case <-time.After(5 * time.Second):
		t.Fatal("SplitReceipts did not return within 5s")
		return nil, nil
	}
}

func TestSplitReceipts(t *testing.T) {
	cases := []struct {
		name      string
		receipts  []string
		wantArch  []string
		wantScore []string
	}{
		{"two_receipts", []string{"r1", "r2"},
			[]string{"arch:r1", "arch:r2"}, []string{"score:r1", "score:r2"}},
		{"single_receipt", []string{"r9"}, []string{"arch:r9"}, []string{"score:r9"}},
		{"order_preserved", []string{"z", "a", "m"},
			[]string{"arch:z", "arch:a", "arch:m"}, []string{"score:z", "score:a", "score:m"}},
		{"empty_till", nil, []string{}, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotArch, gotScore := split(t, tc.receipts)
			if !reflect.DeepEqual(gotArch, tc.wantArch) {
				t.Errorf("archive = %v, want %v", gotArch, tc.wantArch)
			}
			if !reflect.DeepEqual(gotScore, tc.wantScore) {
				t.Errorf("analytics = %v, want %v", gotScore, tc.wantScore)
			}
		})
	}
}

// TestSplitReceiptsFeedsBothConsumers is the load case: both consumers must
// see every receipt exactly once, whichever of them happens to be ready first.
func TestSplitReceiptsFeedsBothConsumers(t *testing.T) {
	const n = 400

	receipts := make([]string, n)
	wantArch := make([]string, n)
	wantScore := make([]string, n)
	for i := range receipts {
		receipts[i] = "r" + strconv.Itoa(i)
		wantArch[i] = archive(receipts[i])
		wantScore[i] = score(receipts[i])
	}

	gotArch, gotScore := split(t, receipts)
	if !reflect.DeepEqual(gotArch, wantArch) {
		t.Fatalf("archive received %d receipts, want %d with none missing or duplicated", len(gotArch), n)
	}
	if !reflect.DeepEqual(gotScore, wantScore) {
		t.Fatalf("analytics received %d receipts, want %d with none missing or duplicated", len(gotScore), n)
	}
}
