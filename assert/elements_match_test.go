package assert

import "testing"

func TestDiffListsDuplicatesAndOrder(t *testing.T) {
	t.Parallel()

	extraA, extraB := diffLists([]int{1, 2, 2, 3, 5}, [4]int{3, 2, 4, 4})

	Equal(t, []interface{}{1, 2, 5}, extraA)
	Equal(t, []interface{}{4, 4}, extraB)
}
