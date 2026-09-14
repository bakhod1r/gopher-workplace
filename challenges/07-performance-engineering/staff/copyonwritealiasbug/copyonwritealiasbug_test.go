package copyonwritealiasbug

import "testing"

func TestAppendAndRead(t *testing.T) {
	l := New(4)
	l.Append(1)
	l.Append(2)
	if l.Len() != 2 || l.At(0) != 1 || l.At(1) != 2 {
		t.Errorf("list = [%d %d], len %d, want [1 2], len 2", l.At(0), l.At(1), l.Len())
	}
	l.Rollback(1)
	if l.Len() != 1 {
		t.Errorf("Len after Rollback(1) = %d, want 1", l.Len())
	}
}

func TestSnapshotIsLazy(t *testing.T) {
	l := New(1024)
	for i := 0; i < 64; i++ {
		l.Append(i)
	}
	avg := testing.AllocsPerRun(200, func() {
		_ = l.Snapshot()
	})
	if avg > 0 {
		t.Errorf("AllocsPerRun over Snapshot = %v, want 0 — a copy-on-write snapshot must not copy up front", avg)
	}
}

func TestSnapshotSurvivesRollbackAndAppend(t *testing.T) {
	l := New(8)
	l.Append(1)
	l.Append(2)
	l.Append(3)
	snap := l.Snapshot()
	l.Rollback(1)
	l.Append(99)
	if snap[2] != 3 {
		t.Errorf("snapshot[2] = %d, want 3 — the append reused the snapshot's spare capacity and wrote through it", snap[2])
	}
}

func TestAppendsWithoutASnapshotDoNotCopy(t *testing.T) {
	l := New(1024)
	for i := 0; i < 512; i++ {
		l.Append(i)
	}
	if l.Copies() != 0 {
		t.Errorf("Copies = %d, want 0 — nothing was sharing the backing array", l.Copies())
	}
}

func TestOneCopyPerSnapshot(t *testing.T) {
	l := New(1024)
	for i := 0; i < 8; i++ {
		l.Append(i)
	}
	l.Snapshot()
	for i := 0; i < 100; i++ {
		l.Append(i)
	}
	if l.Copies() != 1 {
		t.Errorf("Copies = %d, want exactly 1 — one outstanding snapshot costs one copy, not more and not fewer", l.Copies())
	}
}

func TestSnapshotsHoldAtScale(t *testing.T) {
	const n = 100_000
	l := New(16)
	var snaps [][]int
	var want [][]int
	for i := 0; i < n; i++ {
		l.Append(i)
		if i%5_000 == 4_999 {
			s := l.Snapshot()
			snaps = append(snaps, s)
			want = append(want, append([]int(nil), s...))
			l.Rollback(10)
			for j := 0; j < 10; j++ {
				l.Append(-j)
			}
		}
	}
	for k := range snaps {
		for i := range snaps[k] {
			if snaps[k][i] != want[k][i] {
				t.Fatalf("snapshot %d index %d = %d, want %d — a later append wrote into a live snapshot", k, i, snaps[k][i], want[k][i])
			}
		}
	}
}
