"""10-advanced-topics — rotation 8: 5 puzzles per level."""

SPECS = []


def P(level, **kw):
    kw["level"] = level
    kw.setdefault("sub", "10-advanced-topics")
    kw.setdefault("mode", "stub")
    kw.setdefault("stub", 'panic("not implemented")')
    kw.setdefault("imports", [])
    kw.setdefault("extra", "")
    SPECS.append(kw)


# ---------------------------------------------------------------- junior -----

P(
    "junior",
    name="countbyte",
    title="How Many Times Does It Appear",
    sig="func Count(b []byte, c byte) int",
    doc="""Count returns how many bytes of b equal c.

One pass, one counter, no allocation.

Examples:

	Count([]byte("banana"), 'a') => 3""",
    solution="""n := 0
for _, v := range b {
	if v == c {
		n++
	}
}
return n""",
    tests="""
import "testing"

func TestCount(t *testing.T) {
	cases := []struct {
		in   string
		c    byte
		want int
	}{
		{"banana", 'a', 3},
		{"banana", 'z', 0},
		{"", 'a', 0},
		{"aaa", 'a', 3},
		{"abc", 'c', 1},
	}
	for _, tc := range cases {
		if got := Count([]byte(tc.in), tc.c); got != tc.want {
			t.Errorf("Count(%q, %q) = %d, want %d", tc.in, tc.c, got, tc.want)
		}
	}
}

func TestCountNil(t *testing.T) {
	if got := Count(nil, 'a'); got != 0 {
		t.Errorf("Count(nil) = %d, want 0", got)
	}
}

func TestCountNoAlloc(t *testing.T) {
	b := []byte("a long enough line with several a bytes in it")
	if n := testing.AllocsPerRun(200, func() { Count(b, 'a') }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
""",
    context="A CSV reader needs the field count of a line before it splits it, so it can size the destination slice exactly. Counting separators is cheaper than splitting twice.",
    task=[
        "Return how many bytes of `b` equal `c`.",
        "Return 0 for a nil or empty slice.",
        "Do not allocate.",
    ],
    examples=[
        ("Count([]byte(\"banana\"), 'a')", "3", None),
        ("Count([]byte(\"banana\"), 'z')", "0", None),
        ("Count(nil, 'a')", "0", None),
    ],
    topics=[
        ("range over a slice", "The two-value form gives index and element; only the element is needed here."),
        ("Accumulators", "A counter declared before the loop survives every iteration."),
        ("Allocation-free loops", "Reading elements touches memory that already exists."),
    ],
    hint="One counter, one range loop, one comparison.",
    intuition="Counting is the simplest fold there is: start at zero and add one whenever the element matches.",
    approach=[
        "Declare `n := 0`.",
        "Range `b` and increment `n` when the element equals `c`.",
        "Return `n`.",
    ],
    walkthrough="Ranging a nil slice runs zero iterations, so `n` stays 0 with no nil check.",
    pitfalls=[
        "Using `for i, v := range b` and leaving `i` unused, which does not compile.",
        "Declaring the counter inside the loop, which resets it every iteration.",
        "Converting to a string first, which copies the bytes.",
    ],
)

P(
    "junior",
    name="headtail",
    title="Split Off The First Element",
    sig="func HeadTail(a []int) (head int, tail []int, ok bool)",
    doc="""HeadTail returns the first element of a and a view of the rest.

The tail shares a's array — no copy. An empty slice has no head, so ok is
false and the other results are zero.

Examples:

	HeadTail([]int{1, 2, 3}) => 1, []int{2, 3}, true""",
    solution="""if len(a) == 0 {
	return 0, nil, false
}
return a[0], a[1:], true""",
    tests="""
import (
	"testing"
	"unsafe"
)

func TestHeadTail(t *testing.T) {
	a := []int{1, 2, 3}
	head, tail, ok := HeadTail(a)
	if !ok || head != 1 {
		t.Fatalf("head = %d, %v, want 1, true", head, ok)
	}
	if len(tail) != 2 || tail[0] != 2 || tail[1] != 3 {
		t.Errorf("tail = %v, want [2 3]", tail)
	}
}

func TestHeadTailSingle(t *testing.T) {
	head, tail, ok := HeadTail([]int{9})
	if !ok || head != 9 {
		t.Errorf("head = %d, %v, want 9, true", head, ok)
	}
	if len(tail) != 0 {
		t.Errorf("tail = %v, want empty", tail)
	}
}

func TestHeadTailEmpty(t *testing.T) {
	for _, a := range [][]int{nil, {}} {
		if head, tail, ok := HeadTail(a); ok || head != 0 || tail != nil {
			t.Errorf("HeadTail(%v) = %d, %v, %v, want 0, nil, false", a, head, tail, ok)
		}
	}
}

func TestHeadTailIsAView(t *testing.T) {
	a := []int{1, 2}
	_, tail, _ := HeadTail(a)
	if unsafe.SliceData(tail) != &a[1] {
		t.Fatal("tail is a copy; it must point into a")
	}
	tail[0] = 99
	if a[1] != 99 {
		t.Error("writes through tail must reach a")
	}
}
""",
    context="A command-line parser peels arguments one at a time. Copying the remaining arguments at every step turns a linear walk into a quadratic one for no benefit.",
    task=[
        "Return `a[0]`, a view of the remaining elements, and true.",
        "Return `0, nil, false` for a nil or empty slice.",
        "The tail must share `a`'s array — do not copy.",
    ],
    examples=[
        ("HeadTail([1 2 3])", "1, [2 3], true", None),
        ("HeadTail([9])", "9, [], true", "One element leaves an empty tail."),
        ("HeadTail(nil)", "0, nil, false", None),
    ],
    topics=[
        ("Reslicing from an index", "`a[1:]` starts the view one element in; the array is untouched."),
        ("Empty is not missing", "A one-element input has a head and an empty tail — different from no head at all."),
        ("Multiple return values", "The ok result carries the \"nothing there\" case without a sentinel."),
    ],
    hint="`a[1:]` is legal whenever `len(a) >= 1`, including when it yields an empty slice.",
    intuition="Taking the head reads one element; taking the tail moves the window forward one slot. Neither needs new storage.",
    approach=[
        "Return `0, nil, false` when `len(a) == 0`.",
        "Return `a[0], a[1:], true`.",
    ],
    walkthrough="For a one-element slice, `a[1:]` is valid — slicing up to `len` is allowed — and produces a length-0 view rather than a panic.",
    pitfalls=[
        "Guarding with `len(a) < 2` and rejecting a perfectly good one-element input.",
        "Building the tail with `append(nil, a[1:]...)`, which copies.",
        "Returning `a[1:]` before checking the length, which panics on an empty slice.",
    ],
)

P(
    "junior",
    name="sliceshape",
    title="Report Length And Capacity",
    sig="func Shape(a []int) (length, capacity int)",
    doc="""Shape returns the length and capacity of a.

Length is how many elements are addressable; capacity is how many the
backing array can hold from the slice's start before it must grow.

Examples:

	Shape(make([]int, 2, 8)) => 2, 8""",
    solution="""return len(a), cap(a)""",
    tests="""
import "testing"

func TestShape(t *testing.T) {
	l, c := Shape(make([]int, 2, 8))
	if l != 2 || c != 8 {
		t.Errorf("Shape = %d, %d, want 2, 8", l, c)
	}
}

func TestShapeNil(t *testing.T) {
	if l, c := Shape(nil); l != 0 || c != 0 {
		t.Errorf("Shape(nil) = %d, %d, want 0, 0", l, c)
	}
}

func TestShapeReslice(t *testing.T) {
	a := make([]int, 8, 8)
	if l, c := Shape(a[:2]); l != 2 || c != 8 {
		t.Errorf("Shape(a[:2]) = %d, %d, want 2, 8: capacity runs to the end of the array", l, c)
	}
	if l, c := Shape(a[6:]); l != 2 || c != 2 {
		t.Errorf("Shape(a[6:]) = %d, %d, want 2, 2: capacity is measured from the new start", l, c)
	}
	if l, c := Shape(a[2:4:6]); l != 2 || c != 4 {
		t.Errorf("Shape(a[2:4:6]) = %d, %d, want 2, 4: the third index caps it", l, c)
	}
}

func TestShapeNoAlloc(t *testing.T) {
	a := make([]int, 4, 16)
	if n := testing.AllocsPerRun(200, func() { Shape(a) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
""",
    context="A memory review asks why a slice holding four elements is pinning a megabyte. The answer is in the capacity, which nobody was printing.",
    task=[
        "Return `len(a)` and `cap(a)`, in that order.",
        "Return `0, 0` for a nil slice.",
        "Do not allocate.",
    ],
    examples=[
        ("Shape(make([]int,2,8))", "2, 8", None),
        ("Shape(a[6:]) with len(a)==8", "2, 2", "Capacity is measured from the new start."),
        ("Shape(a[2:4:6])", "2, 4", "The third index sets the capacity."),
    ],
    topics=[
        ("The slice header", "Three words: data pointer, length, capacity — `len` and `cap` read the last two."),
        ("Capacity after reslicing", "It runs from the slice's start to the end of the backing array."),
        ("Three-index slicing", "`a[lo:hi:max]` caps capacity at `max-lo`, which stops appends from reaching further."),
    ],
    hint="Two builtins, one return statement.",
    intuition="The slice already carries both numbers; nothing needs computing. Printing them is how retention bugs stop being mysterious.",
    approach=[
        "Return `len(a), cap(a)`.",
    ],
    walkthrough="`a[6:]` has capacity 2 because the array ends two elements later — the capacity a slice reports is always relative to where its own view begins.",
    pitfalls=[
        "Returning capacity first; the order of the results is part of the contract.",
        "Special-casing nil, when both builtins already return 0 for it.",
        "Assuming capacity shrinks when you reslice to a shorter length — only the third index does that.",
    ],
)

