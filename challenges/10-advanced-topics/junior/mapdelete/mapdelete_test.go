package mapdelete

import "testing"

func TestDeleteKeysRemovesOne(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	size, anyPresent, sum := DeleteKeys(m, []string{"a"})
	if size != 1 || anyPresent || sum != 0 {
		t.Errorf("got (%d, %t, %d), want (1, false, 0)", size, anyPresent, sum)
	}
	if _, ok := m["a"]; ok {
		t.Error("key \"a\" survived the delete")
	}
	if m["b"] != 2 {
		t.Errorf("m[\"b\"] = %d, want 2", m["b"])
	}
}

func TestDeleteKeysMissingKeyIsNoOp(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	size, anyPresent, sum := DeleteKeys(m, []string{"z", "z"})
	if size != 2 || anyPresent || sum != 0 {
		t.Errorf("got (%d, %t, %d), want (2, false, 0)", size, anyPresent, sum)
	}
	if len(m) != 2 {
		t.Errorf("len(m) = %d, want 2", len(m))
	}
}

func TestDeleteKeysRepeatedKey(t *testing.T) {
	m := map[string]int{"a": 7}
	size, anyPresent, sum := DeleteKeys(m, []string{"a", "a", "a"})
	if size != 0 || anyPresent || sum != 0 {
		t.Errorf("got (%d, %t, %d), want (0, false, 0)", size, anyPresent, sum)
	}
}

func TestDeleteKeysEmptyInputs(t *testing.T) {
	m := map[string]int{"a": 1}
	size, anyPresent, sum := DeleteKeys(m, nil)
	if size != 1 || anyPresent || sum != 0 {
		t.Errorf("got (%d, %t, %d), want (1, false, 0)", size, anyPresent, sum)
	}
	size, anyPresent, sum = DeleteKeys(map[string]int{}, []string{"a"})
	if size != 0 || anyPresent || sum != 0 {
		t.Errorf("got (%d, %t, %d), want (0, false, 0)", size, anyPresent, sum)
	}
}

func TestDeleteKeysAllKeys(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	size, anyPresent, sum := DeleteKeys(m, []string{"a", "b", "c", "d"})
	if size != 0 || anyPresent || sum != 0 {
		t.Errorf("got (%d, %t, %d), want (0, false, 0)", size, anyPresent, sum)
	}
	if v, ok := m["a"]; v != 0 || ok {
		t.Errorf("m[\"a\"] after delete = (%d, %t), want (0, false)", v, ok)
	}
}
