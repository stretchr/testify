package assert

import "testing"

type countingInt int

var countingIntStrings int

func (countingInt) String() string { countingIntStrings++; return "countingInt" }

func TestComparisonsFormatOnlyOnFailure(t *testing.T) {
	countingIntStrings = 0
	mt := new(mockTestingT)

	True(t, Greater(mt, countingInt(2), countingInt(1)))
	True(t, GreaterOrEqual(mt, countingInt(2), countingInt(2)))
	True(t, Less(mt, countingInt(1), countingInt(2)))
	True(t, LessOrEqual(mt, countingInt(2), countingInt(2)))
	True(t, Positive(mt, countingInt(1)))
	True(t, Negative(mt, countingInt(-1)))
	Equal(t, 0, countingIntStrings)

	False(t, Greater(mt, countingInt(1), countingInt(2)))
	Contains(t, mt.errorString(), `"countingInt" is not greater than "countingInt"`)
}
