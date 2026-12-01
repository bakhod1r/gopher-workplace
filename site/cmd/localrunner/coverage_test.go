package main

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEnvDur(t *testing.T) {
	for v, want := range map[string]time.Duration{"": time.Minute, "bad": time.Minute, "2h": 2 * time.Hour} {
		t.Setenv("GW_TEST_DUR", v)
		if got := envDur("GW_TEST_DUR", time.Minute); got != want {
			t.Errorf("envDur(%q) = %v, want %v", v, got, want)
		}
	}
}

func TestModernID(t *testing.T) {
	for in, want := range map[string]string{"junior/a/b/c": "a/b/junior/c", "a/b/junior/c": "a/b/junior/c", "x": "x"} {
		if got := modernID(in); got != want {
			t.Errorf("modernID(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMigrateIDsErrors(t *testing.T) {
	open := func() *sql.DB {
		s, err := openStore(filepath.Join(t.TempDir(), "m.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s.close)
		return s.db
	}

	closed := open()
	closed.Close()
	migrateIDs(closed)

	db := open()
	for _, q := range []string{
		`INSERT INTO submissions (challenge_id, files, ok, total, passed, race, submitted, created_at) VALUES ('junior/a/b/c', '{}', 1, 1, 1, 0, 1, 0)`,
		`CREATE TRIGGER deny BEFORE UPDATE ON submissions BEGIN SELECT RAISE(ABORT, 'denied'); END`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	migrateIDs(db)
}

func TestHandleFmtError(t *testing.T) {
	s := &server{}
	rec := postJSON(t, s.handleFmt, "/fmt", map[string]string{"src": "not go {"})
	if !strings.Contains(rec.Body.String(), `"ok":false`) {
		t.Errorf("want ok=false, got %s", rec.Body.String())
	}
}

func TestPrintedTruncates(t *testing.T) {
	if got := printed("", strings.Repeat("x", 300*1024)); !strings.Contains(got, "output truncated") {
		t.Error("want truncated output")
	}
}