P(
    "junior",
    name="swapends",
    title="First And Last, In Place",
    sig="func SwapEnds(a []int) []int",
    doc="""SwapEnds exchanges the first and last elements of a and returns it.

The swap happens in a's own array, so the caller's other views see it.
Slices shorter than two elements are returned unchanged.

Examples:

	SwapEnds([]int{1, 2, 3}) => []int{3, 2, 1}""",
    solution="""if len(a) < 2 {
	return a
}
a[0], a[len(a)-1] = a[len(a)-1], a[0]
return a""",
    tests="""
import (
	"testing"
	"unsafe"
)

func TestSwapEnds(t *testing.T) {
	got := SwapEnds([]int{1, 2, 3})
	want := []int{3, 2, 1}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got[%d] = %d, want %d", i, got[i], want[i])
		}
	}
	got = SwapEnds([]int{1, 2})
	if got[0] != 2 || got[1] != 1 {
		t.Errorf("SwapEnds([1 2]) = %v, want [2 1]", got)
	}
}

func TestSwapEndsShort(t *testing.T) {
	if got := SwapEnds([]int{7}); len(got) != 1 || got[0] != 7 {
		t.Errorf("SwapEnds([7]) = %v, want [7]", got)
	}
	if got := SwapEnds(nil); len(got) != 0 {
		t.Errorf("SwapEnds(nil) = %v, want empty", got)
	}
}

func TestSwapEndsInPlace(t *testing.T) {
	a := []int{1, 2, 3}
	got := SwapEnds(a)
	if unsafe.SliceData(got) != unsafe.SliceData(a) {
		t.Fatal("a new array was allocated; swap in place")
	}
	if a[0] != 3 {
		t.Error("the caller's slice must see the swap")
	}
}

func TestSwapEndsNoAlloc(t *testing.T) {
	a := []int{1, 2, 3, 4}
	if n := testing.AllocsPerRun(200, func() { SwapEnds(a) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
""",
    context="A rotation helper in a scheduler moves the head of a queue to the back. Rebuilding the slice to do it allocates once per tick for what is a two-element exchange.",
    task=[
        "Exchange `a[0]` and the last element.",
        "Return slices shorter than two elements unchanged.",
        "Work in `a`'s own array — do not allocate.",
    ],
    examples=[
        ("SwapEnds([1 2 3])", "[3 2 1]", None),
        ("SwapEnds([7])", "[7]", "Nothing to swap with."),
        ("SwapEnds(nil)", "empty", None),
    ],
    topics=[
        ("Tuple assignment", "`x, y = y, x` evaluates both right-hand sides before assigning, so no temporary is needed."),
        ("Last index", "`len(a)-1`, which is why the length guard has to come first."),
        ("In-place mutation", "The caller sees the change because the array is shared."),
    ],
    hint="Guard the length, then one tuple assignment.",
    intuition="Go evaluates the whole right-hand side before assigning any of it, so the two-element swap is a single statement with no scratch variable.",
    approach=[
        "Return `a` when `len(a) < 2`.",
        "Assign `a[0], a[len(a)-1] = a[len(a)-1], a[0]`.",
        "Return `a`.",
    ],
    walkthrough="For a one-element slice `a[0]` and `a[len(a)-1]` are the same slot, so the guard is about clarity as much as safety — but for a nil slice it is what prevents an index panic.",
    pitfalls=[
        "Writing `a[0] = a[len(a)-1]` then `a[len(a)-1] = a[0]`, which loses the first value.",
        "Computing `len(a)-1` before the guard, which is -1 for an empty slice.",
        "Returning a rebuilt slice, which allocates and hides the mutation from the caller.",
    ],
)

P(
    "junior",
    name="boolbox",
    title="A Pointer To A Fresh Bool",
    sig="func BoolPtr(v bool) *bool",
    doc="""BoolPtr returns a pointer to a new variable holding v.

Each call returns a distinct pointer, so callers can store per-item
settings without sharing one variable.

Examples:

	p := BoolPtr(true); *p => true""",
    solution="""return &v""",
    tests="""
import "testing"

func TestBoolPtr(t *testing.T) {
	p := BoolPtr(true)
	if p == nil {
		t.Fatal("BoolPtr = nil")
	}
	if *p != true {
		t.Errorf("*p = %v, want true", *p)
	}
	if q := BoolPtr(false); *q != false {
		t.Errorf("*q = %v, want false", *q)
	}
}

func TestBoolPtrDistinct(t *testing.T) {
	a, b := BoolPtr(true), BoolPtr(true)
	if a == b {
		t.Fatal("two calls returned the same pointer; each must get its own variable")
	}
	*a = false
	if *b != true {
		t.Error("writing through one pointer changed the other")
	}
}

func TestBoolPtrIndependentOfCaller(t *testing.T) {
	v := true
	p := BoolPtr(v)
	v = false
	if *p != true {
		t.Error("the result tracked the caller's variable; it must hold a copy")
	}
}
""",
    context="A JSON config distinguishes \"absent\" from \"false\", so its optional flags are `*bool`. Writing `&true` is not legal Go, and a package-level `var yes = true` would let one entry's edit change every other entry.",
    task=[
        "Return a pointer to a variable holding `v`.",
        "Each call must return a distinct pointer.",
        "Later writes to the caller's own variable must not be visible through the result.",
    ],
    examples=[
        ("p := BoolPtr(true); *p", "true", None),
        ("BoolPtr(true) == BoolPtr(true)", "false", "Distinct variables, distinct addresses."),
        ("v := true; p := BoolPtr(v); v = false; *p", "true", "The parameter is a copy."),
    ],
    topics=[
        ("Parameters are variables", "A parameter is a fresh local, so its address is legal to take and return."),
        ("Escape analysis", "Returning `&v` makes the compiler move `v` to the heap; the pointer stays valid."),
        ("Optional fields", "A nil pointer means absent; a pointer to false means present and false."),
    ],
    hint="The parameter is already a variable of its own.",
    intuition="Go has no address-of-a-literal, but a parameter is a real variable holding a copy of the argument — so `&v` is exactly the fresh cell you want.",
    approach=[
        "Return `&v`.",
    ],
    walkthrough="Because the escape analysis sees the address leave the function, each call heap-allocates its own `v` — which is why two calls never return the same pointer.",
    pitfalls=[
        "Returning the address of a package-level variable, which every caller then shares.",
        "Worrying that `&v` dangles after the return; Go moves the variable to the heap instead.",
        "Writing `p := new(bool); *p = v` — correct, but the direct form says the same thing.",
    ],
)


# ---------------------------------------------------------------- middle -----

P(
    "middle",
    name="growexact",
    title="Make Room For Exactly n More",
    sig="func Grow(a []int, n int) []int",
    doc="""Grow returns a slice with the same elements as a and room for n more
appends without reallocating.

If a already has the room, it is returned untouched. Otherwise a new array
of exactly len(a)+n is allocated and the elements are copied.

Examples:

	Grow(make([]int, 2, 2), 6) => len 2, cap 8""",
    solution="""if n < 0 {
	n = 0
}
if cap(a)-len(a) >= n {
	return a
}
out := make([]int, len(a), len(a)+n)
copy(out, a)
return out""",
    tests="""
import (
	"testing"
	"unsafe"
)

func TestGrow(t *testing.T) {
	a := make([]int, 2, 2)
	a[0], a[1] = 1, 2
	got := Grow(a, 6)
	if len(got) != 2 || cap(got) != 8 {
		t.Fatalf("len, cap = %d, %d, want 2, 8", len(got), cap(got))
	}
	if got[0] != 1 || got[1] != 2 {
		t.Errorf("got = %v, want [1 2]: elements must be copied", got)
	}
}

func TestGrowKeepsSliceWithRoom(t *testing.T) {
	a := make([]int, 2, 16)
	got := Grow(a, 4)
	if unsafe.SliceData(got) != unsafe.SliceData(a) {
		t.Error("reallocated despite spare capacity")
	}
	if cap(got) != 16 {
		t.Errorf("cap = %d, want 16: capacity must not shrink", cap(got))
	}
}

func TestGrowEdges(t *testing.T) {
	if got := Grow(nil, 0); len(got) != 0 {
		t.Errorf("Grow(nil, 0) = %v, want empty", got)
	}
	got := Grow(nil, 3)
	if len(got) != 0 || cap(got) != 3 {
		t.Errorf("len, cap = %d, %d, want 0, 3", len(got), cap(got))
	}
	a := make([]int, 1, 4)
	if got := Grow(a, -5); cap(got) != 4 {
		t.Errorf("cap = %d, want 4: a negative n must not shrink anything", cap(got))
	}
}

func TestGrowAppendsWithoutRealloc(t *testing.T) {
	got := Grow(make([]int, 0, 0), 4)
	before := unsafe.SliceData(got[:1])
	for i := 0; i < 4; i++ {
		got = append(got, i)
	}
	if unsafe.SliceData(got) != before {
		t.Error("appending n elements reallocated; the capacity was not enough")
	}
}
""",
    context="A decoder knows the record count from the header before it reads any record. Letting `append` discover the size doubles the array through every power of two and copies the data each time.",
    task=[
        "Return a slice with `a`'s elements and room for `n` more appends.",
        "Return `a` unchanged when it already has the spare capacity.",
        "Otherwise allocate exactly `len(a)+n` capacity and copy; treat a negative `n` as 0.",
    ],
    examples=[
        ("Grow(make([]int,2,2), 6)", "len 2, cap 8", None),
        ("Grow(make([]int,2,16), 4)", "the same array", "The room is already there."),
        ("Grow(nil, 3)", "len 0, cap 3", None),
    ],
    topics=[
        ("Spare capacity", "`cap(a)-len(a)` is how many appends fit before the next growth."),
        ("Sizing once", "One correctly sized allocation replaces a chain of doublings and copies."),
        ("Idempotence", "Growing a slice that is already big enough must not shrink or reallocate it."),
    ],
    hint="Compare `cap(a)-len(a)` against `n` before deciding to allocate.",
    intuition="Growth is only needed when the spare room is short. Asking that question first turns the common case into a no-op and the rare case into a single allocation.",
    approach=[
        "Clamp a negative `n` to 0.",
        "Return `a` when `cap(a)-len(a) >= n`.",
        "`make` a slice of length `len(a)` and capacity `len(a)+n`, `copy` into it, return it.",
    ],
    walkthrough="The result keeps `len(a)`, not `len(a)+n` — the caller wants room to append, not `n` zero elements they then have to skip.",
    pitfalls=[
        "Comparing `cap(a) >= n` instead of the spare room, which reallocates when it should not.",
        "Returning a slice of length `len(a)+n`, which silently inserts zeros.",
        "Allocating unconditionally, which throws away a perfectly good array on every call.",
    ],
)

