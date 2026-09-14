package profilepctbasebug

import (
	"cmp"
	"slices"
)

func sortRows(rows []Row) {
	slices.SortFunc(rows, func(a, b Row) int {
		if c := cmp.Compare(b.Flat, a.Flat); c != 0 {
			return c
		}
		return cmp.Compare(a.Func, b.Func)
	})
}
