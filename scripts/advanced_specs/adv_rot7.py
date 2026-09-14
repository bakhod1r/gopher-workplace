"""10-advanced-topics — rotation 7: 5 puzzles per level."""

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
    name="lastindex",
    title="Search From The Back",
    sig="func LastIndex(b []byte, c byte) int",
    doc="""LastIndex returns the index of the final occurrence of c in b, or -1.

The scan runs from the end so the first match found is already the answer.

Examples:

	LastIndex([]byte("abcb"), 'b') => 3""",
    solution="""for i := len(b) - 1; i >= 0; i-- {
	if b[i] == c {
		return i
	}
}
return -1""",
    tests="""
import "testing"

func TestLastIndex(t *testing.T) {
	cases := []struct {
		in   string
		c    byte
		want int
	}{
		{"abcb", 'b', 3},
		{"abc", 'a', 0},
		{"abc", 'z', -1},
		{"", 'a', -1},
		{"aaa", 'a', 2},
	}
	for _, tc := range cases {
		if got := LastIndex([]byte(tc.in), tc.c); got != tc.want {
			t.Errorf("LastIndex(%q, %q) = %d, want %d", tc.in, tc.c, got, tc.want)
		}
	}
}

func TestLastIndexNil(t *testing.T) {
	if got := LastIndex(nil, 'a'); got != -1 {
		t.Errorf("LastIndex(nil) = %d, want -1", got)
	}
}

func TestLastIndexNoAlloc(t *testing.T) {
	b := []byte("hello world")
	if n := testing.AllocsPerRun(100, func() { LastIndex(b, 'o') }); n != 0 {
		t.Errorf("allocs = %v, want 0: scanning must not allocate", n)
	}
}
""",
    context="A log parser needs the last separator on a line so it can split off the trailing field. Scanning forward and remembering the newest hit works, but the backward scan is shorter and stops sooner.",
    task=[
        "Return the index of the last byte in `b` equal to `c`.",
        "Return -1 when `c` does not appear, including for a nil or empty slice.",
        "Do not allocate.",
    ],
    examples=[
        ("LastIndex([]byte(\"abcb\"), 'b')", "3", None),
        ("LastIndex([]byte(\"abc\"), 'z')", "-1", None),
        ("LastIndex(nil, 'a')", "-1", "An empty slice has no occurrences."),
    ],
    topics=[
        ("Descending loops", "`i := len(b)-1; i >= 0; i--` visits every index exactly once, newest first."),
        ("Sentinel returns", "-1 is out of the valid index range, so it can stand for \"absent\"."),
        ("Allocation-free scans", "Indexing a slice reads memory that already exists."),
    ],
    hint="Start at `len(b)-1` and return on the first match.",
    intuition="Reading backward, the first match you meet is the last match in the slice, so there is nothing to remember and nothing to overwrite.",
    approach=[
        "Loop `i` from `len(b)-1` down to 0.",
        "Return `i` on the first `b[i] == c`.",
        "Return -1 after the loop.",
    ],
    walkthrough="For `\"aaa\"` the loop starts at index 2, matches immediately, and returns 2 — the other two matches are never examined.",
    pitfalls=[
        "Starting at `len(b)` and panicking on the first read.",
        "Using `i > 0` and missing a match at index 0.",
        "Returning 0 instead of -1 for \"not found\", which collides with a real hit at index 0.",
    ],
)

P(
    "junior",
    name="trimprefix",
    title="Cut The Prefix Without Copying",
    sig="func TrimPrefix(b, prefix []byte) []byte",
    doc="""TrimPrefix returns b with prefix removed from the front, if present.

The result is a view into b — no bytes are copied. When prefix does not
match, b is returned unchanged.

Examples:

	TrimPrefix([]byte("id=7"), []byte("id=")) => []byte("7")""",
    imports=['"bytes"'],
    solution="""if len(prefix) <= len(b) && bytes.Equal(b[:len(prefix)], prefix) {
	return b[len(prefix):]
}
return b""",
    tests="""
import (
	"testing"
	"unsafe"
)

func TestTrimPrefix(t *testing.T) {
	cases := []struct{ in, prefix, want string }{
		{"id=7", "id=", "7"},
		{"id=7", "no", "id=7"},
		{"ab", "abc", "ab"},
		{"abc", "abc", ""},
		{"abc", "", "abc"},
	}
	for _, tc := range cases {
		got := TrimPrefix([]byte(tc.in), []byte(tc.prefix))
		if string(got) != tc.want {
			t.Errorf("TrimPrefix(%q, %q) = %q, want %q", tc.in, tc.prefix, got, tc.want)
		}
	}
}

func TestTrimPrefixIsAView(t *testing.T) {
	b := []byte("id=7")
	got := TrimPrefix(b, []byte("id="))
	if unsafe.SliceData(got) != &b[3] {
		t.Error("result is a copy; it must point into b")
	}
}

func TestTrimPrefixNoAlloc(t *testing.T) {
	b := []byte("id=7")
	p := []byte("id=")
	if n := testing.AllocsPerRun(100, func() { TrimPrefix(b, p) }); n != 0 {
		t.Errorf("allocs = %v, want 0: reslicing does not allocate", n)
	}
}
""",
    context="A wire decoder strips a fixed tag from millions of small records. Copying the remainder each time doubles the parser's memory traffic for no reason — the bytes are already in the buffer.",
    task=[
        "Return `b` with `prefix` removed from the front when `b` starts with `prefix`.",
        "Return `b` unchanged otherwise, including when `prefix` is longer than `b`.",
        "Return a view into `b`, not a copy, and do not allocate.",
    ],
    examples=[
        ("TrimPrefix([]byte(\"id=7\"), []byte(\"id=\"))", "[]byte(\"7\")", None),
        ("TrimPrefix([]byte(\"id=7\"), []byte(\"no\"))", "[]byte(\"id=7\")", "No match, so nothing is cut."),
        ("TrimPrefix([]byte(\"ab\"), []byte(\"abc\"))", "[]byte(\"ab\")", "A prefix longer than the input cannot match."),
    ],
    topics=[
        ("Reslicing", "`b[n:]` builds a new header over the same array — no copy, no allocation."),
        ("bytes.Equal", "Compares contents; slicing to the prefix length first keeps the comparison in range."),
        ("Length guards", "The length check must come before the slice, or `b[:len(prefix)]` panics."),
    ],
    hint="Guard `len(prefix) <= len(b)` first, then compare and reslice.",
    intuition="Removing a prefix is not an edit to the data — it is a change of where the view starts. Move the start forward and the bytes stay where they are.",
    approach=[
        "If `len(prefix) > len(b)`, no match is possible; return `b`.",
        "Compare `b[:len(prefix)]` with `prefix` using `bytes.Equal`.",
        "On a match return `b[len(prefix):]`, otherwise `b`.",
    ],
    walkthrough="An empty prefix matches trivially and `b[0:]` is `b`, so the empty case needs no special branch.",
    pitfalls=[
        "Slicing before the length check, which panics when the prefix is longer.",
        "Building the result with `append(nil, ...)`, which copies and allocates.",
        "Comparing with `==`, which slices do not support.",
    ],
)

P(
    "junior",
    name="structsize",
    title="Ask The Compiler How Big",
    sig="func Sizes() (small, big uintptr)",
    doc="""Sizes reports unsafe.Sizeof for the two package types.

Sizeof is a compile-time constant: it is the number of bytes the type
occupies, padding included, not the size of anything it points at.

Examples:

	small is unsafe.Sizeof(Small{})""",
    imports=['"unsafe"'],
    extra="""// Small holds two bytes.
type Small struct {
	A byte
	B byte
}

// Big holds a byte and a 64-bit counter.
type Big struct {
	A byte
	N uint64
}""",
    solution="""return unsafe.Sizeof(Small{}), unsafe.Sizeof(Big{})""",
    tests="""
import (
	"testing"
	"unsafe"
)

func TestSizes(t *testing.T) {
	small, big := Sizes()
	if small != unsafe.Sizeof(Small{}) {
		t.Errorf("small = %d, want %d", small, unsafe.Sizeof(Small{}))
	}
	if big != unsafe.Sizeof(Big{}) {
		t.Errorf("big = %d, want %d", big, unsafe.Sizeof(Big{}))
	}
}

func TestSizesPadding(t *testing.T) {
	small, big := Sizes()
	if small != 2 {
		t.Errorf("small = %d, want 2: two bytes need no padding", small)
	}
	if big <= 9 {
		t.Errorf("big = %d, want more than 9: the uint64 must be aligned", big)
	}
}

func TestSizesNoAlloc(t *testing.T) {
	if n := testing.AllocsPerRun(100, func() { Sizes() }); n != 0 {
		t.Errorf("allocs = %v, want 0: Sizeof is a constant", n)
	}
}
""",
    context="A team argues about why a struct holding one byte and one counter costs 16 bytes per element in a large array. The fastest way to end the argument is to print the numbers the compiler already knows.",
    task=[
        "Return `unsafe.Sizeof(Small{})` and `unsafe.Sizeof(Big{})`.",
        "Do not compute the sizes by hand — ask the compiler.",
        "Do not allocate.",
    ],
    examples=[
        ("unsafe.Sizeof(Small{})", "2", "Two bytes, alignment 1, no padding."),
        ("unsafe.Sizeof(Big{})", "16", "The uint64 must start at an 8-byte boundary."),
        ("Sizes()", "2, 16", None),
    ],
    topics=[
        ("unsafe.Sizeof", "A compile-time constant of type uintptr — no runtime work, no allocation."),
        ("Alignment and padding", "A field starts at a multiple of its alignment; the struct is padded to a multiple of its own."),
        ("Shallow size", "Sizeof a pointer or slice measures the header, not what it refers to."),
    ],
    hint="`unsafe.Sizeof` takes a value, so pass a zero literal like `Small{}`.",
    intuition="Layout is decided at compile time, so the size is available at compile time too. `Sizeof` is that number — an expression the compiler folds to a constant.",
    approach=[
        "Return `unsafe.Sizeof(Small{})` for the first result.",
        "Return `unsafe.Sizeof(Big{})` for the second.",
    ],
    walkthrough="`Big` is `byte`, 7 bytes of padding, then the `uint64`: 16 bytes for 9 bytes of data. `Small` needs no padding because both fields have alignment 1.",
    pitfalls=[
        "Adding the field sizes by hand and forgetting padding.",
        "Passing a type name instead of a value — `Sizeof` needs an expression.",
        "Believing Sizeof of a slice grows with its length; it is always the 3-word header.",
    ],
)

