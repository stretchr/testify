package mock

import "testing"

type benchPayload struct {
	ID   int
	Name string
	Tags []string
}

var benchArgs = []interface{}{42, "user", &benchPayload{1, "alice", []string{"a", "b"}}}

func BenchmarkArgumentsDiffMatch(b *testing.B) {
	m := new(Mock)
	m.On("Do", benchArgs...)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.findExpectedCall("Do", benchArgs...)
	}
}

func BenchmarkFindExpectedCall20(b *testing.B) {
	m := new(Mock)
	for i := 0; i < 20; i++ {
		m.On("Do", i, "user")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.findExpectedCall("Do", 19, "user")
	}
}

func BenchmarkMethodCalled(b *testing.B) {
	m := new(Mock)
	m.On("Do", benchArgs...).Return(nil)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		m.MethodCalled("Do", benchArgs...)
		m.Calls = m.Calls[:0]
	}
}