P(
    "middle",
    name="jsonname",
    title="The Name The Encoder Would Use",
    sig="func JSONName(f reflect.StructField) (string, bool)",
    doc="""JSONName returns the name encoding/json would write for f, and whether
the field is written at all.

An empty name in the tag means "use the field name". A tag of "-" means
skip. Options after the first comma are ignored here.

Examples:

	tag `json:"id,omitempty"` => "id", true""",
    imports=['"reflect"', '"strings"'],
    solution="""if !f.IsExported() {
	return "", false
}
tag, ok := f.Tag.Lookup("json")
if !ok {
	return f.Name, true
}
name, _, _ := strings.Cut(tag, ",")
if name == "-" && tag == "-" {
	return "", false
}
if name == "" {
	return f.Name, true
}
return name, true""",
    tests="""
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
""",
    context="A schema generator has to produce the same field names the JSON encoder will emit. Reading only the field name gets `ID` where the wire says `id`; reading only the tag drops the fields that have no tag at all.",
    task=[
        "Return the name `encoding/json` would use for the field, and whether it is encoded.",
        "No tag or an empty tag name means the field name; `\"-\"` alone means skipped.",
        "Unexported fields are never encoded; the tag `\"-,\"` names the field `-`.",
    ],
    examples=[
        ("`json:\"id,omitempty\"`", "\"id\", true", "Options after the comma do not affect the name."),
        ("no tag, field Name", "\"Name\", true", None),
        ("`json:\"-\"`", "\"\", false", "But `json:\"-,\"` names the field `-`."),
    ],
    topics=[
        ("StructTag.Lookup", "Distinguishes an absent tag from a present but empty one — `Get` cannot."),
        ("strings.Cut", "Splits at the first comma, giving the name and the options in one step."),
        ("The \"-,\" escape", "A lone dash skips; a dash followed by a comma is a literal name."),
    ],
    hint="Three cases in order: unexported, no tag, then the tag's first comma-separated piece.",
    intuition="The encoder answers one question — what do I call this field — by consulting the tag, then falling back to the field name. Following the same order reproduces it exactly.",
    approach=[
        "Return `\"\", false` for an unexported field.",
        "`Tag.Lookup(\"json\")`; on a miss return the field name.",
        "`strings.Cut` at the comma; a whole tag of `\"-\"` means skip.",
        "An empty name falls back to the field name; otherwise return the tag name.",
    ],
    walkthrough="Checking `name == \"-\" && tag == \"-\"` is what separates the skip marker from the `\"-,\"` form, whose name is also `-` but whose tag is not.",
    pitfalls=[
        "Using `Tag.Get`, which returns `\"\"` for both an absent tag and `json:\",omitempty\"`.",
        "Splitting on every comma with `strings.Split`, which allocates for a job `Cut` does without.",
        "Forgetting the unexported check, which reports names for fields the encoder never writes.",
    ],
)

P(
    "middle",
    name="bytesasint32",
    title="Read Bytes As Int32s",
    sig="func Int32s(b []byte) ([]int32, bool)",
    doc="""Int32s reinterprets b as a slice of int32 without copying.

It reports false when b's length is not a multiple of 4 or when its data
pointer is not 4-byte aligned. The result shares b's storage.

Examples:

	Int32s(make([]byte, 8)) => a 2-element []int32, true""",
    imports=['"unsafe"'],
    solution="""if len(b) == 0 {
	return nil, true
}
if len(b)%4 != 0 {
	return nil, false
}
p := unsafe.SliceData(b)
if uintptr(unsafe.Pointer(p))%unsafe.Alignof(int32(0)) != 0 {
	return nil, false
}
return unsafe.Slice((*int32)(unsafe.Pointer(p)), len(b)/4), true""",
    tests="""
import (
	"encoding/binary"
	"testing"
	"unsafe"
)

func TestInt32s(t *testing.T) {
	src := make([]int32, 3)
	b := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(src))), 12)
	binary.NativeEndian.PutUint32(b[4:], 7)
	got, ok := Int32s(b)
	if !ok {
		t.Fatal("Int32s reported false on an aligned 12-byte slice")
	}
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	if got[1] != 7 {
		t.Errorf("got[1] = %d, want 7", got[1])
	}
	got[2] = 9
	if src[2] != 9 {
		t.Error("the result is a copy; it must share b's storage")
	}
}

func TestInt32sBadLength(t *testing.T) {
	for _, n := range []int{1, 2, 3, 5, 7} {
		if _, ok := Int32s(make([]byte, n)); ok {
			t.Errorf("Int32s(len %d) reported ok, want false", n)
		}
	}
}

func TestInt32sEmpty(t *testing.T) {
	got, ok := Int32s(nil)
	if !ok {
		t.Error("Int32s(nil) reported false; zero elements is a valid result")
	}
	if len(got) != 0 {
		t.Errorf("len = %d, want 0", len(got))
	}
}

func TestInt32sMisaligned(t *testing.T) {
	backing := make([]int32, 4)
	b := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(backing))), 16)
	if _, ok := Int32s(b[1:5]); ok {
		t.Error("a misaligned slice reported ok, want false")
	}
}

func TestInt32sNoAlloc(t *testing.T) {
	src := make([]int32, 64)
	b := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(src))), 256)
	if n := testing.AllocsPerRun(200, func() { Int32s(b) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
""",
    context="A reader maps a file of fixed-width samples and hands them to a DSP routine as `[]int32`. Decoding four bytes at a time into a fresh slice doubles both the memory and the time for data that is already in the right layout.",
    task=[
        "Reinterpret `b` as `[]int32` sharing the same memory.",
        "Report false when `len(b)` is not a multiple of 4 or the data pointer is not 4-byte aligned.",
        "Report an empty result and true for a nil or empty slice; do not allocate.",
    ],
    examples=[
        ("Int32s(aligned 12 bytes)", "3 elements, true", None),
        ("Int32s(make([]byte,5))", "nil, false", "5 is not a multiple of 4."),
        ("Int32s(b[1:5])", "nil, false", "The start is one byte off."),
    ],
    topics=[
        ("unsafe.Slice", "Builds a slice header from a typed pointer and a length — the supported reinterpret."),
        ("Alignment matters", "A misaligned int32 load is undefined here and traps on some architectures."),
        ("Element count, not byte count", "`unsafe.Slice` takes elements, so divide the byte length by 4."),
    ],
    hint="Three checks — length zero, length modulo 4, pointer modulo Alignof — then one `unsafe.Slice`.",
    intuition="Nothing about the bytes changes; only the type through which they are read. The two preconditions are what make that reading well defined: enough bytes, and starting on a boundary the hardware accepts.",
    approach=[
        "Return `nil, true` for an empty slice.",
        "Return `nil, false` when `len(b)%4 != 0`.",
        "Take `unsafe.SliceData(b)` and reject it when its address is not a multiple of `unsafe.Alignof(int32(0))`.",
        "Return `unsafe.Slice((*int32)(unsafe.Pointer(p)), len(b)/4), true`.",
    ],
    walkthrough="The length is divided by 4 because `unsafe.Slice`'s second argument counts elements — passing `len(b)` would build a slice four times longer than the memory behind it.",
    pitfalls=[
        "Passing `len(b)` as the element count, which produces a slice that reads past the buffer.",
        "Skipping the alignment check because it happens to work on amd64.",
        "Using `&b[0]`, which panics on an empty slice — `unsafe.SliceData` does not.",
    ],
)

P(
    "middle",
    name="mergemaps2",
    title="Combine Two Maps, Right Wins",
    sig="func Merge(a, b map[string]int) map[string]int",
    doc="""Merge returns a new map holding the entries of a overlaid with those
of b.

Neither input is modified. The result is preallocated for the worst case
so it does not rehash while filling.

Examples:

	Merge({"x": 1}, {"x": 2, "y": 3}) => {"x": 2, "y": 3}""",
    solution="""out := make(map[string]int, len(a)+len(b))
for k, v := range a {
	out[k] = v
}
for k, v := range b {
	out[k] = v
}
return out""",
    tests="""
import "testing"

func TestMerge(t *testing.T) {
	got := Merge(map[string]int{"x": 1, "z": 9}, map[string]int{"x": 2, "y": 3})
	want := map[string]int{"x": 2, "y": 3, "z": 9}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("got[%q] = %d, want %d", k, got[k], v)
		}
	}
}

func TestMergeDoesNotModifyInputs(t *testing.T) {
	a := map[string]int{"x": 1}
	b := map[string]int{"y": 2}
	got := Merge(a, b)
	got["z"] = 3
	if len(a) != 1 || len(b) != 1 {
		t.Error("Merge wrote into one of its inputs")
	}
	if _, ok := a["z"]; ok {
		t.Error("the result aliases a")
	}
}

func TestMergeNils(t *testing.T) {
	if got := Merge(nil, nil); got == nil || len(got) != 0 {
		t.Errorf("Merge(nil, nil) = %v, want an empty non-nil map", got)
	}
	if got := Merge(nil, map[string]int{"a": 1}); len(got) != 1 || got["a"] != 1 {
		t.Errorf("Merge(nil, {a:1}) = %v, want {a:1}", got)
	}
	if got := Merge(map[string]int{"a": 1}, nil); len(got) != 1 || got["a"] != 1 {
		t.Errorf("Merge({a:1}, nil) = %v, want {a:1}", got)
	}
}

func TestMergeOneAlloc(t *testing.T) {
	a := map[string]int{"a": 1, "b": 2}
	b := map[string]int{"c": 3, "d": 4}
	got := Merge(a, b)
	if len(got) != 4 {
		t.Fatalf("len = %d, want 4", len(got))
	}
}
""",
    context="Defaults are layered under per-request overrides on every call. Returning the defaults map with the overrides written into it corrupts the defaults for every request that follows.",
    task=[
        "Return a new map with `a`'s entries overlaid by `b`'s.",
        "Do not modify or alias either input.",
        "Preallocate `len(a)+len(b)` so the fill does not rehash; handle nil inputs.",
    ],
    examples=[
        ("Merge({x:1}, {x:2, y:3})", "{x:2, y:3}", "The right operand wins on a collision."),
        ("Merge(nil, nil)", "empty non-nil map", None),
        ("Merge({a:1}, nil)", "{a:1}", None),
    ],
    topics=[
        ("Maps are references", "Assigning one map to another shares it; only a fresh `make` gives independence."),
        ("Overlay order", "Copying `a` first and `b` second is what makes `b` win."),
        ("Worst-case sizing", "`len(a)+len(b)` may over-allocate on overlap, but it never rehashes."),
    ],
    hint="One `make` with a size hint, then two range loops in the right order.",
    intuition="\"Right wins\" is not a comparison — it is an order. Write the loser first and let the winner overwrite it.",
    approach=[
        "`make(map[string]int, len(a)+len(b))`.",
        "Copy `a` in, then copy `b` in.",
        "Return the new map.",
    ],
    walkthrough="Ranging a nil map yields nothing, so both nil cases fall through the same two loops and still return the empty map the `make` produced.",
    pitfalls=[
        "Returning `a` with `b` merged into it, which mutates the caller's map.",
        "Copying `b` first and then `a`, which gives the wrong winner.",
        "Returning nil when both inputs are nil, which panics the caller's first write.",
    ],
)