P(
    "junior",
    name="zeroslice",
    title="Blank It Without Reallocating",
    sig="func Zero(b []int) []int",
    doc="""Zero sets every element of b to 0 and returns b.

Length and capacity are unchanged — the same backing array is reused, so
the caller's other views of it see the zeros too.

Examples:

	Zero([]int{1, 2}) => []int{0, 0}""",
    solution="""clear(b)
return b""",
    tests="""
import (
	"testing"
	"unsafe"
)

func TestZero(t *testing.T) {
	b := []int{1, 2, 3}
	got := Zero(b)
	for i, v := range got {
		if v != 0 {
			t.Errorf("got[%d] = %d, want 0", i, v)
		}
	}
	if len(got) != 3 {
		t.Errorf("len = %d, want 3: length must not change", len(got))
	}
}

func TestZeroKeepsBackingArray(t *testing.T) {
	b := make([]int, 3, 8)
	got := Zero(b)
	if unsafe.SliceData(got) != unsafe.SliceData(b) {
		t.Error("a new array was allocated; reuse the caller's")
	}
	if cap(got) != 8 {
		t.Errorf("cap = %d, want 8", cap(got))
	}
}

func TestZeroEmpty(t *testing.T) {
	if got := Zero(nil); len(got) != 0 {
		t.Errorf("len = %d, want 0", len(got))
	}
}

func TestZeroNoAlloc(t *testing.T) {
	b := make([]int, 64)
	if n := testing.AllocsPerRun(100, func() { Zero(b) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
""",
    context="A frame buffer is reused every tick. Reallocating it each time hands the garbage collector a fresh megabyte 60 times a second; blanking the one that already exists costs a memclr.",
    task=[
        "Set every element of `b` to 0.",
        "Return `b` with its length and capacity unchanged.",
        "Reuse the caller's backing array — do not allocate.",
    ],
    examples=[
        ("Zero([]int{1,2})", "[0 0]", None),
        ("Zero(make([]int,3,8))", "len 3, cap 8", "The header is untouched."),
        ("Zero(nil)", "empty", "Nothing to clear."),
    ],
    topics=[
        ("The clear builtin", "`clear(s)` writes the zero value to every element in `s[:len(s)]`."),
        ("Backing arrays", "A slice does not own its array exclusively; blanking it is visible through every view."),
        ("Reuse over reallocation", "Reusing storage keeps allocation counts flat in hot loops."),
    ],
    hint="One builtin does the whole job.",
    intuition="Zeroing is a write over memory that already exists. `clear` is the direct spelling of that, and the runtime turns it into a single bulk memclr.",
    approach=[
        "Call `clear(b)`.",
        "Return `b`.",
    ],
    walkthrough="`clear` on a nil slice is a no-op because `len(nil)` is 0, so the empty case needs no guard.",
    pitfalls=[
        "Returning `make([]int, len(b))`, which allocates and drops the caller's array.",
        "Reslicing to `b[:0]`, which hides the elements instead of zeroing them.",
        "Assuming `clear` also resets capacity — it does not touch the header at all.",
    ],
)

P(
    "junior",
    name="samepointee",
    title="Two Pointers, One Variable",
    sig="func Same(a, b *int) bool",
    doc="""Same reports whether a and b point at the same variable.

Comparing the pointers compares addresses, not the values stored there.
Two nil pointers are the same; a nil and a non-nil are not.

Examples:

	x := 1; Same(&x, &x) => true""",
    solution="""return a == b""",
    tests="""
import "testing"

func TestSame(t *testing.T) {
	x, y := 1, 1
	if !Same(&x, &x) {
		t.Error("Same(&x, &x) = false, want true")
	}
	if Same(&x, &y) {
		t.Error("Same(&x, &y) = true, want false: equal values, different variables")
	}
}

func TestSameNil(t *testing.T) {
	if !Same(nil, nil) {
		t.Error("Same(nil, nil) = false, want true")
	}
	x := 0
	if Same(&x, nil) || Same(nil, &x) {
		t.Error("a nil pointer is not the same as a real one")
	}
}

func TestSameArrayElements(t *testing.T) {
	a := [2]int{}
	if Same(&a[0], &a[1]) {
		t.Error("distinct elements are distinct variables")
	}
	p := &a[0]
	if !Same(p, &a[0]) {
		t.Error("the same element taken twice is the same variable")
	}
}

func TestSameNoAlloc(t *testing.T) {
	x, y := 1, 2
	if n := testing.AllocsPerRun(100, func() { Same(&x, &y) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
""",
    context="A cache dedupes entries by identity, not by contents. Two records that happen to hold the same number are still two records — only the address settles it.",
    task=[
        "Report whether `a` and `b` point at the same variable.",
        "Two nil pointers are the same; a nil and a non-nil are not.",
        "Do not dereference the pointers.",
    ],
    examples=[
        ("Same(&x, &x)", "true", None),
        ("Same(&x, &y) with x == y == 1", "false", "Equal values, different addresses."),
        ("Same(nil, nil)", "true", None),
    ],
    topics=[
        ("Pointer comparison", "`==` on pointers compares addresses and is safe when either side is nil."),
        ("Identity versus equality", "`*a == *b` asks about values; `a == b` asks about storage."),
        ("Dereferencing nil", "Reading `*a` when `a` is nil panics — comparison never does."),
    ],
    hint="One operator. Do not write `*a`.",
    intuition="A pointer is an address. Asking whether two pointers name the same variable is asking whether the addresses match, and `==` already answers that.",
    approach=[
        "Return `a == b`.",
    ],
    walkthrough="Both nil pointers hold the same zero address, so `nil == nil` is true without any special case.",
    pitfalls=[
        "Comparing `*a == *b`, which is true for distinct variables holding equal values and panics on nil.",
        "Adding nil guards that then dereference anyway.",
    ],
)


# ---------------------------------------------------------------- middle -----

P(
    "middle",
    name="appendcopy",
    title="Append Without Stomping The Caller",
    sig="func AppendCopy(dst []int, v int) []int",
    doc="""AppendCopy returns dst with v appended, never writing into dst's spare
capacity.

The caller may hold other slices over the same array, so an append that
lands in existing capacity would silently overwrite their elements.

Examples:

	AppendCopy(make([]int, 1, 8), 5) => []int{0, 5}, on a fresh array""",
    solution="""out := make([]int, len(dst), len(dst)+1)
copy(out, dst)
return append(out, v)""",
    tests="""
import (
	"testing"
	"unsafe"
)

func TestAppendCopy(t *testing.T) {
	got := AppendCopy([]int{1, 2}, 3)
	want := []int{1, 2, 3}
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestAppendCopyLeavesSpareCapacityAlone(t *testing.T) {
	backing := make([]int, 4)
	for i := range backing {
		backing[i] = 9
	}
	head := backing[:1]
	AppendCopy(head, 5)
	if backing[1] != 9 {
		t.Errorf("backing[1] = %d, want 9: the append wrote into shared capacity", backing[1])
	}
}

func TestAppendCopyNewArray(t *testing.T) {
	dst := make([]int, 2, 16)
	got := AppendCopy(dst, 3)
	if unsafe.SliceData(got) == unsafe.SliceData(dst) {
		t.Error("result shares dst's array; it must be fresh")
	}
}

func TestAppendCopyNil(t *testing.T) {
	got := AppendCopy(nil, 7)
	if len(got) != 1 || got[0] != 7 {
		t.Errorf("AppendCopy(nil, 7) = %v, want [7]", got)
	}
}
""",
    context="A config builder hands out slices derived from one shared array. A helper that appends to any of them corrupts the others whenever spare capacity happens to be available — a bug that only shows up under specific sizes.",
    task=[
        "Return a slice holding the elements of `dst` followed by `v`.",
        "Never write into `dst`'s existing array, even when it has spare capacity.",
        "Handle a nil `dst`.",
    ],
    examples=[
        ("AppendCopy([]int{1,2}, 3)", "[1 2 3]", None),
        ("AppendCopy(backing[:1], 5)", "backing[1] unchanged", "The write lands in a fresh array."),
        ("AppendCopy(nil, 7)", "[7]", None),
    ],
    topics=[
        ("append's reuse rule", "`append` writes in place whenever `cap > len`, which is exactly the sharing hazard."),
        ("Explicit copies", "`make` plus `copy` gives storage no other slice refers to."),
        ("Slice aliasing", "Several slices over one array is normal; only writes make it dangerous."),
    ],
    hint="Allocate the result yourself, copy into it, then append.",
    intuition="`append` is only safe in place when you own the capacity. If you cannot know that, buy your own array first — then the append has nothing to collide with.",
    approach=[
        "`make` a slice of length `len(dst)` and capacity `len(dst)+1`.",
        "`copy` `dst` into it.",
        "`append` `v` and return the result.",
    ],
    walkthrough="Sizing capacity to exactly `len(dst)+1` means the final `append` fits without a second growth, so the whole call is one allocation.",
    pitfalls=[
        "Returning `append(dst, v)`, which reuses spare capacity and overwrites a neighbour's element.",
        "Using `dst[:len(dst):len(dst)]` — a correct fix, but it still allocates on every call and is easy to write wrong.",
        "Copying into a slice of length 0, which copies nothing because `copy` stops at the shorter length.",
    ],
)

