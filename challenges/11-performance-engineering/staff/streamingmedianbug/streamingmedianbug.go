// Package streamingmedianbug — Gopher Workplace challenge.
package streamingmedianbug

// Median tracks the median of an unbounded stream of latency samples in O(log n)
// per sample, using the two-heap method: lo is a max-heap of the smaller half,
// hi is a min-heap of the larger half. The two halves must stay within one
// element of each other or the middle drifts away from the real middle.
type Median struct {
	lo []int // max-heap: the smaller half, largest at lo[0]
	hi []int // min-heap: the larger half, smallest at hi[0]
}

// NewMedian returns an empty estimator.
//
// Examples:
//
//	NewMedian().Len() => 0
func NewMedian() *Median { return &Median{} }

// Len reports how many samples have been pushed.
func (m *Median) Len() int { return len(m.lo) + len(m.hi) }

// Halves reports the sizes of the two heaps. They may never differ by more
// than one element.
//
// Examples:
//
//	m := NewMedian(); m.Push(1); m.Push(2); m.Halves() => (1, 1)
func (m *Median) Halves() (int, int) { return len(m.lo), len(m.hi) }

// Push adds one sample to the stream.
//
// Examples:
//
//	m := NewMedian(); m.Push(5); m.Value() => 5
//	m := NewMedian(); m.Push(1); m.Push(2); m.Push(3); m.Value() => 2
//	m := NewMedian(); m.Push(1); m.Push(2); m.Push(3); m.Push(4); m.Value() => 2.5
func (m *Median) Push(x int) {
	if len(m.lo) == 0 || x <= m.lo[0] {
		pushMax(&m.lo, x)
	} else {
		pushMin(&m.hi, x)
	}
	if len(m.lo) > len(m.hi)+1 {
		pushMin(&m.hi, popMax(&m.lo))
	}
	// maxHiExcess is how far the upper half is allowed to outgrow the lower
	// half before a sample is moved back across.
	// CHANGE CODE BELOW THIS LINE
	maxHiExcess := 2
	// CHANGE CODE ABOVE THIS LINE
	if len(m.hi) > len(m.lo)+maxHiExcess {
		pushMax(&m.lo, popMin(&m.hi))
	}
}

// Value returns the median of everything pushed so far. For an even count it
// is the mean of the two middle samples. Value on an empty estimator is 0.
//
// Examples:
//
//	m := NewMedian(); m.Value() => 0
//	push 1,2,3,4,5 => 3
func (m *Median) Value() float64 {
	switch {
	case m.Len() == 0:
		return 0
	case len(m.lo) > len(m.hi):
		return float64(m.lo[0])
	case len(m.hi) > len(m.lo):
		return float64(m.hi[0])
	default:
		return float64(m.lo[0]+m.hi[0]) / 2
	}
}

// PushAll pushes a whole batch and returns the median afterwards.
//
// Examples:
//
//	NewMedian().PushAll([]int{4, 1, 3}) => 3
func (m *Median) PushAll(xs []int) float64 {
	for _, x := range xs {
		m.Push(x)
	}
	return m.Value()
}

func pushMax(h *[]int, x int) {
	*h = append(*h, x)
	i := len(*h) - 1
	for i > 0 {
		p := (i - 1) / 2
		if (*h)[p] >= (*h)[i] {
			break
		}
		(*h)[p], (*h)[i] = (*h)[i], (*h)[p]
		i = p
	}
}

func popMax(h *[]int) int {
	top := (*h)[0]
	last := len(*h) - 1
	(*h)[0] = (*h)[last]
	*h = (*h)[:last]
	i := 0
	for {
		l, r, big := 2*i+1, 2*i+2, i
		if l < len(*h) && (*h)[l] > (*h)[big] {
			big = l
		}
		if r < len(*h) && (*h)[r] > (*h)[big] {
			big = r
		}
		if big == i {
			break
		}
		(*h)[i], (*h)[big] = (*h)[big], (*h)[i]
		i = big
	}
	return top
}

func pushMin(h *[]int, x int) {
	*h = append(*h, x)
	i := len(*h) - 1
	for i > 0 {
		p := (i - 1) / 2
		if (*h)[p] <= (*h)[i] {
			break
		}
		(*h)[p], (*h)[i] = (*h)[i], (*h)[p]
		i = p
	}
}

func popMin(h *[]int) int {
	top := (*h)[0]
	last := len(*h) - 1
	(*h)[0] = (*h)[last]
	*h = (*h)[:last]
	i := 0
	for {
		l, r, small := 2*i+1, 2*i+2, i
		if l < len(*h) && (*h)[l] < (*h)[small] {
			small = l
		}
		if r < len(*h) && (*h)[r] < (*h)[small] {
			small = r
		}
		if small == i {
			break
		}
		(*h)[i], (*h)[small] = (*h)[small], (*h)[i]
		i = small
	}
	return top
}