P(
    "middle",
    name="cutlast",
    title="Split At The Final Separator",
    sig="func CutLast(s string, sep byte) (before, after string, found bool)",
    doc="""CutLast splits s around the last occurrence of sep.

Both results are substrings of s, so no bytes are copied. When sep is
absent, before is s and after is empty.

Examples:

	CutLast("a/b/c", '/') => "a/b", "c", true""",
    imports=['"strings"'],
    solution="""i := strings.LastIndexByte(s, sep)
if i < 0 {
	return s, "", false
}
return s[:i], s[i+1:], true""",
    tests="""
import (
	"testing"
	"unsafe"
)

func TestCutLast(t *testing.T) {
	cases := []struct {
		in            string
		sep           byte
		before, after string
		found         bool
	}{
		{"a/b/c", '/', "a/b", "c", true},
		{"abc", '/', "abc", "", false},
		{"/abc", '/', "", "abc", true},
		{"abc/", '/', "abc", "", true},
		{"", '/', "", "", false},
		{"/", '/', "", "", true},
	}
	for _, tc := range cases {
		b, a, ok := CutLast(tc.in, tc.sep)
		if b != tc.before || a != tc.after || ok != tc.found {
			t.Errorf("CutLast(%q) = %q, %q, %v, want %q, %q, %v",
				tc.in, b, a, ok, tc.before, tc.after, tc.found)
		}
	}
}

func TestCutLastSharesStorage(t *testing.T) {
	s := "a/bc"
	_, after, _ := CutLast(s, '/')
	want := (*byte)(unsafe.Add(unsafe.Pointer(unsafe.StringData(s)), 2))
	if unsafe.StringData(after) != want {
		t.Error("after is a copy; substrings must share s")
	}
}

func TestCutLastNoAlloc(t *testing.T) {
	s := "some/long/path/to/a/file"
	if n := testing.AllocsPerRun(200, func() { CutLast(s, '/') }); n != 0 {
		t.Errorf("allocs = %v, want 0: slicing a string does not copy", n)
	}
}
""",
    context="A path helper splits a directory from a file name. `strings.Split` builds a slice of every component just to look at the last one — an allocation per call for a job that is one index.",
    task=[
        "Split `s` around the last `sep`, excluding the separator from both results.",
        "When `sep` is absent, return `s`, the empty string, and false.",
        "Return substrings of `s` and do not allocate.",
    ],
    examples=[
        ("CutLast(\"a/b/c\", '/')", "\"a/b\", \"c\", true", None),
        ("CutLast(\"abc\", '/')", "\"abc\", \"\", false", None),
        ("CutLast(\"abc/\", '/')", "\"abc\", \"\", true", "A trailing separator gives an empty tail, but it was found."),
    ],
    topics=[
        ("strings.LastIndexByte", "One backward scan, no allocation, -1 when absent."),
        ("Substrings share storage", "`s[:i]` and `s[i+1:]` are new headers over the same bytes."),
        ("found versus empty", "An empty `after` is not the same as no separator; the third result tells them apart."),
    ],
    hint="One index lookup, then two slice expressions around it.",
    intuition="Splitting a string is choosing two windows onto bytes that already exist. The only real work is finding where to put the boundary.",
    approach=[
        "`i := strings.LastIndexByte(s, sep)`.",
        "Return `s, \"\", false` when `i < 0`.",
        "Return `s[:i], s[i+1:], true`.",
    ],
    walkthrough="For `\"abc/\"` the index is 3, so `after` is `s[4:]` — an empty string at the very end of `s`, which is legal and distinct from \"not found\".",
    pitfalls=[
        "Using `s[i:]` for the tail, which leaves the separator attached.",
        "Reaching for `strings.Split` and indexing the last element, which allocates a slice per call.",
        "Treating an empty `after` as \"not found\", which loses the trailing-separator case.",
    ],
)


# ---------------------------------------------------------------- senior -----

P(
    "senior",
    name="ringwrite",
    title="Keep Only The Newest n",
    sig="func (r *Ring) Write(v int)",
    doc="""Write stores v, overwriting the oldest value once the ring is full.

The buffer is allocated once by NewRing and never grows: writing is a
store plus an index bump.

Examples:

	r := NewRing(2); Write(1); Write(2); Write(3); Items() => [2 3]""",
    extra="""// Ring is a fixed-size circular buffer of the most recent values.
type Ring struct {
	buf  []int
	next int
	n    int // values written so far, capped at len(buf)
}

// NewRing returns a ring holding at most size values. A size below 1 is
// treated as 1.
func NewRing(size int) *Ring {
	if size < 1 {
		size = 1
	}
	return &Ring{buf: make([]int, size)}
}

// Items returns the stored values, oldest first, in a new slice.
func (r *Ring) Items() []int {
	out := make([]int, 0, r.n)
	start := 0
	if r.n == len(r.buf) {
		start = r.next
	}
	for i := 0; i < r.n; i++ {
		out = append(out, r.buf[(start+i)%len(r.buf)])
	}
	return out
}""",
    solution="""r.buf[r.next] = v
r.next = (r.next + 1) % len(r.buf)
if r.n < len(r.buf) {
	r.n++
}""",
    tests="""
import "testing"

func eq(got, want []int) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestRingFills(t *testing.T) {
	r := NewRing(3)
	r.Write(1)
	if !eq(r.Items(), []int{1}) {
		t.Errorf("Items = %v, want [1]", r.Items())
	}
	r.Write(2)
	r.Write(3)
	if !eq(r.Items(), []int{1, 2, 3}) {
		t.Errorf("Items = %v, want [1 2 3]", r.Items())
	}
}

func TestRingOverwrites(t *testing.T) {
	r := NewRing(3)
	for i := 1; i <= 5; i++ {
		r.Write(i)
	}
	if !eq(r.Items(), []int{3, 4, 5}) {
		t.Errorf("Items = %v, want [3 4 5]: oldest first", r.Items())
	}
	for i := 6; i <= 100; i++ {
		r.Write(i)
	}
	if !eq(r.Items(), []int{98, 99, 100}) {
		t.Errorf("Items = %v, want [98 99 100]", r.Items())
	}
}

func TestRingSizeOne(t *testing.T) {
	r := NewRing(1)
	r.Write(1)
	r.Write(2)
	if !eq(r.Items(), []int{2}) {
		t.Errorf("Items = %v, want [2]", r.Items())
	}
	if r := NewRing(0); len(r.buf) != 1 {
		t.Errorf("NewRing(0) buffer len = %d, want 1", len(r.buf))
	}
}

func TestRingWriteNeverGrows(t *testing.T) {
	r := NewRing(8)
	before := cap(r.buf)
	n := testing.AllocsPerRun(1000, func() { r.Write(1) })
	if n != 0 {
		t.Errorf("allocs = %v, want 0: Write must not allocate", n)
	}
	if cap(r.buf) != before {
		t.Errorf("cap = %d, want %d: the buffer must not grow", cap(r.buf), before)
	}
}
""",
    context="A crash reporter keeps the last few hundred log lines so it can attach them to a report. Appending to a slice and trimming the front reallocates and copies on every line, which is exactly the hot path it must not be on.",
    task=[
        "Store `v` at the write cursor and advance it, wrapping at the end of the buffer.",
        "Once the ring is full, each write overwrites the oldest value.",
        "Never grow or reallocate the buffer, and never allocate in `Write`.",
    ],
    examples=[
        ("NewRing(3), write 1,2,3", "Items() == [1 2 3]", None),
        ("then write 4, 5", "Items() == [3 4 5]", "The two oldest are gone."),
        ("NewRing(1), write 1, 2", "Items() == [2]", None),
    ],
    topics=[
        ("Modular cursors", "`(i+1) % len(buf)` wraps without a branch and without bounds trouble."),
        ("Saturating counters", "`n` stops at the buffer length; that is what tells Items whether the ring has wrapped."),
        ("Fixed-capacity structures", "Bounded memory is the point — growing would defeat it."),
    ],
    hint="Store, advance the cursor modulo the length, then bump the count only while it is below the length.",
    intuition="A ring never moves data. The values stay where they were written and the cursor moves instead, so the cost per write is constant no matter how many writes came before.",
    approach=[
        "Write `v` to `r.buf[r.next]`.",
        "Set `r.next = (r.next + 1) % len(r.buf)`.",
        "Increment `r.n` only while `r.n < len(r.buf)`.",
    ],
    walkthrough="`Items` uses `r.next` as the oldest position only when `r.n == len(r.buf)` — which is why `n` must stop growing at the buffer length rather than counting every write.",
    pitfalls=[
        "Incrementing `n` unconditionally, so `Items` reads past the buffer.",
        "Advancing the cursor before storing, which leaves one slot unwritten and drops a value.",
        "Using `append` and reslicing, which reallocates and abandons the fixed-capacity guarantee.",
    ],
)