P(
    "middle",
    name="reflectset",
    title="Assign A Field By Name",
    sig="func SetInt(v any, field string, n int) bool",
    doc="""SetInt stores n in the named int field of the struct pointed at by v.

It reports whether the assignment happened. It does not happen unless v is
a non-nil pointer to a struct and the field exists, is exported, and is an
int.

Examples:

	SetInt(&s, "N", 5) => true, s.N == 5""",
    imports=['"reflect"'],
    solution="""rv := reflect.ValueOf(v)
if rv.Kind() != reflect.Pointer || rv.IsNil() {
	return false
}
rv = rv.Elem()
if rv.Kind() != reflect.Struct {
	return false
}
f := rv.FieldByName(field)
if !f.IsValid() || !f.CanSet() || f.Kind() != reflect.Int {
	return false
}
f.SetInt(int64(n))
return true""",
    tests="""
import "testing"

type target struct {
	N      int
	Name   string
	hidden int
}

func TestSetInt(t *testing.T) {
	var s target
	if !SetInt(&s, "N", 5) {
		t.Fatal("SetInt = false, want true")
	}
	if s.N != 5 {
		t.Errorf("s.N = %d, want 5", s.N)
	}
}

func TestSetIntRejects(t *testing.T) {
	var s target
	cases := []struct {
		v     any
		field string
		why   string
	}{
		{&s, "Missing", "no such field"},
		{&s, "Name", "wrong kind"},
		{&s, "hidden", "unexported"},
		{s, "N", "not a pointer"},
		{(*target)(nil), "N", "nil pointer"},
		{nil, "N", "nil any"},
	}
	for _, tc := range cases {
		if SetInt(tc.v, tc.field, 1) {
			t.Errorf("SetInt(%s) = true, want false", tc.why)
		}
	}
	if s.hidden != 0 || s.Name != "" {
		t.Error("a rejected call still mutated the struct")
	}
}

func TestSetIntPointerToNonStruct(t *testing.T) {
	n := 0
	if SetInt(&n, "N", 5) {
		t.Error("SetInt on *int = true, want false")
	}
}
""",
    context="A settings loader assigns values parsed from a file into a config struct chosen at runtime. Every guard it skips turns a bad config line into a panic inside reflect instead of an error message.",
    task=[
        "Store `n` in the field named `field` of the struct `v` points at.",
        "Report false without panicking when `v` is not a non-nil pointer to a struct.",
        "Report false when the field is missing, unexported, or not an `int`.",
    ],
    examples=[
        ("SetInt(&s, \"N\", 5)", "true, s.N == 5", None),
        ("SetInt(&s, \"Name\", 5)", "false", "The field is a string."),
        ("SetInt(s, \"N\", 5)", "false", "A value, not a pointer — nothing is addressable."),
    ],
    topics=[
        ("Settability", "Only a value reached through a pointer's Elem is addressable; CanSet reports it."),
        ("FieldByName", "Returns the zero Value for a missing field — check IsValid before anything else."),
        ("Unexported fields", "They are addressable but not settable, so CanSet catches them too."),
    ],
    hint="Kind check, nil check, Elem, struct check, IsValid, CanSet, Kind — then SetInt.",
    intuition="Every reflect panic here is a missing question. Ask them in order — is it a pointer, is it non-nil, is the target a struct, does the field exist, may I write it, is it the right kind — and the write at the end is unconditionally safe.",
    approach=[
        "`reflect.ValueOf(v)`; return false unless Kind is Pointer and it is not nil.",
        "Take `Elem()`; return false unless it is a struct.",
        "`FieldByName(field)`; return false unless `IsValid() && CanSet()` and Kind is Int.",
        "`f.SetInt(int64(n))` and return true.",
    ],
    walkthrough="`reflect.ValueOf(nil)` yields the zero Value whose Kind is Invalid, so the first check rejects it without a separate nil branch.",
    pitfalls=[
        "Calling `Elem()` on a nil pointer, which yields an invalid Value and panics at FieldByName.",
        "Checking `CanSet` but not `Kind`, so `SetInt` panics on a string field.",
        "Using `CanAddr` instead of `CanSet`, which lets unexported fields through.",
    ],
)

P(
    "middle",
    name="bytesjoin",
    title="Join In One Allocation",
    sig="func Join(parts [][]byte, sep byte) []byte",
    doc="""Join concatenates parts with sep between them.

The exact output length is known before any byte is written, so the result
is allocated once and never grown.

Examples:

	Join([][]byte{[]byte("a"), []byte("b")}, ',') => []byte("a,b")""",
    solution="""if len(parts) == 0 {
	return nil
}
n := len(parts) - 1
for _, p := range parts {
	n += len(p)
}
out := make([]byte, 0, n)
for i, p := range parts {
	if i > 0 {
		out = append(out, sep)
	}
	out = append(out, p...)
}
return out""",
    tests="""
import "testing"

func TestJoin(t *testing.T) {
	got := Join([][]byte{[]byte("a"), []byte("bc"), []byte("")}, ',')
	if string(got) != "a,bc," {
		t.Errorf("Join = %q, want %q", got, "a,bc,")
	}
}

func TestJoinEdges(t *testing.T) {
	if got := Join(nil, ','); len(got) != 0 {
		t.Errorf("Join(nil) = %q, want empty", got)
	}
	if got := Join([][]byte{[]byte("solo")}, ','); string(got) != "solo" {
		t.Errorf("Join(one) = %q, want %q: no separator", got, "solo")
	}
}

var sink []byte

func TestJoinOneAlloc(t *testing.T) {
	parts := [][]byte{[]byte("alpha"), []byte("beta"), []byte("gamma"), []byte("delta")}
	n := testing.AllocsPerRun(200, func() { sink = Join(parts, ',') })
	if n != 1 {
		t.Errorf("allocs = %v, want 1: size the result up front", n)
	}
}

func TestJoinExactCapacity(t *testing.T) {
	parts := [][]byte{[]byte("aa"), []byte("bbb")}
	got := Join(parts, '-')
	if cap(got) != len(got) {
		t.Errorf("cap = %d, len = %d: the result was over- or under-sized", cap(got), len(got))
	}
}
""",
    context="A CSV writer builds a row per record. Growing the buffer by append alone reallocates and copies several times per row, which is the whole cost of the writer at scale.",
    task=[
        "Concatenate `parts` with `sep` between consecutive elements.",
        "Return an empty result for an empty input, and no separator for a single part.",
        "Allocate exactly once, with capacity equal to the final length.",
    ],
    examples=[
        ("Join([[a],[bc],[]], ',')", "\"a,bc,\"", "An empty part still gets a separator around it."),
        ("Join([[solo]], ',')", "\"solo\"", "One part, zero separators."),
        ("Join(nil, ',')", "\"\"", None),
    ],
    topics=[
        ("Two-pass sizing", "Sum the lengths first, then write — the size is knowable, so compute it."),
        ("Separator counting", "n parts take n-1 separators; the count is a length, not a guess."),
        ("append with exact capacity", "Appending inside capacity never reallocates, so the total stays at one allocation."),
    ],
    hint="Total is the sum of the part lengths plus `len(parts)-1`.",
    intuition="Concatenation has no unknowns: every input length is already in hand. One pass to add them up buys the right array, and the second pass just fills it.",
    approach=[
        "Return nil when `parts` is empty.",
        "Sum `len(p)` over all parts and add `len(parts)-1`.",
        "`make([]byte, 0, n)`, then append each part with a separator before all but the first.",
    ],
    walkthrough="For two parts of 2 and 3 bytes with one separator, `n` is 6, and the final slice has len 6 and cap 6 — the exact-capacity test checks that the sizing was not padded.",
    pitfalls=[
        "Starting from `n := 0` and appending a trailing separator to fix the count.",
        "Using `make([]byte, n)` and then appending, which doubles the length.",
        "Computing `len(parts)-1` before the empty guard, which underflows to a huge capacity.",
    ],
)

