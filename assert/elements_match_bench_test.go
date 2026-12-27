package assert

import "testing"

type elementsBenchT struct{}

func (elementsBenchT) Errorf(string, ...interface{}) {}

func BenchmarkElementsMatchReversed(b *testing.B) {
	x, y := make([]int, 500), make([]int, 500)
	for i := range x {
		x[i], y[len(y)-1-i] = i+1000, i+1000
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ElementsMatch(elementsBenchT{}, x, y)
	}
}