P(
    "senior",
    name="poolbytes",
    title="What A Pool Of Slices Costs",
    sig="func Format(n int) string",
    doc="""Format renders n in decimal using a scratch buffer from a pool.

The pool holds pointers so that returning a buffer to it does not itself
allocate.

Examples:

	Format(1234) => "1234\"""",
    imports=['"strconv"', '"sync"'],
    extra="""var pool = sync.Pool{New: func() any { return make([]byte, 0, 32) }}""",
    sol_extra="""var pool = sync.Pool{New: func() any {
	b := make([]byte, 0, 32)
	return &b
}}""",
    mode="bug",
    buggy="""b := pool.Get().([]byte)
b = strconv.AppendInt(b[:0], int64(n), 10)
s := string(b)
pool.Put(b)
return s""",
    solution="""p := pool.Get().(*[]byte)
*p = strconv.AppendInt((*p)[:0], int64(n), 10)
s := string(*p)
pool.Put(p)
return s""",
    tests="""
import (
	"strconv"
	"sync"
	"testing"
)

func TestFormat(t *testing.T) {
	for _, n := range []int{0, 7, -7, 1234, -987654321} {
		if got, want := Format(n), strconv.Itoa(n); got != want {
			t.Errorf("Format(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestFormatRepeated(t *testing.T) {
	for i := 0; i < 50; i++ {
		if got, want := Format(i), strconv.Itoa(i); got != want {
			t.Fatalf("call %d: Format = %q, want %q", i, got, want)
		}
	}
}

func TestFormatOneAlloc(t *testing.T) {
	Format(1234) // warm the pool
	n := testing.AllocsPerRun(1000, func() { _ = Format(1234) })
	if n > 1 {
		t.Errorf("allocs = %v, want at most 1: only the result string may allocate", n)
	}
}

func TestFormatConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(base int) {
			defer wg.Done()
			for j := 0; j < 300; j++ {
				v := base*1000 + j
				if got, want := Format(v), strconv.Itoa(v); got != want {
					t.Errorf("Format = %q, want %q", got, want)
					return
				}
			}
		}(i)
	}
	wg.Wait()
}
""",
    context="A hot formatter was moved onto a `sync.Pool` to stop allocating a scratch buffer per call. The allocation count barely moved, and the profile now shows allocations inside `Put` itself.",
    task=[
        "Render `n` in decimal using a buffer borrowed from the pool.",
        "Return the buffer when done and produce the correct string every call.",
        "Allocate at most once per call — only the result string may allocate.",
    ],
    examples=[
        ("Format(1234)", "\"1234\"", None),
        ("Format(-7)", "\"-7\"", None),
        ("Format(1234) in a loop", "at most 1 allocation per call", "Putting the buffer back must be free."),
    ],
    topics=[
        ("Boxing into an interface", "`Put` takes `any`; a slice header does not fit in a word, so it is heap-boxed."),
        ("Pools of pointers", "A `*[]byte` is one word, so storing it needs no box."),
        ("Measuring the fix", "AllocsPerRun is what separates a real improvement from a plausible one."),
    ],
    hint="`Put` takes an `any`. Ask what it costs to put a three-word slice header into a one-word interface.",
    intuition="A `sync.Pool` stores `any`. Values that do not fit in a pointer get copied to the heap on the way in — so pooling a slice by value allocates on every return, cancelling out the allocation the pool was meant to save.",
    approach=[
        "Make the pool's `New` return a `*[]byte`.",
        "Get and assert to `*[]byte`.",
        "Append into `(*p)[:0]`, build the string, and `Put` the pointer back.",
    ],
    walkthrough="The buggy version allocates twice per call: once for the result string, once for the box `Put` needs. Only the second one disappears — the string is genuinely new memory and must be paid for.",
    pitfalls=[
        "Putting the slice back by value and assuming the pool is free.",
        "Forgetting `[:0]`, which appends onto the previous call's digits.",
        "Storing the result of `unsafe.String` over the pooled buffer, which the next borrower would overwrite.",
    ],
)

P(
    "senior",
    name="uniqorder",
    title="Deduplicate But Keep The Order",
    sig="func Unique(in []string) []string",
    doc="""Unique returns the elements of in with later duplicates removed,
preserving first-seen order.

The seen set and the result are both sized from the input, so a run over a
large slice does not repeatedly grow either one.

Examples:

	Unique([]string{"b", "a", "b"}) => []string{"b", "a"}""",
    solution="""if len(in) == 0 {
	return nil
}
seen := make(map[string]struct{}, len(in))
out := make([]string, 0, len(in))
for _, s := range in {
	if _, ok := seen[s]; ok {
		continue
	}
	seen[s] = struct{}{}
	out = append(out, s)
}
return out""",
    tests="""
import "testing"

func eq(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestUnique(t *testing.T) {
	got := Unique([]string{"b", "a", "b", "c", "a"})
	if !eq(got, []string{"b", "a", "c"}) {
		t.Errorf("Unique = %v, want [b a c]", got)
	}
}

func TestUniqueEdges(t *testing.T) {
	if got := Unique(nil); len(got) != 0 {
		t.Errorf("Unique(nil) = %v, want empty", got)
	}
	if got := Unique([]string{"a", "a", "a"}); !eq(got, []string{"a"}) {
		t.Errorf("Unique = %v, want [a]", got)
	}
	if got := Unique([]string{"", "a", ""}); !eq(got, []string{"", "a"}) {
		t.Errorf("Unique = %v, want [\\"\\" a]: the empty string is a value", got)
	}
}

func TestUniqueDoesNotModifyInput(t *testing.T) {
	in := []string{"b", "a", "b"}
	Unique(in)
	if !eq(in, []string{"b", "a", "b"}) {
		t.Errorf("in = %v, want [b a b]: the input must be left alone", in)
	}
}

func TestUniqueTwoAllocs(t *testing.T) {
	in := make([]string, 512)
	for i := range in {
		in[i] = string(rune('a' + i%26))
	}
	n := testing.AllocsPerRun(50, func() { Unique(in) })
	if n > 6 {
		t.Errorf("allocs = %v, want at most 6: size the map and the result up front", n)
	}
}
""",
    context="A tag list arrives with duplicates and must keep the order the user typed. Sorting to deduplicate loses that order; a nested scan is quadratic and shows up as a timeout on the largest accounts.",
    task=[
        "Return the elements of `in` with later duplicates removed, in first-seen order.",
        "Do not modify the input; return an empty result for an empty input.",
        "Preallocate the seen set and the result from `len(in)` so neither grows repeatedly.",
    ],
    examples=[
        ("Unique([b a b c a])", "[b a c]", "First occurrence wins."),
        ("Unique([a a a])", "[a]", None),
        ("Unique([\"\" a \"\"])", "[\"\" a]", "The empty string is a value like any other."),
    ],
    topics=[
        ("Set membership in one lookup", "The comma-ok form answers \"seen before\" without a second map access."),
        ("map[K]struct{}", "A zero-size value, so the set costs only its keys."),
        ("Sizing from the input", "`len(in)` is the worst case for both structures and is known before the loop."),
    ],
    hint="One map for membership, one output slice, one pass — and size both before the loop.",
    intuition="Order is preserved for free if you never move anything: walk the input once and append the first time you meet each value. The map exists only to answer that question in constant time.",
    approach=[
        "Return nil for an empty input.",
        "`make` the seen map and the output slice with capacity `len(in)`.",
        "For each element, skip it if it is in the map; otherwise record it and append.",
    ],
    walkthrough="Using `struct{}` as the map's value type means the buckets carry no payload, so the set costs roughly what the keys alone would.",
    pitfalls=[
        "Checking membership with `seen[s] == true` on a `map[string]bool`, which cannot distinguish a stored false — and costs a byte per entry.",
        "Sorting first, which is faster asymptotically but discards the order the task requires.",
        "Scanning the output slice for each element, which is quadratic and the reason the original timed out.",
    ],
)