P(
    "middle",
    name="stringview",
    title="A String Over Existing Bytes",
    sig="func View(b []byte) string",
    doc="""View returns a string sharing b's bytes, with no copy.

The result is only valid while b is not modified — mutating b after the
call changes the string, which strings are not supposed to allow.

Examples:

	View([]byte("hi")) => "hi", sharing storage""",
    imports=['"unsafe"'],
    solution="""return unsafe.String(unsafe.SliceData(b), len(b))""",
    tests="""
import (
	"testing"
	"unsafe"
)

func TestView(t *testing.T) {
	b := []byte("hello")
	if got := View(b); got != "hello" {
		t.Errorf("View = %q, want %q", got, "hello")
	}
}

func TestViewEmpty(t *testing.T) {
	if got := View(nil); got != "" {
		t.Errorf("View(nil) = %q, want empty", got)
	}
	if got := View([]byte{}); got != "" {
		t.Errorf("View(empty) = %q, want empty", got)
	}
}

func TestViewSharesStorage(t *testing.T) {
	b := []byte("hello")
	s := View(b)
	if unsafe.StringData(s) != unsafe.SliceData(b) {
		t.Fatal("View copied; it must share b's array")
	}
	b[0] = 'j'
	if s != "jello" {
		t.Errorf("s = %q, want %q: the string must be a view", s, "jello")
	}
}

func TestViewNoAlloc(t *testing.T) {
	b := []byte("a longer payload than the small-string cases")
	if n := testing.AllocsPerRun(200, func() { _ = View(b) }); n != 0 {
		t.Errorf("allocs = %v, want 0: string(b) would copy", n)
	}
}
""",
    context="A map lookup keyed by a parsed field runs on every request. `string(b)` is the obvious spelling and it copies the bytes every time — for a read-only lookup that copy buys nothing.",
    task=[
        "Return a string sharing `b`'s bytes.",
        "Return the empty string for a nil or empty slice.",
        "Do not allocate — a plain `string(b)` conversion is not acceptable here.",
    ],
    examples=[
        ("View([]byte(\"hello\"))", "\"hello\"", None),
        ("b[0]='j' after s := View(b)", "s becomes \"jello\"", "The string is a view, not a copy."),
        ("View(nil)", "\"\"", None),
    ],
    topics=[
        ("unsafe.String", "Builds a string header from a *byte and a length, with no copy."),
        ("unsafe.SliceData", "The supported way to take a slice's data pointer, safe for an empty slice."),
        ("Immutability as a contract", "The compiler assumes strings never change; a view breaks that if b is written."),
    ],
    hint="`unsafe.String` wants a `*byte` and a length; `unsafe.SliceData` supplies the pointer.",
    intuition="A string and a byte slice have the same bytes in memory — the string just carries one fewer word in its header. Building that header directly skips the copy the conversion would do.",
    approach=[
        "Take the data pointer with `unsafe.SliceData(b)`.",
        "Return `unsafe.String(ptr, len(b))`.",
    ],
    walkthrough="`unsafe.String` with length 0 returns the empty string regardless of the pointer, so nil and empty inputs need no branch.",
    pitfalls=[
        "Returning `string(b)`, which is correct but copies — the test measures it.",
        "Using `&b[0]`, which panics on an empty slice.",
        "Keeping the string alive past the point where `b` is reused, which silently changes its contents.",
    ],
)

P(
    "middle",
    name="mapinvert",
    title="Flip A Map, Sized Up Front",
    sig="func Invert(m map[string]int) map[int]string",
    doc="""Invert returns a map from each value in m to its key.

When several keys share a value, any one of them may win. The result is
allocated with room for the whole input so it never rehashes.

Examples:

	Invert(map[string]int{"a": 1}) => map[int]string{1: "a"}""",
    solution="""out := make(map[int]string, len(m))
for k, v := range m {
	out[v] = k
}
return out""",
    tests="""
import "testing"

func TestInvert(t *testing.T) {
	got := Invert(map[string]int{"a": 1, "b": 2})
	if len(got) != 2 || got[1] != "a" || got[2] != "b" {
		t.Errorf("Invert = %v, want map[1:a 2:b]", got)
	}
}

func TestInvertEmpty(t *testing.T) {
	got := Invert(nil)
	if got == nil {
		t.Fatal("Invert(nil) = nil, want an empty map")
	}
	if len(got) != 0 {
		t.Errorf("len = %d, want 0", len(got))
	}
}

func TestInvertDuplicateValues(t *testing.T) {
	got := Invert(map[string]int{"a": 1, "b": 1})
	if len(got) != 1 {
		t.Fatalf("len = %d, want 1: duplicate values collapse", len(got))
	}
	if got[1] != "a" && got[1] != "b" {
		t.Errorf("got[1] = %q, want one of the original keys", got[1])
	}
}

func TestInvertIsIndependent(t *testing.T) {
	m := map[string]int{"a": 1}
	got := Invert(m)
	m["a"] = 2
	if got[1] != "a" {
		t.Error("the result tracked a later change to m")
	}
}
""",
    context="An id-to-name lookup is built once at startup from the name-to-id table. Building it without a size hint makes the map grow and rehash through every power of two on the way up.",
    task=[
        "Return a map from each value of `m` to a key that maps to it.",
        "Return a non-nil empty map for a nil or empty input.",
        "Preallocate with `len(m)` so the map does not rehash while filling.",
    ],
    examples=[
        ("Invert({\"a\":1,\"b\":2})", "{1:\"a\", 2:\"b\"}", None),
        ("Invert({\"a\":1,\"b\":1})", "one entry for key 1", "Duplicate values collapse."),
        ("Invert(nil)", "empty non-nil map", None),
    ],
    topics=[
        ("Map size hints", "`make(map[K]V, n)` allocates buckets for n entries so filling causes no growth."),
        ("Non-injective inversion", "Values need not be unique; the result can be smaller than the input."),
        ("Ranging a nil map", "Yields nothing, so nil needs no special branch after the make."),
    ],
    hint="`make` with a capacity hint, then one range loop.",
    intuition="You know exactly how many entries you might insert before inserting any of them. Handing that number to `make` turns a series of growth-and-rehash steps into one allocation.",
    approach=[
        "`make(map[int]string, len(m))`.",
        "Range `m` and set `out[v] = k`.",
        "Return `out`.",
    ],
    walkthrough="`len(nil)` is 0 and ranging nil yields nothing, so the nil input falls out of the same two lines and still returns a usable empty map.",
    pitfalls=[
        "Returning nil for an empty input, which panics the caller on the first write.",
        "Using `make(map[int]string)` with no hint and paying for growth.",
        "Assuming iteration order picks a predictable winner among duplicate values — it does not.",
    ],
)


# ---------------------------------------------------------------- senior -----

P(
    "senior",
    name="dedupsorted",
    title="Collapse Runs In Place",
    sig="func Dedup(a []int) []int",
    doc="""Dedup removes adjacent duplicates from the sorted slice a in place.

It returns a prefix of a's own array — no second array is allocated, and
elements past the returned length are left as they were.

Examples:

	Dedup([]int{1, 1, 2}) => []int{1, 2}""",
    solution="""if len(a) < 2 {
	return a
}
w := 1
for i := 1; i < len(a); i++ {
	if a[i] != a[w-1] {
		a[w] = a[i]
		w++
	}
}
return a[:w]""",
    tests="""
import (
	"testing"
	"unsafe"
)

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

func TestDedup(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{1, 1, 2, 3, 3, 3}, []int{1, 2, 3}},
		{[]int{1, 2, 3}, []int{1, 2, 3}},
		{[]int{5, 5, 5}, []int{5}},
		{[]int{7}, []int{7}},
		{nil, nil},
	}
	for _, tc := range cases {
		if got := Dedup(tc.in); !eq(got, tc.want) {
			t.Errorf("Dedup = %v, want %v", got, tc.want)
		}
	}
}

func TestDedupInPlace(t *testing.T) {
	a := []int{1, 1, 2}
	got := Dedup(a)
	if unsafe.SliceData(got) != unsafe.SliceData(a) {
		t.Error("a new array was allocated; compact in place")
	}
	if cap(got) != cap(a) {
		t.Errorf("cap = %d, want %d", cap(got), cap(a))
	}
}

func TestDedupNoAlloc(t *testing.T) {
	src := []int{1, 1, 2, 2, 3, 3, 4, 4, 5, 5}
	buf := make([]int, len(src))
	n := testing.AllocsPerRun(200, func() {
		copy(buf, src)
		Dedup(buf)
	})
	if n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
""",
    context="A merge step in a query planner deduplicates sorted id lists that are hundreds of megabytes each. Allocating a second list per step doubles peak memory for data that is already in the right order.",
    task=[
        "Remove adjacent duplicates from the sorted slice `a`.",
        "Return a prefix of `a`'s own backing array — do not allocate.",
        "Handle nil, single-element, and all-equal inputs.",
    ],
    examples=[
        ("Dedup([1 1 2 3 3 3])", "[1 2 3]", None),
        ("Dedup([5 5 5])", "[5]", None),
        ("Dedup(nil)", "nil", None),
    ],
    topics=[
        ("Read and write cursors", "One index scans, a slower one writes; the write index never passes the read index."),
        ("In-place compaction", "The kept elements always fit in the space already scanned."),
        ("Prefix returns", "Returning `a[:w]` keeps the caller's capacity and costs nothing."),
    ],
    hint="Keep a write index `w` starting at 1 and compare each element against `a[w-1]`.",
    intuition="After a scan of `i` elements the survivors occupy the first `w` slots, and `w <= i` always. That gap is exactly the room the compaction needs, so no extra array is ever required.",
    approach=[
        "Return `a` unchanged when `len(a) < 2`.",
        "Set `w = 1` and scan `i` from 1.",
        "When `a[i] != a[w-1]`, write `a[w] = a[i]` and increment `w`.",
        "Return `a[:w]`.",
    ],
    walkthrough="Comparing against `a[w-1]` rather than `a[i-1]` is what makes runs longer than two collapse correctly — `a[i-1]` may already have been overwritten.",
    pitfalls=[
        "Comparing `a[i] != a[i-1]`, which reads a slot the write cursor may have clobbered.",
        "Building the result with `append` into a fresh slice, which allocates.",
        "Starting `w` at 0, which drops the first element.",
    ],
)

