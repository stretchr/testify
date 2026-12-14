package mock

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnyArgsMatchesDifferentArities(t *testing.T) {
	var m Mock
	var received []Arguments
	m.On("Publish", AnyArgs).Return("ok").Run(func(args Arguments) {
		received = append(received, args)
	})

	assert.Equal(t, "ok", m.MethodCalled("Publish").String(0))
	assert.Equal(t, "ok", m.MethodCalled("Publish", "message", 42, nil).String(0))
	assert.Len(t, received[0], 0)
	assert.Equal(t, Arguments{"message", 42, nil}, received[1])
	assert.True(t, m.AssertCalled(t, "Publish", AnyArgs))
	assert.True(t, m.AssertCalled(t, "Publish", "message", 42, nil))
	assert.True(t, m.AssertNotCalled(t, "Other", AnyArgs))
	assert.True(t, m.AssertExpectations(t))
	assert.True(t, m.IsMethodCallable(t, "Publish", "another"))
}

func TestAnyArgsRespectsOrderAndRepeatability(t *testing.T) {
	var m Mock
	m.On("Publish", "special").Return("specific").Once()
	fallback := m.On("Publish", AnyArgs).Return("default").Once()

	assert.Equal(t, "specific", m.MethodCalled("Publish", "special").String(0))
	satisfied, _ := m.checkExpectation(fallback)
	assert.False(t, satisfied)
	assert.True(t, m.IsMethodCallable(t, "Publish"))
	assert.Equal(t, "default", m.MethodCalled("Publish").String(0))
	assert.False(t, m.IsMethodCallable(t, "Publish", "another"))
	assert.True(t, m.AssertExpectations(t))
	assert.Panics(t, func() { m.MethodCalled("Publish", "another") })
}

func TestAnyArgsUnsetIsIndependentOfSpecificExpectations(t *testing.T) {
	var m Mock
	specific := m.On("Publish", "special").Return("specific")
	fallback := m.On("Publish", AnyArgs).Return("default")
	specific.Unset()
	assert.Equal(t, "default", m.MethodCalled("Publish", "special").String(0))

	m.On("Publish", "special").Return("specific")
	fallback.Unset()
	assert.Equal(t, "specific", m.MethodCalled("Publish", "special").String(0))
	assert.Panics(t, func() { m.MethodCalled("Publish", "another") })
}

func TestAnyArgsDoesNotMatchWithinAnArgumentList(t *testing.T) {
	_, count := Arguments{"message", AnyArgs}.Diff([]interface{}{"message", 42})
	assert.NotZero(t, count)
	_, count = Arguments{"message"}.Diff([]interface{}{AnyArgs})
	assert.NotZero(t, count)
	_, count = Arguments{Anything}.Diff([]interface{}{1, 2})
	assert.NotZero(t, count)
}