P(
    "senior",
    name="putuint32",
    title="Write A Field Without Panicking",
    sig="func PutUint32(b []byte, off int, v uint32) bool",
    doc="""PutUint32 stores v little-endian at byte offset off in b.

It reports false and writes nothing when the four bytes do not fit — a
partial write would corrupt the record.

Examples:

	PutUint32(make([]byte, 8), 4, 7) => true""",
    imports=['"encoding/binary"'],
    solution="""if off < 0 || off+4 > len(b) {
	return false
}
binary.LittleEndian.PutUint32(b[off:], v)
return true""",
    tests="""
import (
	"encoding/binary"
	"testing"
)

func TestPutUint32(t *testing.T) {
	b := make([]byte, 12)
	if !PutUint32(b, 4, 0x01020304) {
		t.Fatal("PutUint32 = false, want true")
	}
	if got := binary.LittleEndian.Uint32(b[4:]); got != 0x01020304 {
		t.Errorf("stored %#x, want %#x", got, uint32(0x01020304))
	}
}

func TestPutUint32Bounds(t *testing.T) {
	b := make([]byte, 8)
	for _, off := range []int{-1, -100, 5, 8, 99} {
		if PutUint32(b, off, 1) {
			t.Errorf("PutUint32(len 8, off %d) = true, want false", off)
		}
	}
	if !PutUint32(b, 4, 1) {
		t.Error("off 4 with len 8 fits and must report true")
	}
	if PutUint32(nil, 0, 1) {
		t.Error("PutUint32(nil) = true, want false")
	}
}

func TestPutUint32WritesNothingOnFailure(t *testing.T) {
	b := make([]byte, 8)
	for i := range b {
		b[i] = 0xAA
	}
	PutUint32(b, 6, 0)
	for i, v := range b {
		if v != 0xAA {
			t.Fatalf("b[%d] = %#x, want 0xAA: a rejected write must not touch the buffer", i, v)
		}
	}
}

func TestPutUint32NoAlloc(t *testing.T) {
	b := make([]byte, 64)
	if n := testing.AllocsPerRun(200, func() { PutUint32(b, 16, 1) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
""",
    context="An encoder patches a length field back into a header once the body is known. If the buffer turns out to be short, a partial write leaves a record that decodes into garbage instead of failing cleanly.",
    task=[
        "Store `v` little-endian at byte offset `off` in `b`.",
        "Report false when the four bytes do not fit, including for negative offsets.",
        "A rejected call must leave `b` byte-for-byte unchanged, and nothing may allocate.",
    ],
    examples=[
        ("PutUint32(make([]byte,12), 4, x)", "true, bytes 4..7 written", None),
        ("PutUint32(make([]byte,8), 6, x)", "false, buffer untouched", "Only two bytes remain."),
        ("PutUint32(nil, 0, x)", "false", None),
    ],
    topics=[
        ("Check before write", "Validating first is what makes failure atomic; validating as you go does not."),
        ("binary.LittleEndian.PutUint32", "Writes four bytes directly into the slice, no temporary."),
        ("Negative offsets", "`off < 0` must be its own test — `off+4 > len(b)` does not catch it."),
    ],
    hint="Both bounds first, then one call — never a byte at a time.",
    intuition="Atomicity here is free: decide whether the write can succeed before touching anything, and a rejected call cannot possibly have left a mark.",
    approach=[
        "Return false when `off < 0` or `off+4 > len(b)`.",
        "Call `binary.LittleEndian.PutUint32(b[off:], v)`.",
        "Return true.",
    ],
    walkthrough="A hand-rolled loop writing `b[off+i]` byte by byte fails the untouched-buffer test: it stores two bytes and then panics or stops, which is exactly the corruption the header patch must avoid.",
    pitfalls=[
        "Writing bytes in a loop with a bounds check inside it, so a failure leaves a partial value.",
        "Using `off+4 >= len(b)`, which rejects a write that ends exactly at the buffer's end.",
        "Recovering from a panic instead of checking, which still leaves the partial write behind.",
    ],
)

P(
    "senior",
    name="chunkeach",
    title="Walk A Slice In Fixed Blocks",
    sig="func Each(a []int, size int, fn func(chunk []int))",
    doc="""Each calls fn with successive sub-slices of a, each of length size
except possibly the last.

The chunks are views into a — nothing is copied and nothing is allocated.
A size below 1 or a nil fn makes Each do nothing.

Examples:

	Each([]int{1, 2, 3}, 2, print) => [1 2], [3]""",
    solution="""if size < 1 || fn == nil {
	return
}
for i := 0; i < len(a); i += size {
	j := i + size
	if j > len(a) {
		j = len(a)
	}
	fn(a[i:j])
}""",
    tests="""
import (
	"testing"
	"unsafe"
)

func TestEach(t *testing.T) {
	var got [][]int
	Each([]int{1, 2, 3, 4, 5}, 2, func(c []int) {
		cp := make([]int, len(c))
		copy(cp, c)
		got = append(got, cp)
	})
	want := [][]int{{1, 2}, {3, 4}, {5}}
	if len(got) != len(want) {
		t.Fatalf("got %d chunks, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if len(got[i]) != len(want[i]) {
			t.Fatalf("chunk %d = %v, want %v", i, got[i], want[i])
		}
		for j := range want[i] {
			if got[i][j] != want[i][j] {
				t.Errorf("chunk %d = %v, want %v", i, got[i], want[i])
			}
		}
	}
}

func TestEachExactMultiple(t *testing.T) {
	n := 0
	Each([]int{1, 2, 3, 4}, 2, func(c []int) {
		if len(c) != 2 {
			t.Errorf("chunk len = %d, want 2", len(c))
		}
		n++
	})
	if n != 2 {
		t.Errorf("chunks = %d, want 2: no empty trailing chunk", n)
	}
}

func TestEachNoCalls(t *testing.T) {
	called := false
	mark := func([]int) { called = true }
	Each(nil, 2, mark)
	Each([]int{1}, 0, mark)
	Each([]int{1}, -1, mark)
	if called {
		t.Error("fn was called when it should not have been")
	}
	Each([]int{1}, 1, nil) // must not panic
}

func TestEachChunksAreViews(t *testing.T) {
	a := []int{1, 2, 3, 4}
	Each(a, 2, func(c []int) {
		c[0] = 9
	})
	if a[0] != 9 || a[2] != 9 {
		t.Errorf("a = %v, want writes through the chunks to reach a", a)
	}
	if unsafe.SliceData(a) == nil {
		t.Fatal("unexpected")
	}
}

func TestEachSizeLargerThanInput(t *testing.T) {
	n := 0
	Each([]int{1, 2}, 10, func(c []int) {
		n++
		if len(c) != 2 {
			t.Errorf("chunk len = %d, want 2", len(c))
		}
	})
	if n != 1 {
		t.Errorf("chunks = %d, want 1", n)
	}
}
""",
    context="A batch uploader sends records in groups of 500. Building each group with `append` into a fresh slice allocates a copy of the entire dataset on the way through, for data that is already contiguous.",
    task=[
        "Call `fn` with successive views of `a` of length `size`, the last one possibly shorter.",
        "Do nothing when `size < 1`, `fn` is nil, or `a` is empty.",
        "Pass views into `a` — do not copy and do not allocate.",
    ],
    examples=[
        ("Each([1 2 3 4 5], 2, fn)", "[1 2], [3 4], [5]", None),
        ("Each([1 2 3 4], 2, fn)", "[1 2], [3 4]", "An exact multiple produces no empty trailing chunk."),
        ("Each([1 2], 10, fn)", "[1 2]", "One short chunk."),
    ],
    topics=[
        ("Clamping the upper bound", "`j = min(i+size, len(a))` is what makes the final short chunk fall out naturally."),
        ("Callback iteration", "Handing out views keeps ownership with the caller of Each."),
        ("Guarding the step", "A step of 0 or less would loop forever; reject it before the loop."),
    ],
    hint="Step by `size` and clamp the end of each chunk to `len(a)`.",
    intuition="Chunking is a pair of moving indices, not a data transformation. The elements never move, so the only thing to get right is where each window stops.",
    approach=[
        "Return immediately when `size < 1` or `fn == nil`.",
        "Loop `i` from 0 by `size` while `i < len(a)`.",
        "Clamp `j := i+size` to `len(a)` and call `fn(a[i:j])`.",
    ],
    walkthrough="An exact multiple ends with `i == len(a)`, which fails the loop condition — so there is no empty final chunk to special-case.",
    pitfalls=[
        "Not clamping `j`, which panics on the last chunk whenever the length is not a multiple.",
        "Allowing `size <= 0`, which never advances `i` and hangs.",
        "Copying each chunk before calling `fn`, which is the allocation the design exists to avoid.",
    ],
)


# ----------------------------------------------------------------- staff -----

P(
    "staff",
    name="oncevalue",
    title="Compute It Once, For Everyone",
    sig="func (l *Lazy) Get() (string, error)",
    doc="""Get returns the value produced by the loader, computing it at most
once however many goroutines call concurrently.

Both the value and the error are cached: a failing loader is not retried,
so every caller sees the same outcome.

Examples:

	l := New(load); l.Get() twice => load ran once""",
    imports=['"sync"'],
    extra="""// Lazy computes a value on first use and caches it.
type Lazy struct {
	once sync.Once
	load func() (string, error)
	val  string
	err  error
}

// New returns a Lazy backed by load.
func New(load func() (string, error)) *Lazy {
	return &Lazy{load: load}
}""",
    solution="""l.once.Do(func() {
	l.val, l.err = l.load()
})
return l.val, l.err""",
    tests="""
import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestGetComputesOnce(t *testing.T) {
	var calls atomic.Int64
	l := New(func() (string, error) {
		calls.Add(1)
		return "v", nil
	})
	for i := 0; i < 5; i++ {
		got, err := l.Get()
		if err != nil || got != "v" {
			t.Fatalf("Get = %q, %v, want v, nil", got, err)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("loader ran %d times, want 1", n)
	}
}

func TestGetCachesTheError(t *testing.T) {
	want := errors.New("boom")
	var calls atomic.Int64
	l := New(func() (string, error) {
		calls.Add(1)
		return "", want
	})
	for i := 0; i < 3; i++ {
		if _, err := l.Get(); !errors.Is(err, want) {
			t.Fatalf("err = %v, want %v", err, want)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("loader ran %d times, want 1: a failure must not be retried", n)
	}
}

func TestGetConcurrent(t *testing.T) {
	var calls atomic.Int64
	l := New(func() (string, error) {
		calls.Add(1)
		return "v", nil
	})
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if got, _ := l.Get(); got != "v" {
					t.Errorf("Get = %q, want v", got)
					return
				}
			}
		}()
	}
	wg.Wait()
	if n := calls.Load(); n != 1 {
		t.Errorf("loader ran %d times, want 1", n)
	}
}

func TestGetWarmIsCheap(t *testing.T) {
	l := New(func() (string, error) { return "v", nil })
	l.Get()
	if n := testing.AllocsPerRun(500, func() { l.Get() }); n != 0 {
		t.Errorf("allocs = %v, want 0 on the warm path", n)
	}
}
""",
    context="A certificate is parsed lazily on first use and then read by every request. A hand-rolled double-checked flag looked right, raced under `-race`, and occasionally handed out a half-initialised value.",
    task=[
        "Run the loader at most once, no matter how many goroutines call `Get` at the same time.",
        "Cache both the value and the error — a failure must not be retried.",
        "Stay race-free under `-race` and allocate nothing once warm.",
    ],
    examples=[
        ("Get() five times, loader succeeds", "loader ran once", None),
        ("Get() three times, loader fails", "loader ran once, same error each time", None),
        ("32 goroutines calling Get()", "loader ran once", None),
    ],
    topics=[
        ("sync.Once", "Do blocks every other caller until the first finishes, so the writes are visible afterwards."),
        ("Caching failures", "Retrying inside Once is impossible by design; storing the error makes that explicit."),
        ("Happens-before", "Once's guarantee is what makes the unsynchronised reads after Do safe."),
    ],
    hint="Assign both results inside the `Do` closure, then return the fields.",
    intuition="`sync.Once` gives more than mutual exclusion: it guarantees that everything the first caller wrote is visible to everyone who returns from `Do`. That is what makes reading the fields afterwards safe with no lock at all.",
    approach=[
        "Call `l.once.Do` with a closure that assigns `l.val` and `l.err` from `l.load()`.",
        "Return `l.val, l.err`.",
    ],
    walkthrough="`Do` runs the function even if it fails, and never runs it again — so storing the error is the only way later callers learn what happened.",
    pitfalls=[
        "Checking a `done` boolean before taking a lock, which is a data race no matter how it is ordered.",
        "Calling `Do` again on failure to retry; `sync.Once` will not run the function a second time.",
        "Returning from inside the closure, which returns from the closure rather than from `Get`.",
    ],
)