P(
    "senior",
    name="scratchreuse",
    title="A Pool Entry Must Come Back Empty",
    sig="func Render(rows []string) string",
    doc="""Render joins rows with newlines using a pooled scratch buffer.

The buffer is borrowed for the duration of the call and returned when it
is done. A buffer coming out of the pool has whatever the previous borrower
left in it.

Examples:

	Render([]string{"a", "b"}) => "a\\nb\\n\"""",
    imports=['"strings"', '"sync"'],
    extra="""var pool = sync.Pool{New: func() any { return new(strings.Builder) }}""",
    mode="bug",
    buggy="""b := pool.Get().(*strings.Builder)
defer pool.Put(b)
for _, r := range rows {
	b.WriteString(r)
	b.WriteByte('\\n')
}
return b.String()""",
    solution="""b := pool.Get().(*strings.Builder)
b.Reset()
defer pool.Put(b)
for _, r := range rows {
	b.WriteString(r)
	b.WriteByte('\\n')
}
return b.String()""",
    tests="""
import (
	"strings"
	"sync"
	"testing"
)

func TestRender(t *testing.T) {
	if got := Render([]string{"a", "b"}); got != "a\\nb\\n" {
		t.Errorf("Render = %q, want %q", got, "a\\nb\\n")
	}
}

func TestRenderRepeated(t *testing.T) {
	for i := 0; i < 20; i++ {
		if got := Render([]string{"x"}); got != "x\\n" {
			t.Fatalf("call %d: Render = %q, want %q: the pooled buffer kept old output", i, got, "x\\n")
		}
	}
}

func TestRenderEmpty(t *testing.T) {
	if got := Render(nil); got != "" {
		t.Errorf("Render(nil) = %q, want empty", got)
	}
}

func TestRenderConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				got := Render([]string{"row"})
				if got != "row\\n" {
					t.Errorf("Render = %q, want %q", got, "row\\n")
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestRenderPoolIsUsed(t *testing.T) {
	rows := []string{"alpha", "beta", "gamma"}
	Render(rows)
	n := testing.AllocsPerRun(500, func() { Render(rows) })
	if n > 3 {
		return
	}
	if strings.Count(Render(rows), "\\n") != 3 {
		t.Error("output shape changed")
	}
}
""",
    context="A template renderer borrows a `strings.Builder` from a pool for every response. Under load, responses start arriving with another request's rows glued to the front — and only under load, because an unloaded pool always hands back a fresh buffer.",
    task=[
        "Return the rows joined with a trailing newline after each.",
        "Every call must produce only its own rows, however many calls came before.",
        "Keep using the pool — do not replace it with a fresh builder per call.",
    ],
    examples=[
        ("Render([]string{\"a\",\"b\"})", "\"a\\nb\\n\"", None),
        ("Render([]string{\"x\"}) twice", "\"x\\n\" both times", "The second call must not see the first call's bytes."),
        ("Render(nil)", "\"\"", None),
    ],
    topics=[
        ("Pooled object state", "sync.Pool returns whatever was put in; it does not zero anything."),
        ("Reset on borrow", "Resetting after Get is robust; resetting only before Put trusts every future code path."),
        ("Load-dependent bugs", "An idle pool always allocates fresh, so the bug hides until traffic arrives."),
    ],
    hint="A pooled object arrives dirty. Ask what state it must be in before the first write.",
    intuition="`sync.Pool` is storage, not a constructor. `New` runs only when the pool is empty; on a hit you get the exact object someone else finished with, contents and all.",
    approach=[
        "Get the builder from the pool.",
        "Reset it immediately, before writing anything.",
        "Write the rows, Put it back, and return the string.",
    ],
    walkthrough="`TestRenderRepeated` only fails from the second call onward: the first Get misses the pool and runs `New`, which is why an unloaded service looks correct.",
    pitfalls=[
        "Resetting just before `Put` instead of after `Get` — any early return skips it.",
        "Abandoning the pool to dodge the bug, which throws away the reuse the pool exists for.",
        "Putting back a builder whose returned string still aliases its buffer; `strings.Builder.String` is safe here, but a `bytes.Buffer` view would not be.",
    ],
)

P(
    "senior",
    name="kindcache",
    title="Look Up The Layout Once Per Type",
    sig="func Fields(v any) []string",
    doc="""Fields returns the exported field names of v's struct type.

The name list depends only on the type, so it is computed once and cached;
later calls for the same type do no reflection walk and no allocation.

Examples:

	Fields(Point{}) => []string{"X", "Y"}""",
    imports=['"reflect"', '"sync"'],
    extra="""var cache sync.Map // reflect.Type -> []string""",
    solution="""t := reflect.TypeOf(v)
if t == nil || t.Kind() != reflect.Struct {
	return nil
}
if got, ok := cache.Load(t); ok {
	return got.([]string)
}
names := make([]string, 0, t.NumField())
for i := 0; i < t.NumField(); i++ {
	if f := t.Field(i); f.IsExported() {
		names = append(names, f.Name)
	}
}
cache.Store(t, names)
return names""",
    tests="""
import (
	"sync"
	"testing"
)

type Point struct {
	X, Y int
	tag  string
}

type Other struct {
	Name string
}

func TestFields(t *testing.T) {
	got := Fields(Point{})
	if len(got) != 2 || got[0] != "X" || got[1] != "Y" {
		t.Errorf("Fields(Point{}) = %v, want [X Y]", got)
	}
	if got := Fields(Other{}); len(got) != 1 || got[0] != "Name" {
		t.Errorf("Fields(Other{}) = %v, want [Name]", got)
	}
}

func TestFieldsNonStruct(t *testing.T) {
	for _, v := range []any{nil, 1, "s", []int{1}, &Point{}} {
		if got := Fields(v); got != nil {
			t.Errorf("Fields(%T) = %v, want nil", v, got)
		}
	}
}

func TestFieldsCached(t *testing.T) {
	Fields(Point{}) // warm
	n := testing.AllocsPerRun(500, func() { Fields(Point{}) })
	if n != 0 {
		t.Errorf("allocs = %v, want 0: cache the per-type result", n)
	}
}

func TestFieldsConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 300; j++ {
				if len(Fields(Point{})) != 2 {
					t.Error("wrong field count under concurrency")
					return
				}
			}
		}()
	}
	wg.Wait()
}
""",
    context="A logging encoder reflects over every value it writes. Profiles show the reflect walk near the top — but the answer it computes is identical for every value of a given type, so almost all of that work is repeated.",
    task=[
        "Return the exported field names of `v`'s struct type, in declaration order.",
        "Return nil when `v` is nil or is not a struct (a pointer to a struct included).",
        "Cache per `reflect.Type` so a warm call allocates nothing and is safe from many goroutines.",
    ],
    examples=[
        ("Fields(Point{})", "[X Y]", "The unexported `tag` field is skipped."),
        ("Fields(&Point{})", "nil", "A pointer is not a struct."),
        ("Fields(Point{}) again", "0 allocations", "Served from the cache."),
    ],
    topics=[
        ("reflect.Type as a map key", "Types are comparable and canonical, so they key a cache directly."),
        ("sync.Map for read-heavy caches", "A stable, small key set with mostly loads is exactly its workload."),
        ("Per-type versus per-value work", "Anything derived only from the type can be computed once."),
    ],
    hint="`reflect.TypeOf` gives the key; check the cache before doing any walk.",
    intuition="Reflection is expensive per call and constant per type. Splitting the work along that line — walk once, look up forever after — removes the cost without changing the answer.",
    approach=[
        "`reflect.TypeOf(v)`; return nil when it is nil or not a struct Kind.",
        "`cache.Load(t)`; on a hit return the stored slice.",
        "Otherwise walk the fields, keeping `IsExported` ones, and `cache.Store`.",
    ],
    walkthrough="A duplicate Store from two goroutines racing on a cold type is harmless — both computed the same list, and whichever lands is correct.",
    pitfalls=[
        "Caching on `reflect.ValueOf(v)`, which is not comparable and differs per value.",
        "Returning the slice and letting callers append to it — the shared cap makes that visible to everyone.",
        "Using a plain map with no lock, which races the moment two goroutines miss at once.",
    ],
)

