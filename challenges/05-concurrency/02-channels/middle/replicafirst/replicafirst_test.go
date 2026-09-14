package replicafirst

import (
	"strconv"
	"testing"
)

func silent() <-chan string {
	ch := make(chan string)
	close(ch)
	return ch
}

func answering(reply string) <-chan string {
	ch := make(chan string, 1)
	ch <- reply
	close(ch)
	return ch
}

func TestFirstReplicaReply(t *testing.T) {
	cases := []struct {
		name     string
		replicas []<-chan string
		want     string
		wantOK   bool
	}{
		{"only_one_answers", []<-chan string{silent(), answering("r2"), silent()}, "r2", true},
		{"first_answers", []<-chan string{answering("r1"), silent()}, "r1", true},
		{"last_answers", []<-chan string{silent(), silent(), answering("r3")}, "r3", true},
		{"nobody_answers", []<-chan string{silent(), silent()}, "", false},
		{"no_replicas", nil, "", false},
		{"single_silent_replica", []<-chan string{silent()}, "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := FirstReplicaReply(tc.replicas...)
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("FirstReplicaReply = (%q, %v), want (%q, %v)", got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestReturnsSomeAnswerWhenSeveralReply(t *testing.T) {
	valid := map[string]bool{}
	var replicas []<-chan string
	for i := 0; i < 8; i++ {
		id := "r" + strconv.Itoa(i)
		valid[id] = true
		replicas = append(replicas, answering(id))
	}

	got, ok := FirstReplicaReply(replicas...)
	if !ok || !valid[got] {
		t.Errorf("FirstReplicaReply = (%q, %v), want one of the replica IDs", got, ok)
	}
}

func TestDoesNotWaitForSlowReplicas(t *testing.T) {
	slow := make(chan string) // never answers, never closes
	fast := answering("fast")

	got, ok := FirstReplicaReply(slow, fast)
	if got != "fast" || !ok {
		t.Errorf("FirstReplicaReply = (%q, %v), want (fast, true)", got, ok)
	}

	// Unblock the abandoned forwarder so the test leaves nothing parked.
	close(slow)
}

func TestLosingRepliesDoNotBlockForever(t *testing.T) {
	// Every replica answers but only one reply is consumed; the forwarders
	// must still be able to finish, which needs a buffered collector.
	var replicas []<-chan string
	for i := 0; i < 50; i++ {
		replicas = append(replicas, answering("r"+strconv.Itoa(i)))
	}
	if _, ok := FirstReplicaReply(replicas...); !ok {
		t.Error("ok = false, want true")
	}
}
