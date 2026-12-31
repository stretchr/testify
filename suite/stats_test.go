package suite

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPassedReturnsTrueWhenAllTestsPass(t *testing.T) {
	sinfo := newSuiteInformation()
	sinfo.TestStats = map[string]*TestInformation{
		"Test1": {TestName: "Test1", Passed: true},
		"Test2": {TestName: "Test2", Passed: true},
		"Test3": {TestName: "Test3", Passed: true},
	}

	assert.True(t, sinfo.Passed())
}

func TestPassedReturnsFalseWhenSomeTestFails(t *testing.T) {
	sinfo := newSuiteInformation()
	sinfo.TestStats = map[string]*TestInformation{
		"Test1": {TestName: "Test1", Passed: true},
		"Test2": {TestName: "Test2", Passed: false},
		"Test3": {TestName: "Test3", Passed: true},
	}

	assert.False(t, sinfo.Passed())
}

func TestPassedReturnsFalseWhenAllTestsFail(t *testing.T) {
	sinfo := newSuiteInformation()
	sinfo.TestStats = map[string]*TestInformation{
		"Test1": {TestName: "Test1", Passed: false},
		"Test2": {TestName: "Test2", Passed: false},
		"Test3": {TestName: "Test3", Passed: false},
	}

	assert.False(t, sinfo.Passed())
}

func TestSuiteInformationNilSafety(t *testing.T) {
	var nilInfo *SuiteInformation
	nilInfo.start("TestNil")
	nilInfo.end("TestNil", true)
	assert.True(t, nilInfo.Passed())

	sinfo := &SuiteInformation{}
	sinfo.end("TestMissing", true)
	sinfo.start("TestStarted")
	assert.NotNil(t, sinfo.TestStats["TestStarted"])
	sinfo.end("TestStarted", true)
	assert.True(t, sinfo.TestStats["TestStarted"].Passed)
	assert.True(t, sinfo.Passed())

	sinfo.TestStats["TestNilEntry"] = nil
	assert.True(t, sinfo.Passed())
}