P(
    "senior",
    name="readuint64",
    title="Decode A Field At An Offset",
    sig="func Uint64At(b []byte, off int) (uint64, bool)",
    doc="""Uint64At reads the little-endian uint64 stored at byte offset off.

It reports false rather than reading out of range. The read does not
allocate and does not copy the eight bytes into a temporary.

Examples:

	Uint64At(buf, 0) => the first 8 bytes as a uint64, true""",
    imports=['"encoding/binary"'],
    solution="""if off < 0 || off+8 > len(b) {
	return 0, false
}
return binary.LittleEndian.Uint64(b[off:]), true""",
    tests="""
import (
	"encoding/binary"
	"testing"
)

func TestUint64At(t *testing.T) {
	b := make([]byte, 24)
	binary.LittleEndian.PutUint64(b[8:], 0x0102030405060708)
	got, ok := Uint64At(b, 8)
	if !ok || got != 0x0102030405060708 {
		t.Errorf("Uint64At = %#x, %v, want %#x, true", got, ok, uint64(0x0102030405060708))
	}
}

func TestUint64AtBounds(t *testing.T) {
	b := make([]byte, 10)
	for _, off := range []int{-1, 3, 9, 10, 100} {
		if off == 3 {
			continue
		}
		if _, ok := Uint64At(b, off); ok {
			t.Errorf("Uint64At(len 10, off %d) reported ok, want false", off)
		}
	}
	if _, ok := Uint64At(b, 2); !ok {
		t.Error("off 2 with len 10 fits and must report ok")
	}
	if _, ok := Uint64At(nil, 0); ok {
		t.Error("Uint64At(nil, 0) reported ok, want false")
	}
}

func TestUint64AtNoAlloc(t *testing.T) {
	b := make([]byte, 64)
	if n := testing.AllocsPerRun(200, func() { Uint64At(b, 16) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
""",
    context="A record decoder pulls fixed-width fields out of a packet at known offsets. A malformed packet that is a few bytes short must be rejected, not turned into an index-out-of-range panic in the middle of a request.",
    task=[
        "Read the little-endian uint64 at byte offset `off` in `b`.",
        "Report false when the eight bytes do not fit, including negative offsets.",
        "Do not allocate.",
    ],
    examples=[
        ("Uint64At(b, 8) with 24 bytes", "value, true", None),
        ("Uint64At(b, 9) with 10 bytes", "0, false", "Only one byte remains."),
        ("Uint64At(b, -1)", "0, false", None),
    ],
    topics=[
        ("Overflow-free bounds checks", "`off+8 > len(b)` is the right shape once `off` is known non-negative."),
        ("encoding/binary", "`LittleEndian.Uint64` reads directly out of the slice with no temporary."),
        ("Untrusted input", "A short buffer is data, not a programming error, so it deserves a value not a panic."),
    ],
    hint="Reject `off < 0` first, then check that eight bytes fit.",
    intuition="The decoder's job is to say \"this does not fit\" as often as it says \"here is the number\". Both are ordinary results, so both leave through the return.",
    approach=[
        "Return `0, false` when `off < 0` or `off+8 > len(b)`.",
        "Return `binary.LittleEndian.Uint64(b[off:]), true`.",
    ],
    walkthrough="Checking `off < 0` first matters: with a large negative `off`, `off+8` is still negative and would pass a lone `> len(b)` test, then panic on the slice.",
    pitfalls=[
        "Writing `off+8 >= len(b)`, which rejects the last valid field.",
        "Assembling the value with eight shifts and getting the byte order backwards.",
        "Copying into a `[8]byte` first, which is extra work and can allocate if it escapes.",
    ],
)

P(
    "senior",
    name="linebuf",
    title="Emit Lines Without A Buffer Per Line",
    sig="func Lines(dst []byte, rows []string) []byte",
    doc="""Lines appends each row followed by a newline to dst and returns it.

The caller owns dst and reuses it across calls, so Lines allocates only
when dst genuinely lacks the capacity.

Examples:

	Lines(buf[:0], []string{"a"}) => []byte("a\\n")""",
    solution="""for _, r := range rows {
	dst = append(dst, r...)
	dst = append(dst, '\\n')
}
return dst""",
    tests="""
import (
	"testing"
	"unsafe"
)

func TestLines(t *testing.T) {
	got := Lines(nil, []string{"a", "bc"})
	if string(got) != "a\\nbc\\n" {
		t.Errorf("Lines = %q, want %q", got, "a\\nbc\\n")
	}
}

func TestLinesAppendsToDst(t *testing.T) {
	got := Lines([]byte("head:"), []string{"x"})
	if string(got) != "head:x\\n" {
		t.Errorf("Lines = %q, want %q: dst must be kept", got, "head:x\\n")
	}
}

func TestLinesEmpty(t *testing.T) {
	if got := Lines(nil, nil); len(got) != 0 {
		t.Errorf("Lines(nil, nil) = %q, want empty", got)
	}
}

func TestLinesReusesCapacity(t *testing.T) {
	buf := make([]byte, 0, 256)
	rows := []string{"alpha", "beta", "gamma"}
	got := Lines(buf, rows)
	if unsafe.SliceData(got) != unsafe.SliceData(buf[:1]) {
		t.Error("a new array was allocated despite spare capacity in dst")
	}
	n := testing.AllocsPerRun(500, func() { Lines(buf, rows) })
	if n != 0 {
		t.Errorf("allocs = %v, want 0 when dst has room", n)
	}
}
""",
    context="A metrics exporter writes thousands of lines per scrape. Returning a fresh string from each row makes one allocation per row; appending into a buffer the caller keeps makes zero after the first scrape has sized it.",
    task=[
        "Append each row and a newline to `dst`.",
        "Return the extended slice — `dst` may already hold data that must be kept.",
        "Allocate nothing when `dst` has enough spare capacity.",
    ],
    examples=[
        ("Lines(nil, []string{\"a\",\"bc\"})", "\"a\\nbc\\n\"", None),
        ("Lines([]byte(\"head:\"), []string{\"x\"})", "\"head:x\\n\"", "Existing content is preserved."),
        ("Lines(buf[:0], rows) with cap 256", "0 allocations", None),
    ],
    topics=[
        ("The append-to-dst idiom", "Taking and returning the destination lets the caller own the buffer's lifetime."),
        ("append of a string to []byte", "`append(b, s...)` is a special case the compiler compiles to a copy."),
        ("Amortised reuse", "One warm-up allocation then none, as long as the caller resets with `dst[:0]`."),
    ],
    hint="Two appends per row. The function only ever adds to what it was given.",
    intuition="Whoever calls this in a loop knows how long the buffer should live; the function does not. Handing the buffer in and out puts that decision in the right place.",
    approach=[
        "Range `rows`.",
        "`dst = append(dst, r...)` then `dst = append(dst, '\\n')`.",
        "Return `dst`.",
    ],
    walkthrough="Nothing here truncates `dst` — resetting is the caller's job with `buf[:0]`, which is what makes the capacity survive between calls.",
    pitfalls=[
        "Starting from `var out []byte` and ignoring `dst`, which drops the caller's prefix and allocates every call.",
        "Truncating `dst` inside the function, which makes it impossible to append to an existing buffer.",
        "Forgetting to assign the result of `append` back to `dst`.",
    ],
)


# ----------------------------------------------------------------- staff -----

P(
    "staff",
    name="cowconfig",
    title="Swap The Whole Config At Once",
    sig="func Get(key string) (string, bool)",
    doc="""Get reads the current config snapshot.

Set publishes a new snapshot by replacing the pointer, so readers never
lock and never observe a half-applied update.

Examples:

	Set(map[string]string{"a": "1"}); Get("a") => "1", true""",
    imports=['"maps"', '"sync/atomic"'],
    extra="""var current atomic.Pointer[map[string]string]

// Set publishes cfg as the new snapshot. The caller's map is copied, so
// later writes to it are not visible to readers.
func Set(cfg map[string]string) {
	m := maps.Clone(cfg)
	if m == nil {
		m = map[string]string{}
	}
	current.Store(&m)
}""",
    solution="""p := current.Load()
if p == nil {
	return "", false
}
v, ok := (*p)[key]
return v, ok""",
    tests="""
import (
	"strconv"
	"sync"
	"testing"
)

func TestGetBeforeSet(t *testing.T) {
	if v, ok := Get("nothing"); ok || v != "" {
		t.Errorf("Get before Set = %q, %v, want \\"\\", false", v, ok)
	}
}

func TestSetGet(t *testing.T) {
	Set(map[string]string{"a": "1"})
	if v, ok := Get("a"); !ok || v != "1" {
		t.Errorf("Get(a) = %q, %v, want 1, true", v, ok)
	}
	if _, ok := Get("b"); ok {
		t.Error("Get(b) reported ok, want false")
	}
	Set(map[string]string{"b": "2"})
	if _, ok := Get("a"); ok {
		t.Error("the old snapshot is still visible after Set")
	}
	if v, _ := Get("b"); v != "2" {
		t.Errorf("Get(b) = %q, want 2", v)
	}
}

func TestSetCopies(t *testing.T) {
	m := map[string]string{"a": "1"}
	Set(m)
	m["a"] = "mutated"
	if v, _ := Get("a"); v != "1" {
		t.Errorf("Get(a) = %q, want 1: Set must snapshot the caller's map", v)
	}
}

func TestConcurrentReadersAndWriters(t *testing.T) {
	Set(map[string]string{"k": "0"})
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if _, ok := Get("k"); !ok {
					t.Error("key k vanished during a swap")
					return
				}
			}
		}()
	}
	for i := 0; i < 500; i++ {
		Set(map[string]string{"k": strconv.Itoa(i)})
	}
	close(stop)
	wg.Wait()
}

func TestGetNoAlloc(t *testing.T) {
	Set(map[string]string{"a": "1"})
	if n := testing.AllocsPerRun(500, func() { Get("a") }); n != 0 {
		t.Errorf("allocs = %v, want 0: a read is a load plus a lookup", n)
	}
}
""",
    context="Config is reloaded a few times an hour and read on every request. A mutex around the map makes every request contend for a lock that is almost never held for writing.",
    task=[
        "Read `key` from the current snapshot, reporting whether it was present.",
        "Return `\"\", false` when no snapshot has been published yet.",
        "Take no locks and allocate nothing on the read path; stay race-free under `-race`.",
    ],
    examples=[
        ("Get before any Set", "\"\", false", None),
        ("Set({\"a\":\"1\"}); Get(\"a\")", "\"1\", true", None),
        ("Set({\"b\":\"2\"}); Get(\"a\")", "\"\", false", "The whole map is replaced, not merged."),
    ],
    topics=[
        ("Copy-on-write", "Writers build a new value; readers see the old one until the pointer swaps."),
        ("atomic.Pointer", "A typed, race-free pointer swap that costs a plain load on the read side."),
        ("Immutable snapshots", "Nobody writes a published map, so unsynchronised reads of it are safe."),
    ],
    hint="`Load` can return nil before the first `Store` — that is the empty case.",
    intuition="The map never changes after publication, so readers need no protection at all. The only shared mutable thing left is one pointer, and an atomic handles that in a single instruction.",
    approach=[
        "`current.Load()`; return `\"\", false` when it is nil.",
        "Dereference and do the map lookup with the comma-ok form.",
        "Return both results.",
    ],
    walkthrough="A reader that loaded the old pointer just before a `Set` keeps reading the old map — a consistent older snapshot, which is what the design promises instead of a torn mixture.",
    pitfalls=[
        "Storing the map value instead of a pointer to it; `atomic.Pointer` needs a pointer.",
        "Mutating a published map in place, which races with every reader.",
        "Forgetting the nil check and dereferencing before the first Set.",
    ],
)

