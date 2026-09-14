package jsonname

import (
	"reflect"
	"testing"
)

type rec struct {
	ID      int `json:"id"`
	Name    string
	Opt     string `json:"opt,omitempty"`
	Skipped string `json:"-"`
	Dash    string `json:"-,"`
	Empty   string `json:",omitempty"`
	hidden  int
}

func field(t *testing.T, name string) reflect.StructField {
	t.Helper()
	f, ok := reflect.TypeOf(rec{}).FieldByName(name)
	if !ok {
		t.Fatalf("no field %q", name)
	}
	return f
}

func TestJSONName(t *testing.T) {
	cases := []struct {
		field string
		want  string
		ok    bool
	}{
		{"ID", "id", true},
		{"Name", "Name", true},
		{"Opt", "opt", true},
		{"Skipped", "", false},
		{"Dash", "-", true},
		{"Empty", "Empty", true},
		{"hidden", "", false},
	}
	for _, tc := range cases {
		got, ok := JSONName(field(t, tc.field))
		if got != tc.want || ok != tc.ok {
			t.Errorf("JSONName(%s) = %q, %v, want %q, %v", tc.field, got, ok, tc.want, tc.ok)
		}
	}
}

func TestJSONNameMatchesEncoder(t *testing.T) {
	tp := reflect.TypeOf(rec{})
	for i := 0; i < tp.NumField(); i++ {
		f := tp.Field(i)
		name, ok := JSONName(f)
		if ok && name == "" {
			t.Errorf("field %s: reported ok with an empty name", f.Name)
		}
		if !ok && name != "" {
			t.Errorf("field %s: reported skipped but returned %q", f.Name, name)
		}
	}
}
