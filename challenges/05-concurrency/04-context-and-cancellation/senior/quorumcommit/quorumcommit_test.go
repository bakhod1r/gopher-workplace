package quorumcommit

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errReplicaDown = errors.New("replica down")

// followers builds a replica set where the indexes in down refuse the commit.
// Every replica reports its context error first, like a real client.
func followers(n int, down map[int]bool, seen *[]int, deadlines *int) []Replica {
	out := make([]Replica, n)
	for i := range out {
		out[i] = func(ctx context.Context, index int) error {
			*seen = append(*seen, index)
			if _, ok := ctx.Deadline(); ok {
				*deadlines++
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if down[index] {
				return errReplicaDown
			}
			return nil
		}
	}
	return out
}

func leaderCtx() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func steppedDownCtx() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func TestCommitQuorum(t *testing.T) {
	cases := []struct {
		name      string
		leader    func() (context.Context, context.CancelFunc)
		replicas  int
		down      map[int]bool
		wantAcks  int
		wantErr   error
		wantCalls int
	}{
		{"healthy_quorum", leaderCtx, 3, nil, 2, nil, 2},
		{"first_follower_down", leaderCtx, 3, map[int]bool{0: true}, 2, nil, 3},
		{"quorum_lost", leaderCtx, 3, map[int]bool{1: true, 2: true}, 1, ErrQuorumLost, 3},
		{"five_replicas", leaderCtx, 5, map[int]bool{0: true, 2: true}, 3, nil, 5},
		{"no_replicas", leaderCtx, 0, nil, 0, ErrNoReplicas, 0},
		{"leader_stepped_down", steppedDownCtx, 3, nil, 0, context.Canceled, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.leader()
			defer cancel()

			var seen []int
			deadlines := 0
			acks, err := CommitQuorum(ctx, followers(tc.replicas, tc.down, &seen, &deadlines), time.Hour)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("CommitQuorum() error = %v, want %v", err, tc.wantErr)
			}
			if acks != tc.wantAcks {
				t.Errorf("CommitQuorum() acks = %d, want %d", acks, tc.wantAcks)
			}
			if len(seen) != tc.wantCalls {
				t.Errorf("replicas called %d times (%v), want %d", len(seen), seen, tc.wantCalls)
			}
			if deadlines != len(seen) {
				t.Errorf("%d of %d replicas saw a sub-deadline, want all of them", deadlines, len(seen))
			}
		})
	}
}
