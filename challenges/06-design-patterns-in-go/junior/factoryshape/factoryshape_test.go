package factoryshape

import "testing"

func TestRect(t *testing.T) {
	r := Rect{W: 2, H: 3}
	if got := r.Area(); got != 6 {
		t.Errorf("Area = %v, want 6", got)
	}
	if got := r.Perimeter(); got != 10 {
		t.Errorf("Perimeter = %v, want 10", got)
	}
}

func TestCircle(t *testing.T) {
	c := Circle{R: 2}
	if got, want := c.Area(), Pi*4; got != want {
		t.Errorf("Area = %v, want %v", got, want)
	}
	if got, want := c.Perimeter(), 2*Pi*2; got != want {
		t.Errorf("Perimeter = %v, want %v", got, want)
	}
}

func TestNewRect(t *testing.T) {
	s := New("rect", 2, 3)
	if s == nil {
		t.Fatal("New(\"rect\") = nil")
	}
	if s.Kind() != "rect" || s.Area() != 6 {
		t.Errorf("got kind %q area %v, want rect 6", s.Kind(), s.Area())
	}
}

func TestNewSquare(t *testing.T) {
	s := New("square", 4, 0)
	if s == nil {
		t.Fatal("New(\"square\") = nil")
	}
	if s.Kind() != "rect" {
		t.Errorf("kind = %q, want \"rect\": a square is a rectangle", s.Kind())
	}
	if s.Area() != 16 || s.Perimeter() != 16 {
		t.Errorf("area %v perimeter %v, want 16 and 16", s.Area(), s.Perimeter())
	}
}

func TestNewCircleIgnoresSecondDimension(t *testing.T) {
	s := New("circle", 2, 99)
	if s == nil {
		t.Fatal("New(\"circle\") = nil")
	}
	if got, want := s.Area(), Pi*4; got != want {
		t.Errorf("Area = %v, want %v", got, want)
	}
}

func TestNewUnknownKind(t *testing.T) {
	if s := New("hexagon", 1, 1); s != nil {
		t.Errorf("New(\"hexagon\") = %v, want nil", s)
	}
	if s := New("", 1, 1); s != nil {
		t.Errorf("New(\"\") = %v, want nil", s)
	}
}

func TestNewNegativeDimensions(t *testing.T) {
	for _, tc := range []struct {
		kind string
		a, b float64
	}{
		{"rect", -1, 2},
		{"rect", 2, -1},
		{"circle", -1, 0},
		{"square", -4, 0},
	} {
		if s := New(tc.kind, tc.a, tc.b); s != nil {
			t.Errorf("New(%q, %v, %v) = %v, want nil", tc.kind, tc.a, tc.b, s)
		}
	}
}

func TestNewZeroIsAllowed(t *testing.T) {
	s := New("rect", 0, 5)
	if s == nil {
		t.Fatal("New(\"rect\", 0, 5) = nil, want a degenerate rectangle")
	}
	if s.Area() != 0 {
		t.Errorf("Area = %v, want 0", s.Area())
	}
}

func TestTotalArea(t *testing.T) {
	shapes := []Shape{New("rect", 2, 3), New("square", 2, 0), New("nope", 1, 1)}
	if got := TotalArea(shapes); got != 10 {
		t.Errorf("TotalArea = %v, want 10 (nil shapes are skipped)", got)
	}
}

func TestTotalAreaEmpty(t *testing.T) {
	if got := TotalArea(nil); got != 0 {
		t.Errorf("TotalArea(nil) = %v, want 0", got)
	}
}

func TestProductsSatisfyShape(t *testing.T) {
	var _ Shape = Rect{}
	var _ Shape = Circle{}
}
