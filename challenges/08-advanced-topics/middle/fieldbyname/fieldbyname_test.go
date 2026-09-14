package fieldbyname

import "testing"

type user struct {
	Name   string
	Age    int
	secret string
}

func TestGetReadsExportedFields(t *testing.T) {
	u := user{Name: "ada", Age: 36, secret: "x"}
	got, ok := Get(u, "Name")
	if !ok || got != "ada" {
		t.Errorf(`Get(u, "Name") = %v, %v; want "ada", true`, got, ok)
	}
	got, ok = Get(u, "Age")
	if !ok || got != 36 {
		t.Errorf(`Get(u, "Age") = %v, %v; want 36, true`, got, ok)
	}
}

func TestGetAcceptsAPointer(t *testing.T) {
	u := &user{Name: "grace", Age: 45}
	got, ok := Get(u, "Age")
	if !ok || got != 45 {
		t.Errorf(`Get(ptr, "Age") = %v, %v; want 45, true`, got, ok)
	}
}

func TestGetRefusesUnexportedFields(t *testing.T) {
	u := user{secret: "hidden"}
	got, ok := Get(u, "secret")
	if ok || got != nil {
		t.Errorf(`Get(u, "secret") = %v, %v; want nil, false`, got, ok)
	}
}

func TestGetMissingField(t *testing.T) {
	u := user{Name: "ada"}
	got, ok := Get(u, "Missing")
	if ok || got != nil {
		t.Errorf(`Get(u, "Missing") = %v, %v; want nil, false`, got, ok)
	}
	if got, ok := Get(u, ""); ok || got != nil {
		t.Errorf(`Get(u, "") = %v, %v; want nil, false`, got, ok)
	}
}

func TestGetRejectsNonStructs(t *testing.T) {
	if got, ok := Get(nil, "Name"); ok || got != nil {
		t.Errorf("Get(nil) = %v, %v; want nil, false", got, ok)
	}
	if got, ok := Get(42, "Name"); ok || got != nil {
		t.Errorf("Get(42) = %v, %v; want nil, false", got, ok)
	}
	var p *user
	if got, ok := Get(p, "Name"); ok || got != nil {
		t.Errorf("Get((*user)(nil)) = %v, %v; want nil, false", got, ok)
	}
	if got, ok := Get([]int{1}, "Name"); ok || got != nil {
		t.Errorf("Get(slice) = %v, %v; want nil, false", got, ok)
	}
}

func TestGetOnAnEmptyStruct(t *testing.T) {
	if got, ok := Get(struct{}{}, "Anything"); ok || got != nil {
		t.Errorf("Get(struct{}{}) = %v, %v; want nil, false", got, ok)
	}
}
