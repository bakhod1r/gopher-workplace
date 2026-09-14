package resetlenbug

import "testing"

func TestAppendLineFirstUse(t *testing.T) {
	if got := string(AppendLine(nil, "GET", 200)); got != "GET 200\n" {
		t.Errorf("AppendLine = %q, want \"GET 200\\n\"", got)
	}
}

func TestAppendLineReusedBufferIsReset(t *testing.T) {
	buf := AppendLine(nil, "GET", 200)
	got := string(AppendLine(buf, "POST", 404))
	if got != "POST 404\n" {
		t.Errorf("AppendLine = %q, want \"POST 404\\n\" — the previous line must not survive", got)
	}
}

func TestAppendLineManyReuses(t *testing.T) {
	var buf []byte
	for i := 0; i < 5; i++ {
		buf = AppendLine(buf, "GET", 200)
	}
	if got := string(buf); got != "GET 200\n" {
		t.Errorf("AppendLine = %q, want a single line", got)
	}
}

func TestAppendLineReusesCapacity(t *testing.T) {
	buf := make([]byte, 0, 64)
	buf = AppendLine(buf, "GET", 200)
	before := &buf[0]
	buf = AppendLine(buf, "PUT", 500)
	if &buf[0] != before {
		t.Errorf("buffer was reallocated; the existing capacity must be reused")
	}
}

func TestAppendLineNegativeStatus(t *testing.T) {
	if got := string(AppendLine(nil, "X", -1)); got != "X -1\n" {
		t.Errorf("AppendLine = %q, want \"X -1\\n\"", got)
	}
}
