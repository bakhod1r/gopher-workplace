package receiptteesplit

import (
	"reflect"
	"strconv"
	"testing"
)

func archive(r string) string { return "arch:" + r }
func score(r string) string   { return "score:" + r }

func closedDone() chan struct{} {
	done := make(chan struct{})
	close(done)
	return done
}

func TestSplitReceipts(t *testing.T) {
	open := make(chan struct{})
	defer close(open)

	cases := []struct {
		name      string
		done      <-chan struct{}
		receipts  []string
		wantArch  []string
		wantScore []string
	}{
		{"two_receipts", open, []string{"r1", "r2"},
			[]string{"arch:r1", "arch:r2"}, []string{"score:r1", "score:r2"}},
		{"single_receipt", open, []string{"r9"},
			[]string{"arch:r9"}, []string{"score:r9"}},
		{"order_preserved", open, []string{"z", "a", "m"},
			[]string{"arch:z", "arch:a", "arch:m"}, []string{"score:z", "score:a", "score:m"}},
		{"empty_till", open, nil, []string{}, []string{}},
		{"register_closed", closedDone(), []string{"r1", "r2"}, []string{}, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotArch, gotScore := SplitReceipts(tc.done, tc.receipts, archive, score)
			if !reflect.DeepEqual(gotArch, tc.wantArch) {
				t.Errorf("archive = %v, want %v", gotArch, tc.wantArch)
			}
			if !reflect.DeepEqual(gotScore, tc.wantScore) {
				t.Errorf("analytics = %v, want %v", gotScore, tc.wantScore)
			}
		})
	}
}

func TestSplitReceiptsBothConsumersSeeEveryReceipt(t *testing.T) {
	const n = 500
	receipts := make([]string, n)
	for i := range receipts {
		receipts[i] = "r" + strconv.Itoa(i)
	}

	open := make(chan struct{})
	defer close(open)

	gotArch, gotScore := SplitReceipts(open, receipts, archive, score)
	if len(gotArch) != n || len(gotScore) != n {
		t.Fatalf("archive=%d analytics=%d, want %d each", len(gotArch), len(gotScore), n)
	}
	for i := range receipts {
		if gotArch[i] != archive(receipts[i]) {
			t.Fatalf("archive[%d] = %q, want %q", i, gotArch[i], archive(receipts[i]))
		}
		if gotScore[i] != score(receipts[i]) {
			t.Fatalf("analytics[%d] = %q, want %q", i, gotScore[i], score(receipts[i]))
		}
	}
}
