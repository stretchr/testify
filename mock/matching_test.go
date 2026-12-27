package mock

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// outcome returns the number of differences, or whether counting panicked.
func outcome(count func() int) (n int, panicked bool) {
	defer func() {
		if recover() != nil {
			panicked = true
		}
	}()
	return count(), false
}

func TestCountDifferencesAgreesWithDiff(t *testing.T) {
	t.Parallel()

	option := func(*int) {}
	values := []interface{}{
		nil, 1, 2, "a", "int", []byte("a"), []byte(nil), []string{}, []func(*int){option},
		Anything, missing, AnythingOfType("int"), IsType(""),
		FunctionalOptions(), FunctionalOptions(option),
		MatchedBy(func(i int) bool { return i%2 == 0 }),
		MatchedBy(func(int) bool { panic("boom") }),
	}
	lists := [][]interface{}{{}}
	for _, v := range values {
		lists = append(lists, []interface{}{v}, []interface{}{1, v})
	}

	for _, expected := range lists {
		for _, actual := range lists {
			args := Arguments(expected)
			want, wantPanic := outcome(func() int { _, n := args.Diff(actual); return n })
			got, gotPanic := outcome(func() int { return args.countDifferences(actual) })

			assert.Equal(t, wantPanic, gotPanic, "panic: %#v / %#v", expected, actual)
			assert.Equal(t, want, got, "count: %#v / %#v", expected, actual)
		}
	}
}

type countingArg struct{ n *int }

func (c countingArg) String() string { *c.n++; return "countingArg" }

func TestMatchingCallDoesNotFormatArguments(t *testing.T) {
	t.Parallel()

	n := 0
	m := new(Mock)
	m.On("Do", countingArg{&n}).Return()
	n = 0

	m.MethodCalled("Do", countingArg{&n})

	assert.Zero(t, n)
}

func TestMatchingCallRunsMatcherOnce(t *testing.T) {
	t.Parallel()

	calls := 0
	m := new(Mock)
	m.On("Do", MatchedBy(func(int) bool { calls++; return true })).Return()

	m.MethodCalled("Do", 1)

	assert.Equal(t, 1, calls)
}
