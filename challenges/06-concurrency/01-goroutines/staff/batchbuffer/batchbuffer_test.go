package batchbuffer

import (
	"fmt"
	"testing"
)

func accounts(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("acct-%08d", i)
	}
	return out
}

func check(t *testing.T, got []string, in []string) {
	t.Helper()
	if len(got) != len(in) {
		t.Fatalf("rendered %d lines, want %d", len(got), len(in))
	}
	wrong := 0
	first := ""
	for i, account := range in {
		want := "statement:" + account
		if got[i] != want {
			if wrong == 0 {
				first = fmt.Sprintf("lines[%d] = %q, want %q", i, got[i], want)
			}
			wrong++
		}
	}
	if wrong != 0 {
		t.Fatalf("%d of %d lines are corrupted; first: %s", wrong, len(in), first)
	}
}

func TestRenderStatements(t *testing.T) {
	cases := []struct {
		name     string
		accounts []string
		workers  int
	}{
		{"empty", nil, 4},
		{"no_workers", accounts(4), 0},
		{"single_account", accounts(1), 4},
		{"single_worker", accounts(64), 1},
		{"more_workers_than_accounts", accounts(3), 16},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RenderStatements(tc.accounts, tc.workers)
			if tc.workers <= 0 {
				if got != nil {
					t.Fatalf("RenderStatements() = %v, want nil", got)
				}
				return
			}
			check(t, got, tc.accounts)
		})
	}
}

// TestRenderStatementsUnderLoad is the graded constraint: the nightly batch is
// rendered by many workers at once and every line must still be exactly its own
// account's. A scratch buffer shared between workers is written by all of them
// at the same address.
func TestRenderStatementsUnderLoad(t *testing.T) {
	const n = 200_000
	in := accounts(n)

	for _, workers := range []int{2, 8, 32} {
		check(t, RenderStatements(in, workers), in)
	}
}
