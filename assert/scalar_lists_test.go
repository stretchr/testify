package assert

import (
	"fmt"
	"math"
	"testing"
)

func TestDiffListsScalarOrder(t *testing.T) {
	t.Parallel()

	type id int
	var a [128]id
	b := make([]id, len(a))
	// The first equal occurrence is consumed. The remaining ones must
	// appear in input order, even when the same value occurs later.
	copy(a[:], []id{1, 2, 4, 2, 7, 3})
	copy(b, []id{2, 5, 6, 1, 5, 1})
	extraA, extraB := diffLists(a, b)
	Equal(t, []interface{}{id(4), id(2), id(7), id(3)}, extraA)
	Equal(t, []interface{}{id(5), id(6), id(5), id(1)}, extraB)
	extraA, extraB = diffLists(b, a)
	Equal(t, []interface{}{id(5), id(6), id(5), id(1)}, extraA)
	Equal(t, []interface{}{id(4), id(2), id(7), id(3)}, extraB)
}

func TestElementsMatchDistinctPointers(t *testing.T) {
	t.Parallel()

	first, second := 7, 7
	left, right := make([]*int, 128), make([]*int, 128)
	left[0], right[1] = &first, &second
	ElementsMatch(t, left, right)
}

func TestDiffListsSpecialFloats(t *testing.T) {
	t.Parallel()

	a, b := make([]float64, 128), make([]float64, 128)
	a[0], b[1] = math.NaN(), math.NaN()
	b[0] = math.Copysign(0, -1)
	extraA, extraB := diffLists(a, b)
	for _, extra := range [][]interface{}{extraA, extraB} {
		if Len(t, extra, 1) {
			True(t, math.IsNaN(extra[0].(float64)))
		}
	}
}

func BenchmarkElementsMatchScalars(b *testing.B) {
	for _, n := range []int{8, 32, 512, 2048} {
		a, reverse := make([]int, n), make([]int, n)
		repeated, rotated := make([]int, n), make([]int, n)
		keys, shuffled := make([]string, n), make([]string, n)
		for j := range a {
			a[j], reverse[n-1-j] = j, j
			repeated[j], rotated[(j+1)%n] = j%8, j%8
			keys[j] = fmt.Sprintf("item-%d", j)
			shuffled[(j*31+7)%n] = keys[j]
		}
		for _, tc := range []struct {
			name        string
			left, right interface{}
		}{
			{"ordered", a, a},
			{"reversed", a, reverse},
			{"duplicates", repeated, rotated},
			{"strings", keys, shuffled},
		} {
			b.Run(fmt.Sprintf("%s/%d", tc.name, n), func(b *testing.B) {
				b.ReportAllocs()
				for j := 0; j < b.N; j++ {
					ElementsMatch(b, tc.left, tc.right)
				}
			})
		}
	}
}