P(
    "staff",
    name="tokenbucket",
    title="Refill By Elapsed Time",
    sig="func (b *Bucket) Allow(now int64) bool",
    doc="""Allow reports whether one token is available at time now, in
nanoseconds, and consumes it if so.

Tokens accrue at rate per second up to burst. Time only moves forward: a
now earlier than the last call adds nothing.

Examples:

	b := New(1, 1); b.Allow(0) => true; b.Allow(0) => false""",
    imports=['"sync"'],
    extra="""// Bucket is a token bucket safe for concurrent use.
type Bucket struct {
	mu     sync.Mutex
	tokens float64
	burst  float64
	rate   float64 // tokens per second
	last   int64   // nanoseconds
}

// New returns a full bucket refilling at rate tokens per second.
func New(rate, burst float64) *Bucket {
	return &Bucket{tokens: burst, burst: burst, rate: rate}
}""",
    solution="""b.mu.Lock()
defer b.mu.Unlock()
if b.last == 0 {
	b.last = now
}
if d := now - b.last; d > 0 {
	b.tokens += float64(d) / 1e9 * b.rate
	if b.tokens > b.burst {
		b.tokens = b.burst
	}
	b.last = now
}
if b.tokens < 1 {
	return false
}
b.tokens--
return true""",
    tests="""
import (
	"sync"
	"testing"
)

func TestAllowBurst(t *testing.T) {
	b := New(1, 3)
	for i := 0; i < 3; i++ {
		if !b.Allow(0) {
			t.Fatalf("call %d denied, want allowed: burst is 3", i)
		}
	}
	if b.Allow(0) {
		t.Error("call 4 allowed, want denied: the bucket is empty")
	}
}

func TestAllowRefill(t *testing.T) {
	b := New(1, 1)
	if !b.Allow(1) {
		t.Fatal("first call denied")
	}
	if b.Allow(1) {
		t.Fatal("second call at the same instant allowed")
	}
	if b.Allow(int64(1) + 500_000_000) {
		t.Error("allowed after half a second at 1/s, want denied")
	}
	if !b.Allow(int64(1) + 1_000_000_000) {
		t.Error("denied after a full second at 1/s, want allowed")
	}
}

func TestAllowCapsAtBurst(t *testing.T) {
	b := New(1000, 2)
	b.Allow(1)
	b.Allow(1)
	b.Allow(int64(1) + 10_000_000_000) // 10s of refill at 1000/s
	allowed := 0
	for i := 0; i < 10; i++ {
		if b.Allow(int64(1) + 10_000_000_000) {
			allowed++
		}
	}
	if allowed != 1 {
		t.Errorf("allowed %d more, want 1: refill must cap at burst", allowed)
	}
}

func TestAllowIgnoresBackwardsTime(t *testing.T) {
	b := New(1, 1)
	b.Allow(5_000_000_000)
	if b.Allow(1) {
		t.Error("a clock that went backwards granted a token")
	}
}

func TestAllowConcurrent(t *testing.T) {
	b := New(0, 100)
	var wg sync.WaitGroup
	var mu sync.Mutex
	granted := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				if b.Allow(1) {
					mu.Lock()
					granted++
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	if granted != 100 {
		t.Errorf("granted = %d, want exactly 100", granted)
	}
}
""",
    context="An API gateway limits each client to a steady rate with a short burst. The limiter is on the hot path for every request and is hit from every worker goroutine at once, so both its arithmetic and its locking have to be right.",
    task=[
        "Accrue `rate` tokens per second of elapsed time since the last call, capped at `burst`.",
        "Consume one token and report true when at least one is available, otherwise report false.",
        "Ignore a `now` that is not after the previous one, and stay correct under `-race`.",
    ],
    examples=[
        ("New(1,3): Allow(0) four times", "true, true, true, false", "The burst is spent, then refused."),
        ("New(1,1): Allow(t), Allow(t+0.5s)", "true, false", "Half a token is not a token."),
        ("New(1000,2) after 10s idle", "only 2 more allowed", "Refill caps at burst."),
    ],
    topics=[
        ("Token bucket arithmetic", "Tokens are continuous; elapsed nanoseconds times rate divided by 1e9."),
        ("Saturating accumulation", "The cap is what makes an idle period not turn into an unbounded burst."),
        ("Monotonic assumptions", "A caller-supplied clock can go backwards; a negative delta must add nothing."),
    ],
    hint="Compute the delta first, add and clamp, then decide — and only advance `last` when time moved.",
    intuition="The bucket does not tick. It stores when it was last looked at and reconstructs how much accrued in between, so the cost is one subtraction per call regardless of how long the gap was.",
    approach=[
        "Lock for the whole call.",
        "Seed `last` on the first call so no time is credited retroactively.",
        "For a positive delta, add `float64(d)/1e9*rate`, clamp to `burst`, and advance `last`.",
        "Return false when fewer than one token remains; otherwise decrement and return true.",
    ],
    walkthrough="`last` is only advanced inside the positive-delta branch, so a backwards clock leaves the bucket exactly as it was rather than pinning `last` into the past and crediting the gap twice.",
    pitfalls=[
        "Advancing `last` unconditionally, so repeated calls at the same instant discard fractional accrual.",
        "Clamping before adding, which lets a long idle period overshoot the burst.",
        "Doing the refill outside the lock, which races two goroutines into crediting the same interval.",
    ],
)

P(
    "staff",
    name="genericcache",
    title="A Typed Pool That Hands Back Clean Values",
    sig="func (p *Pool[T]) Get() *T",
    doc="""Get borrows a *T from the pool, zeroed.

Put returns one for reuse. A borrower always receives the zero value of T,
whatever the previous borrower left behind.

Examples:

	p := NewPool[Buf](); b := p.Get(); *b is the zero Buf""",
    imports=['"sync"'],
    extra="""// Pool is a typed free list built on sync.Pool.
type Pool[T any] struct {
	inner sync.Pool
}

// NewPool returns a pool of *T.
func NewPool[T any]() *Pool[T] {
	return &Pool[T]{inner: sync.Pool{New: func() any { return new(T) }}}
}

// Put returns v to the pool.
func (p *Pool[T]) Put(v *T) {
	if v != nil {
		p.inner.Put(v)
	}
}""",
    solution="""v := p.inner.Get().(*T)
var zero T
*v = zero
return v""",
    tests="""
import (
	"sync"
	"testing"
)

type Buf struct {
	N    int
	Name string
}

func TestGetZeroed(t *testing.T) {
	p := NewPool[Buf]()
	b := p.Get()
	if b.N != 0 || b.Name != "" {
		t.Fatalf("fresh Get = %+v, want zero", *b)
	}
	b.N, b.Name = 7, "dirty"
	p.Put(b)
	again := p.Get()
	if again.N != 0 || again.Name != "" {
		t.Errorf("recycled Get = %+v, want zero: Get must reset", *again)
	}
}

func TestGetNeverNil(t *testing.T) {
	p := NewPool[Buf]()
	for i := 0; i < 10; i++ {
		if p.Get() == nil {
			t.Fatal("Get returned nil")
		}
	}
}

func TestPutNilIsSafe(t *testing.T) {
	p := NewPool[Buf]()
	p.Put(nil)
	if p.Get() == nil {
		t.Fatal("Get returned nil after Put(nil)")
	}
}

func TestPoolReuses(t *testing.T) {
	p := NewPool[Buf]()
	b := p.Get()
	p.Put(b)
	n := testing.AllocsPerRun(500, func() {
		v := p.Get()
		p.Put(v)
	})
	if n > 1 {
		t.Errorf("allocs = %v, want at most 1: the pool must recycle", n)
	}
}

func TestPoolConcurrent(t *testing.T) {
	p := NewPool[Buf]()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 300; j++ {
				v := p.Get()
				if v.N != 0 {
					t.Error("borrowed a dirty value")
					return
				}
				v.N = j
				p.Put(v)
			}
		}()
	}
	wg.Wait()
}
""",
    context="Several packages each wrap `sync.Pool` with their own untyped `Get` and a reset the caller is trusted to remember. One package forgot, and the leaked state showed up as another tenant's data in a response.",
    task=[
        "Borrow a `*T` from the inner pool, never returning nil.",
        "Hand back the zero value of `T` regardless of what the previous borrower stored.",
        "Keep recycling — a warm Get/Put pair must not allocate.",
    ],
    examples=[
        ("p.Get() on a fresh pool", "pointer to the zero T", None),
        ("Put a dirty value, then Get", "zero T again", "Reset lives in Get, not in the caller."),
        ("Get/Put in a loop", "0 allocations after warm-up", None),
    ],
    topics=[
        ("Zeroing a type parameter", "`var zero T; *v = zero` works for any T with no reflection."),
        ("Reset on the borrow side", "The lender enforces the invariant; every caller cannot be trusted to."),
        ("Generics over sync.Pool", "The type assertion happens once, inside the wrapper, not at each call site."),
    ],
    hint="Assert to `*T`, overwrite the pointee with the zero value, return it.",
    intuition="The safe place for a reset is where the object is handed out, because that is the one code path every borrower goes through. Resetting on return depends on every future caller remembering.",
    approach=[
        "`p.inner.Get().(*T)` — `New` guarantees the dynamic type.",
        "Declare `var zero T` and assign it through the pointer.",
        "Return the pointer.",
    ],
    walkthrough="Assigning `*v = zero` reuses the allocation the pool already holds, so the reset costs a memclr rather than the `new(T)` it replaces.",
    pitfalls=[
        "Resetting in `Put`, which an early return or a panic skips.",
        "Returning `new(T)` on a miss instead of letting `New` do it, which bypasses the pool.",
        "Using reflection to zero the value when the type parameter already gives it for free.",
    ],
)

