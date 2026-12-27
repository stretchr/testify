package assert

import "testing"

type compareBenchT struct{}

func (compareBenchT) Errorf(string, ...interface{}) {}

func BenchmarkGreaterInt(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		Greater(compareBenchT{}, 2000, 1000)
	}
}

func BenchmarkLessOrEqualString(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		LessOrEqual(compareBenchT{}, "abc", "abd")
	}
}

func BenchmarkPositive(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		Positive(compareBenchT{}, 1000)
	}
}
