package mirrordownload

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var errMirror = errors.New("mirror returned 404")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// fetch serves "ok-*" mirrors immediately, fails "dead-*" mirrors, and makes
// "slow-*" mirrors hang until the shared context is cancelled.
func fetch(ctx context.Context, mirror, artifact string) (int, error) {
	switch {
	case strings.HasPrefix(mirror, "ok-"):
		return len(mirror) * 10, nil
	case strings.HasPrefix(mirror, "slow-"):
		<-ctx.Done()
		return 0, ctx.Err()
	default:
		return 0, errMirror
	}
}

func TestFetchArtifact(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name    string
		ctx     context.Context
		mirrors []string
		limit   int
		want    ArtifactCopy
		wantErr error
	}{
		{"winner_beside_slow_mirror", live, []string{"slow-a", "ok-b"}, 2,
			ArtifactCopy{Mirror: "ok-b", Bytes: 40}, nil},
		{"winner_after_failures", live, []string{"dead-a", "dead-b", "ok-c"}, 2,
			ArtifactCopy{Mirror: "ok-c", Bytes: 40}, nil},
		{"single_mirror", live, []string{"ok-only"}, 1,
			ArtifactCopy{Mirror: "ok-only", Bytes: 70}, nil},
		{"limit_floored", live, []string{"dead-a", "ok-b"}, 0,
			ArtifactCopy{Mirror: "ok-b", Bytes: 40}, nil},
		{"every_mirror_dead", live, []string{"dead-a", "dead-b"}, 2,
			ArtifactCopy{}, ErrAllMirrorsFailed},
		{"no_mirrors_configured", live, nil, 2, ArtifactCopy{}, ErrAllMirrorsFailed},
		{"build_cancelled", cancelled(), []string{"ok-a"}, 2, ArtifactCopy{}, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := FetchArtifact(tc.ctx, "go.tar", tc.mirrors, tc.limit, fetch)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("FetchArtifact() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("FetchArtifact() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestFetchArtifactCancelsSlowMirrors(t *testing.T) {
	// Every slow mirror blocks until the shared context is cancelled. If the
	// winner does not cancel them, this test never returns.
	mirrors := []string{"slow-1", "slow-2", "slow-3", "ok-fast", "slow-4"}

	got, err := FetchArtifact(context.Background(), "go.tar", mirrors, 5, fetch)
	if err != nil {
		t.Fatalf("FetchArtifact() error = %v", err)
	}
	if got.Mirror != "ok-fast" {
		t.Errorf("winner = %q, want %q", got.Mirror, "ok-fast")
	}
}

func TestFetchArtifactRespectsConnectionBudget(t *testing.T) {
	const n, limit = 120, 4

	mirrors := make([]string, n)
	for i := range mirrors {
		mirrors[i] = "dead-" + strconv.Itoa(i)
	}

	var live, peak atomic.Int64
	_, err := FetchArtifact(context.Background(), "go.tar", mirrors, limit, func(context.Context, string, string) (int, error) {
		cur := live.Add(1)
		for {
			old := peak.Load()
			if cur <= old || peak.CompareAndSwap(old, cur) {
				break
			}
		}
		live.Add(-1)
		return 0, errMirror
	})
	if !errors.Is(err, ErrAllMirrorsFailed) {
		t.Fatalf("FetchArtifact() error = %v, want %v", err, ErrAllMirrorsFailed)
	}
	if p := peak.Load(); p > limit {
		t.Errorf("peak concurrency = %d, want <= %d", p, limit)
	}
}
