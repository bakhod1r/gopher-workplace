package replicasync

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// replicate calls ReplicateRecord with a bounded wait, so a write that never
// completes fails the test instead of hanging the suite.
func replicate(t *testing.T, replicas []string, write func(string) string) []string {
	t.Helper()

	done := make(chan []string, 1)
	go func() { done <- ReplicateRecord(replicas, write) }()

	select {
	case got := <-done:
		return got
	case <-time.After(3 * time.Second):
		t.Fatal("ReplicateRecord never returned: the acknowledgements deadlocked")
		return nil
	}
}

func TestReplicateRecord(t *testing.T) {
	cases := []struct {
		name     string
		replicas []string
		want     []string
	}{
		{"two_replicas", []string{"r1", "r2"}, []string{"R1", "R2"}},
		{"single_replica", []string{"r1"}, []string{"R1"}},
		{"no_replicas", nil, nil},
		{"five_replicas", []string{"a", "b", "c", "d", "e"}, []string{"A", "B", "C", "D", "E"}},
		{"duplicate_names", []string{"r1", "r1"}, []string{"R1", "R1"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := replicate(t, tc.replicas, strings.ToUpper)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ReplicateRecord = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEveryReplicaAcknowledges(t *testing.T) {
	replicas := make([]string, 100)
	for i := range replicas {
		replicas[i] = "r" + strconv.Itoa(i)
	}

	got := replicate(t, replicas, strings.ToUpper)
	if len(got) != 100 {
		t.Fatalf("len = %d, want 100", len(got))
	}
	for i, reply := range got {
		if want := strings.ToUpper(replicas[i]); reply != want {
			t.Fatalf("reply[%d] = %q, want %q", i, reply, want)
		}
	}
}

func TestWritesRunInParallel(t *testing.T) {
	const replicas = 4
	arrived := make(chan struct{}, replicas)
	release := make(chan struct{})

	names := []string{"a", "b", "c", "d"}
	done := make(chan []string, 1)
	go func() {
		done <- ReplicateRecord(names, func(r string) string {
			arrived <- struct{}{}
			<-release
			return strings.ToUpper(r)
		})
	}()

	for i := 0; i < replicas; i++ {
		select {
		case <-arrived:
		case <-time.After(3 * time.Second):
			t.Fatal("the replica writes did not all start: they are not running in parallel")
		}
	}
	close(release)

	select {
	case got := <-done:
		if !reflect.DeepEqual(got, []string{"A", "B", "C", "D"}) {
			t.Errorf("ReplicateRecord = %v, want [A B C D]", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ReplicateRecord never returned")
	}
}