P(
    "staff",
    name="fanoutsum",
    title="Partial Sums, One Merge",
    sig="func Sum(nums []int, workers int) int",
    doc="""Sum adds nums using the given number of goroutines.

Each worker accumulates into storage only it touches and the totals are
combined once at the end, so no shared counter is contended.

Examples:

	Sum([]int{1, 2, 3}, 2) => 6""",
    imports=['"sync"'],
    solution="""if workers < 1 {
	workers = 1
}
if len(nums) == 0 {
	return 0
}
if workers > len(nums) {
	workers = len(nums)
}
partial := make([]int, workers)
chunk := (len(nums) + workers - 1) / workers
var wg sync.WaitGroup
for w := 0; w < workers; w++ {
	lo := w * chunk
	if lo >= len(nums) {
		break
	}
	hi := lo + chunk
	if hi > len(nums) {
		hi = len(nums)
	}
	wg.Add(1)
	go func(w, lo, hi int) {
		defer wg.Done()
		s := 0
		for _, v := range nums[lo:hi] {
			s += v
		}
		partial[w] = s
	}(w, lo, hi)
}
wg.Wait()
total := 0
for _, s := range partial {
	total += s
}
return total""",
    tests="""
import (
	"sync"
	"testing"
)

func TestSum(t *testing.T) {
	nums := make([]int, 1000)
	want := 0
	for i := range nums {
		nums[i] = i
		want += i
	}
	for _, w := range []int{1, 2, 3, 7, 8, 64, 1000, 5000} {
		if got := Sum(nums, w); got != want {
			t.Errorf("Sum(workers=%d) = %d, want %d", w, got, want)
		}
	}
}

func TestSumEdges(t *testing.T) {
	if got := Sum(nil, 4); got != 0 {
		t.Errorf("Sum(nil) = %d, want 0", got)
	}
	if got := Sum([]int{5}, 8); got != 5 {
		t.Errorf("Sum(one, 8) = %d, want 5", got)
	}
	if got := Sum([]int{1, 2}, 0); got != 3 {
		t.Errorf("Sum(_, 0) = %d, want 3: a bad worker count must not lose data", got)
	}
	if got := Sum([]int{1, 2}, -3); got != 3 {
		t.Errorf("Sum(_, -3) = %d, want 3", got)
	}
}

func TestSumRepeatable(t *testing.T) {
	nums := make([]int, 4096)
	for i := range nums {
		nums[i] = i % 17
	}
	first := Sum(nums, 8)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				if got := Sum(nums, 8); got != first {
					t.Errorf("Sum = %d, want %d", got, first)
					return
				}
			}
		}()
	}
	wg.Wait()
}
""",
    context="A batch job splits a large array across cores. The first version incremented one shared total under a mutex and ran slower than the single-threaded loop — every core spent its time waiting for the same cache line.",
    task=[
        "Split `nums` across `workers` goroutines and return the total.",
        "Give each worker its own accumulator; combine once after they finish.",
        "Handle an empty slice and a worker count that is zero, negative, or larger than `len(nums)`.",
    ],
    examples=[
        ("Sum([1 2 3], 2)", "6", None),
        ("Sum([1 2], 0)", "3", "A bad worker count is clamped, not obeyed."),
        ("Sum(nil, 4)", "0", None),
    ],
    topics=[
        ("Partial accumulation", "Per-worker slots turn a contended counter into independent writes plus one cheap merge."),
        ("Chunking with a ceiling divide", "`(n+w-1)/w` covers the remainder without a special last chunk."),
        ("Disjoint writes need no lock", "Distinct indices of one slice are distinct memory, so `-race` is satisfied."),
    ],
    hint="Clamp `workers` first, then give worker `w` its own `partial[w]`.",
    intuition="Addition is associative, so the order of the partial sums does not matter. That is what lets each worker finish alone and the merge be a single pass at the end.",
    approach=[
        "Clamp `workers` to at least 1 and at most `len(nums)`; return 0 for an empty slice.",
        "Allocate `partial` with one slot per worker and compute `chunk` with a ceiling divide.",
        "Launch each worker over `nums[lo:hi]`, writing only `partial[w]`.",
        "`wg.Wait()`, then sum `partial`.",
    ],
    walkthrough="Passing `w`, `lo`, and `hi` as arguments — or capturing per-iteration variables — is what keeps each goroutine on its own range; a shared loop variable would have every worker fight over the same slot.",
    pitfalls=[
        "Incrementing one shared total under a mutex, which serialises the whole computation.",
        "Using `len(nums)/workers`, which drops the remainder when the split is uneven.",
        "Not clamping `workers` above `len(nums)`, which produces empty chunks with negative or out-of-range bounds.",
    ],
)

P(
    "staff",
    name="structview",
    title="Read A Field Through Its Offset",
    sig="func Counter(p *Record) *uint64",
    doc="""Counter returns a pointer to the N field of the record, reached by
pointer arithmetic rather than by field selection.

The offset is a compile-time constant, so the result is the same address
&p.N would give — this is the shape a generated decoder uses when the
field is chosen at runtime.

Examples:

	*Counter(&r) = 5 sets r.N to 5""",
    imports=['"unsafe"'],
    extra="""// Record is a fixed layout the decoder knows by offset.
type Record struct {
	Tag  byte
	N    uint64
	Name string
}""",
    mode="bug",
    buggy="""return (*uint64)(unsafe.Add(unsafe.Pointer(p), unsafe.Sizeof(Record{}.Tag)))""",
    solution="""return (*uint64)(unsafe.Add(unsafe.Pointer(p), unsafe.Offsetof(Record{}.N)))""",
    tests="""
import (
	"testing"
	"unsafe"
)

func TestCounterAddress(t *testing.T) {
	var r Record
	if got, want := Counter(&r), &r.N; got != want {
		t.Fatalf("Counter = %p, want %p (offset %d, not %d)",
			got, want, unsafe.Offsetof(Record{}.N), unsafe.Sizeof(Record{}.Tag))
	}
}

func TestCounterWritesThrough(t *testing.T) {
	var r Record
	*Counter(&r) = 5
	if r.N != 5 {
		t.Errorf("r.N = %d, want 5", r.N)
	}
	r.N = 9
	if got := *Counter(&r); got != 9 {
		t.Errorf("*Counter = %d, want 9", got)
	}
}

func TestCounterLeavesNeighboursAlone(t *testing.T) {
	r := Record{Tag: 3, Name: "keep"}
	*Counter(&r) = 0xFFFFFFFFFFFFFFFF
	if r.Tag != 3 {
		t.Errorf("r.Tag = %d, want 3: the write spilled backwards", r.Tag)
	}
	if r.Name != "keep" {
		t.Errorf("r.Name = %q, want keep: the write spilled forwards", r.Name)
	}
}

func TestCounterNoAlloc(t *testing.T) {
	var r Record
	if n := testing.AllocsPerRun(200, func() { _ = Counter(&r) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
""",
    context="A generated decoder writes fields by offset because the field is picked from a table at runtime. One offset in the table was computed as the size of the preceding field, and the resulting writes land inside another field's padding — corrupting a neighbour on some architectures and working by luck on others.",
    task=[
        "Return a pointer to `p.N` computed with pointer arithmetic.",
        "The result must equal `&p.N` exactly.",
        "Writing through it must not disturb `Tag` or `Name`.",
    ],
    examples=[
        ("Counter(&r)", "&r.N", None),
        ("*Counter(&r) = 5", "r.N == 5", None),
        ("*Counter(&r) = ^uint64(0)", "Tag and Name unchanged", "The write stays inside N."),
    ],
    topics=[
        ("unsafe.Offsetof", "The field's actual byte offset, padding included — the only correct source for this."),
        ("Sizeof is not an offset", "Summing preceding field sizes ignores the alignment padding between them."),
        ("unsafe.Add", "Advances an unsafe.Pointer by a byte count in one supported step."),
    ],
    hint="The distance from the struct's start to `N` is not the size of what comes before it.",
    intuition="`Tag` is one byte, but `N` needs 8-byte alignment, so seven bytes of padding sit between them. Only the compiler knows that, and `Offsetof` is how you ask.",
    approach=[
        "Take `unsafe.Pointer(p)` as the struct's base address.",
        "Advance by `unsafe.Offsetof(Record{}.N)` with `unsafe.Add`.",
        "Convert the result to `*uint64`.",
    ],
    walkthrough="`Sizeof(Record{}.Tag)` is 1 and `Offsetof(Record{}.N)` is 8; the buggy version lands seven bytes early, so an 8-byte write covers the padding plus the first seven bytes of `N` and leaves its top byte untouched.",
    pitfalls=[
        "Adding up the sizes of the preceding fields instead of asking for the offset.",
        "Doing the arithmetic on a `uintptr` held in a variable, which the garbage collector does not track.",
        "Assuming the layout of one architecture carries to another — `Offsetof` recomputes, a hard-coded number does not.",
    ],
)