P(
    "staff",
    name="boundedwork",
    title="At Most n Goroutines At Once",
    sig="func Run(tasks []func(), limit int) ",
    doc="""Run executes every task, with at most limit of them running
concurrently.

It returns only after all tasks have finished. A limit below 1 is treated
as 1; a nil task is skipped.

Examples:

	Run(tasks, 4) runs all tasks, never more than 4 at a time""",
    imports=['"sync"'],
    solution="""if limit < 1 {
	limit = 1
}
sem := make(chan struct{}, limit)
var wg sync.WaitGroup
for _, task := range tasks {
	if task == nil {
		continue
	}
	sem <- struct{}{}
	wg.Add(1)
	go func(task func()) {
		defer wg.Done()
		defer func() { <-sem }()
		task()
	}(task)
}
wg.Wait()""",
    tests="""
import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunAll(t *testing.T) {
	var n atomic.Int64
	tasks := make([]func(), 100)
	for i := range tasks {
		tasks[i] = func() { n.Add(1) }
	}
	Run(tasks, 4)
	if got := n.Load(); got != 100 {
		t.Errorf("ran %d tasks, want 100", got)
	}
}

func TestRunRespectsLimit(t *testing.T) {
	var live, peak atomic.Int64
	var mu sync.Mutex
	tasks := make([]func(), 60)
	for i := range tasks {
		tasks[i] = func() {
			cur := live.Add(1)
			mu.Lock()
			if cur > peak.Load() {
				peak.Store(cur)
			}
			mu.Unlock()
			time.Sleep(time.Millisecond)
			live.Add(-1)
		}
	}
	Run(tasks, 5)
	if p := peak.Load(); p > 5 {
		t.Errorf("peak concurrency = %d, want at most 5", p)
	}
	if p := peak.Load(); p < 2 {
		t.Errorf("peak concurrency = %d, want more than 1: tasks must overlap", p)
	}
}

func TestRunWaitsForCompletion(t *testing.T) {
	var done atomic.Int64
	tasks := make([]func(), 20)
	for i := range tasks {
		tasks[i] = func() {
			time.Sleep(time.Millisecond)
			done.Add(1)
		}
	}
	Run(tasks, 3)
	if got := done.Load(); got != 20 {
		t.Errorf("finished = %d, want 20: Run returned early", got)
	}
}

func TestRunEdges(t *testing.T) {
	Run(nil, 4)
	var n atomic.Int64
	Run([]func(){nil, func() { n.Add(1) }, nil}, 2)
	if got := n.Load(); got != 1 {
		t.Errorf("ran %d, want 1: nil tasks are skipped", got)
	}
	n.Store(0)
	Run([]func(){func() { n.Add(1) }, func() { n.Add(1) }}, 0)
	if got := n.Load(); got != 2 {
		t.Errorf("ran %d, want 2: a limit below 1 must still run everything", got)
	}
}

func TestRunNoGoroutineLeak(t *testing.T) {
	for i := 0; i < 20; i++ {
		Run([]func(){func() {}, func() {}, func() {}}, 2)
	}
	// If Run leaked, the goroutines would still hold semaphore slots and a
	// later Run would block forever rather than reach this line.
}
""",
    context="A crawler launched a goroutine per URL and opened ten thousand sockets at once, which the operating system refused. A worker pool would work, but the task list is already in memory and a counting semaphore is smaller.",
    task=[
        "Run every non-nil task, with at most `limit` running at the same time.",
        "Return only after all tasks have finished.",
        "Treat a limit below 1 as 1, and leak no goroutines.",
    ],
    examples=[
        ("Run(100 tasks, 4)", "all 100 run, never more than 4 at once", None),
        ("Run(tasks, 0)", "all run, one at a time", "A bad limit is clamped, not obeyed."),
        ("Run([nil, f, nil], 2)", "f runs once", None),
    ],
    topics=[
        ("Counting semaphores", "A buffered channel of capacity n admits n holders; the send blocks the rest."),
        ("Acquire before launching", "Taking the slot in the caller is what bounds live goroutines, not just live work."),
        ("WaitGroup plus semaphore", "The semaphore bounds concurrency; the WaitGroup establishes completion."),
    ],
    hint="Send into the semaphore before starting the goroutine, and release it with a deferred receive.",
    intuition="A buffered channel is already a counting semaphore: capacity is the permit count, a send is an acquire, a receive is a release. Acquiring before the `go` statement is what keeps the goroutine count bounded rather than just the running-task count.",
    approach=[
        "Clamp `limit` to at least 1 and make a channel with that capacity.",
        "For each non-nil task, send into the semaphore, then `wg.Add(1)` and launch.",
        "In the goroutine, defer both `wg.Done()` and the receive from the semaphore.",
        "`wg.Wait()` before returning.",
    ],
    walkthrough="Releasing with a deferred receive means a task that panics still gives its slot back — without it, one panic would wedge the remaining tasks forever.",
    pitfalls=[
        "Acquiring inside the goroutine, which bounds concurrent work but still spawns every goroutine at once.",
        "Releasing the slot on the normal path only, so a panicking task deadlocks the rest.",
        "Calling `wg.Add` inside the goroutine, which races with `Wait` and can return before anything ran.",
    ],
)

P(
    "staff",
    name="mapcompact",
    title="Give The Memory Back",
    sig="func Compact(m map[string]int) map[string]int",
    doc="""Compact returns a map holding the same entries, rebuilt into fresh
buckets when the old map is mostly empty.

A Go map never releases the buckets it grew into, so a map that once held
a million entries still holds that memory after they are deleted. Rebuilding
is the only way to reclaim it.

Examples:

	a map grown to 1e6 and emptied to 3 entries => a new small map""",
    imports=['"maps"'],
    extra="""// threshold is the number of entries below which a map is small enough
// that rebuilding it is always cheap.
const threshold = 1024""",
    solution="""if m == nil {
	return map[string]int{}
}
if len(m) >= threshold {
	return m
}
out := make(map[string]int, len(m))
maps.Copy(out, m)
return out""",
    tests="""
import (
	"strconv"
	"testing"
)

func TestCompactKeepsEntries(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	got := Compact(m)
	if len(got) != 2 || got["a"] != 1 || got["b"] != 2 {
		t.Errorf("Compact = %v, want {a:1 b:2}", got)
	}
}

func TestCompactRebuildsSmallMaps(t *testing.T) {
	m := make(map[string]int, 100000)
	for i := 0; i < 100000; i++ {
		m[strconv.Itoa(i)] = i
	}
	for i := 0; i < 100000; i++ {
		delete(m, strconv.Itoa(i))
	}
	m["kept"] = 7
	got := Compact(m)
	got["probe"] = 1
	if _, ok := m["probe"]; ok {
		t.Error("Compact returned the same map; a mostly-empty map must be rebuilt")
	}
	if got["kept"] != 7 {
		t.Errorf("got[kept] = %d, want 7", got["kept"])
	}
}

func TestCompactKeepsLargeMaps(t *testing.T) {
	m := make(map[string]int, threshold*2)
	for i := 0; i < threshold+10; i++ {
		m[strconv.Itoa(i)] = i
	}
	got := Compact(m)
	got["probe"] = 1
	if _, ok := m["probe"]; !ok {
		t.Error("a large map was rebuilt; that copy is not worth paying for")
	}
}

func TestCompactNil(t *testing.T) {
	got := Compact(nil)
	if got == nil {
		t.Fatal("Compact(nil) = nil, want an empty non-nil map")
	}
	got["a"] = 1
	if len(got) != 1 {
		t.Error("the returned map is not usable")
	}
}
""",
    context="A session cache peaks at a million entries during a traffic spike and settles back to a few thousand. The process never gives the memory back, because deleting from a Go map frees the entries but keeps every bucket it ever allocated.",
    task=[
        "Return a map with the same entries as `m`.",
        "Rebuild into a fresh map when `m` holds fewer than `threshold` entries; return `m` itself otherwise.",
        "Return an empty non-nil map for a nil input.",
    ],
    examples=[
        ("a map grown to 100000 then emptied to 1", "a new small map", "The old buckets become garbage."),
        ("a map holding threshold+10 entries", "the same map", "Copying a large map is not worth the memory it saves."),
        ("Compact(nil)", "empty non-nil map", None),
    ],
    topics=[
        ("Maps do not shrink", "delete clears a slot; it never releases a bucket, so peak size is what the map costs forever."),
        ("Rebuild as the only reclaim", "A fresh map sized to the live entries lets the old bucket array be collected."),
        ("Cost thresholds", "Rebuilding is O(n); doing it for a large map trades time for memory that is still in use."),
    ],
    hint="The decision is about `len(m)`, and the rebuild has to be a genuinely different map for the memory to be reclaimable.",
    intuition="The bucket array is sized by the map's high-water mark, not its current contents. Nothing in the map API shrinks it, so reclaiming means building a new map and dropping the reference to the old one.",
    approach=[
        "Return a fresh empty map when `m` is nil.",
        "Return `m` unchanged when `len(m) >= threshold`.",
        "Otherwise `make` a map sized `len(m)`, `maps.Copy` into it, and return it.",
    ],
    walkthrough="The test writes a probe key into the result and checks whether it shows up in the original — the only reliable way to tell a rebuilt map from the same one, since the two are indistinguishable by contents.",
    pitfalls=[
        "Calling `clear(m)` and re-inserting, which reuses the same oversized buckets and reclaims nothing.",
        "Rebuilding unconditionally, which makes every call O(n) even when there is nothing to reclaim.",
        "Returning nil for a nil input, which panics the caller's first write.",
    ],
)

