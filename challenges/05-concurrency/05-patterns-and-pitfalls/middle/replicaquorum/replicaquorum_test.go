package replicaquorum

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var errReplica = errors.New("replica refused write")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// write acknowledges on "ok-*" replicas, refuses on "dead-*" replicas, and
// hangs on "slow-*" replicas until the shared context is cancelled.
func write(ctx context.Context, replica, record string) error {
	switch {
	case strings.HasPrefix(replica, "ok-"):
		return nil
	case strings.HasPrefix(replica, "slow-"):
		<-ctx.Done()
		return ctx.Err()
	default:
		return errReplica
	}
}

func TestWriteQuorum(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name     string
		ctx      context.Context
		replicas []string
		quorum   int
		want     []string
		wantErr  error
	}{
		{"quorum_without_the_slow_node", live, []string{"ok-a", "ok-b", "slow-c"}, 2,
			[]string{"ok-a", "ok-b"}, nil},
		{"quorum_despite_a_dead_node", live, []string{"ok-a", "dead-b", "ok-c"}, 2,
			[]string{"ok-a", "ok-c"}, nil},
		{"single_replica", live, []string{"ok-only"}, 1, []string{"ok-only"}, nil},
		{"quorum_floored", live, []string{"ok-a", "slow-b"}, 0, []string{"ok-a"}, nil},
		{"whole_set_required", live, []string{"ok-a", "ok-b", "ok-c"}, 3,
			[]string{"ok-a", "ok-b", "ok-c"}, nil},
		{"too_few_acks", live, []string{"ok-a", "dead-b"}, 2, nil, ErrQuorumNotReached},
		{"quorum_above_replica_count", live, []string{"ok-a"}, 4, nil, ErrQuorumNotReached},
		{"no_replicas", live, nil, 1, nil, ErrQuorumNotReached},
		{"client_gave_up", cancelled(), []string{"ok-a"}, 1, nil, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := WriteQuorum(tc.ctx, "rec-1", tc.replicas, tc.quorum, write)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("WriteQuorum() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if got != nil {
					t.Fatalf("WriteQuorum() = %v, want nil acks on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("WriteQuorum() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWriteQuorumDoesNotWaitForStragglers(t *testing.T) {
	// Every straggler blocks until the shared context is cancelled. If quorum
	// does not cancel them, this test never returns.
	replicas := []string{"slow-1", "ok-a", "slow-2", "ok-b", "slow-3"}

	got, err := WriteQuorum(context.Background(), "rec-1", replicas, 2, write)
	if err != nil {
		t.Fatalf("WriteQuorum() error = %v", err)
	}
	if !reflect.DeepEqual(got, []string{"ok-a", "ok-b"}) {
		t.Errorf("WriteQuorum() = %v, want [ok-a ok-b]", got)
	}
}

func TestWriteQuorumTriesEveryReplicaWhenQuorumIsMissed(t *testing.T) {
	const n = 60
	replicas := make([]string, n)
	for i := range replicas {
		replicas[i] = "dead-" + strconv.Itoa(i)
	}

	var calls atomic.Int64
	_, err := WriteQuorum(context.Background(), "rec-1", replicas, 2, func(ctx context.Context, replica, record string) error {
		calls.Add(1)
		return write(ctx, replica, record)
	})
	if !errors.Is(err, ErrQuorumNotReached) {
		t.Fatalf("WriteQuorum() error = %v, want %v", err, ErrQuorumNotReached)
	}
	if calls.Load() != n {
		t.Errorf("write called %d times, want %d", calls.Load(), n)
	}
}