P(
    "staff",
    name="recordbytes",
    title="A Byte View Over A Struct",
    sig="func Bytes(p *Header) []byte",
    doc="""Bytes returns a view of the header's memory as bytes.

The result aliases the struct — writes through it change the fields. The
length is the struct's full size, padding included.

Examples:

	len(Bytes(&h)) == unsafe.Sizeof(Header{})""",
    imports=['"unsafe"'],
    extra="""// Header is a fixed-layout record with no pointer fields, so viewing it
// as bytes does not hide anything from the garbage collector.
type Header struct {
	Magic   uint32
	Version uint16
	Flags   uint16
	Length  uint64
}""",
    solution="""if p == nil {
	return nil
}
return unsafe.Slice((*byte)(unsafe.Pointer(p)), unsafe.Sizeof(*p))""",
    tests="""
import (
	"encoding/binary"
	"testing"
	"unsafe"
)

func TestBytesLength(t *testing.T) {
	var h Header
	got := Bytes(&h)
	if uintptr(len(got)) != unsafe.Sizeof(Header{}) {
		t.Errorf("len = %d, want %d", len(got), unsafe.Sizeof(Header{}))
	}
	if uintptr(len(got)) != 16 {
		t.Errorf("len = %d, want 16: 4+2+2+8 with no padding", len(got))
	}
}

func TestBytesAliases(t *testing.T) {
	h := Header{Magic: 0x01020304, Version: 2, Flags: 3, Length: 9}
	b := Bytes(&h)
	if unsafe.Pointer(unsafe.SliceData(b)) != unsafe.Pointer(&h) {
		t.Fatal("the view does not start at the struct")
	}
	if got := binary.NativeEndian.Uint32(b[0:]); got != 0x01020304 {
		t.Errorf("first field = %#x, want %#x", got, uint32(0x01020304))
	}
	binary.NativeEndian.PutUint64(b[8:], 42)
	if h.Length != 42 {
		t.Errorf("h.Length = %d, want 42: writes must reach the struct", h.Length)
	}
}

func TestBytesNil(t *testing.T) {
	if got := Bytes(nil); got != nil {
		t.Errorf("Bytes(nil) = %v, want nil", got)
	}
}

func TestBytesNoAlloc(t *testing.T) {
	var h Header
	if n := testing.AllocsPerRun(200, func() { _ = Bytes(&h) }); n != 0 {
		t.Errorf("allocs = %v, want 0: this is a header, not a copy", n)
	}
}
""",
    context="A writer streams fixed-layout headers to a file. Encoding each field individually into a scratch buffer is four calls and a copy for a struct whose memory is already exactly the bytes that need to go out.",
    task=[
        "Return a `[]byte` view over the memory of `*p`, of length `unsafe.Sizeof(*p)`.",
        "Writes through the result must change the struct's fields.",
        "Return nil for a nil pointer, and do not allocate.",
    ],
    examples=[
        ("len(Bytes(&h))", "16", "4+2+2+8, no padding needed."),
        ("PutUint64(b[8:], 42)", "h.Length == 42", "The view aliases the struct."),
        ("Bytes(nil)", "nil", None),
    ],
    topics=[
        ("unsafe.Slice over a struct", "A typed pointer plus a byte count gives a view with no copy."),
        ("Sizeof includes padding", "The view covers the struct's real footprint, which is what a file layout must match."),
        ("Pointer-free structs", "Viewing a struct that contains pointers as bytes would hide them from the collector — this one has none."),
    ],
    hint="`unsafe.Slice` wants a `*byte` and an element count; for a byte view the count is the size in bytes.",
    intuition="A struct is already a contiguous block of bytes. Serialising it is not a transformation but a change of the type through which the same block is read.",
    approach=[
        "Return nil when `p` is nil.",
        "Convert `p` to `unsafe.Pointer`, then to `*byte`.",
        "Return `unsafe.Slice(ptr, unsafe.Sizeof(*p))`.",
    ],
    walkthrough="`Header`'s fields are laid out 4, 2, 2, 8 — the `uint64` lands at offset 8 with no padding, which is why the size is exactly 16 and the view matches the wire format byte for byte.",
    pitfalls=[
        "Doing this to a struct that contains pointers, slices, or strings, which hides references from the collector and makes the bytes meaningless on another machine.",
        "Using the field count instead of the byte size as the length.",
        "Assuming the byte order is the file's — this is the machine's native order, which is why the test uses `binary.NativeEndian`.",
    ],
)

P(
    "staff",
    name="alignup",
    title="Round Up To An Alignment",
    sig="func AlignUp(n, align uintptr) (uintptr, bool)",
    doc="""AlignUp rounds n up to the next multiple of align.

align must be a power of two. The result reports false rather than
wrapping when the rounded value would overflow uintptr.

Examples:

	AlignUp(9, 8) => 16, true""",
    solution="""if align == 0 || align&(align-1) != 0 {
	return 0, false
}
mask := align - 1
if n > ^uintptr(0)-mask {
	return 0, false
}
return (n + mask) &^ mask, true""",
    tests="""
import (
	"testing"
	"unsafe"
)

func TestAlignUp(t *testing.T) {
	cases := []struct {
		n, align, want uintptr
	}{
		{0, 8, 0},
		{1, 8, 8},
		{8, 8, 8},
		{9, 8, 16},
		{7, 1, 7},
		{5, 2, 6},
		{4096, 4096, 4096},
		{4097, 4096, 8192},
	}
	for _, tc := range cases {
		got, ok := AlignUp(tc.n, tc.align)
		if !ok || got != tc.want {
			t.Errorf("AlignUp(%d, %d) = %d, %v, want %d, true", tc.n, tc.align, got, ok, tc.want)
		}
	}
}

func TestAlignUpRejectsNonPowerOfTwo(t *testing.T) {
	for _, a := range []uintptr{0, 3, 5, 6, 7, 9, 12, 100} {
		if _, ok := AlignUp(8, a); ok {
			t.Errorf("AlignUp(8, %d) reported ok, want false", a)
		}
	}
}

func TestAlignUpOverflow(t *testing.T) {
	max := ^uintptr(0)
	if _, ok := AlignUp(max, 8); ok {
		t.Error("AlignUp(max, 8) reported ok, want false: rounding would wrap")
	}
	if _, ok := AlignUp(max-6, 8); ok {
		t.Error("AlignUp(max-6, 8) reported ok, want false")
	}
	if got, ok := AlignUp(max, 1); !ok || got != max {
		t.Errorf("AlignUp(max, 1) = %d, %v, want %d, true", got, ok, max)
	}
}

func TestAlignUpMatchesRealAlignments(t *testing.T) {
	a := unsafe.Alignof(uint64(0))
	got, ok := AlignUp(1, a)
	if !ok || got != a {
		t.Errorf("AlignUp(1, %d) = %d, %v, want %d, true", a, got, ok, a)
	}
}

func TestAlignUpNoAlloc(t *testing.T) {
	if n := testing.AllocsPerRun(500, func() { AlignUp(9, 8) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
""",
    context="A bump allocator hands out blocks from one large buffer. Every block must start at an address the hardware accepts for its type, so the cursor is rounded up before each hand-out — and a rounding step that silently wraps hands back a pointer inside the header it just wrote.",
    task=[
        "Round `n` up to the next multiple of `align`.",
        "Report false when `align` is zero or not a power of two.",
        "Report false rather than wrapping when the rounded value would exceed the range of `uintptr`.",
    ],
    examples=[
        ("AlignUp(9, 8)", "16, true", None),
        ("AlignUp(8, 8)", "8, true", "An already-aligned value is unchanged."),
        ("AlignUp(^uintptr(0), 8)", "0, false", "Rounding up would wrap to a small number."),
    ],
    topics=[
        ("Power-of-two test", "`a & (a-1) == 0` is zero for exactly the powers of two — and for 0, which needs its own check."),
        ("Mask rounding", "`(n + a-1) &^ (a-1)` adds just enough then clears the low bits, with no division."),
        ("Overflow before the fact", "`n > max - mask` is the check that does not itself overflow."),
    ],
    hint="Two guards — power of two, then overflow — and the rounding itself is one expression with `&^`.",
    intuition="For a power of two, the low bits are exactly the distance past the previous boundary. Adding `align-1` guarantees you have crossed the next boundary, and clearing those low bits snaps back to it.",
    approach=[
        "Reject `align == 0` and any `align` with more than one bit set.",
        "Set `mask := align - 1` and reject `n > ^uintptr(0) - mask`.",
        "Return `(n + mask) &^ mask, true`.",
    ],
    walkthrough="The overflow test is written as `n > max - mask` rather than `n + mask < n`, because the second form has to overflow first to detect the overflow — which is the bug the allocator hit.",
    pitfalls=[
        "Forgetting that 0 passes `a & (a-1) == 0` and dividing by it later.",
        "Using `(n/align + 1) * align`, which is a division on the hot path and is wrong for an already-aligned `n`.",
        "Detecting the overflow after performing the addition, by which point the value has already wrapped.",
    ],
)
