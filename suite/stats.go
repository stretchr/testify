package suite

import "time"

// SuiteInformation stats stores stats for the whole suite execution.
type SuiteInformation struct {
	Start, End time.Time
	TestStats  map[string]*TestInformation
}

// TestInformation stores information about the execution of each test.
type TestInformation struct {
	TestName   string
	Start, End time.Time
	Passed     bool
}

func newSuiteInformation() *SuiteInformation {
	return &SuiteInformation{
		TestStats: make(map[string]*TestInformation),
	}
}

func (s *SuiteInformation) start(testName string) {
	if s == nil {
		return
	}
	if s.TestStats == nil {
		s.TestStats = make(map[string]*TestInformation)
	}
	s.TestStats[testName] = &TestInformation{
		TestName: testName,
		Start:    time.Now(),
	}
}

func (s *SuiteInformation) end(testName string, passed bool) {
	if s == nil {
		return
	}
	stats, ok := s.TestStats[testName]
	if !ok || stats == nil {
		return
	}
	stats.End = time.Now()
	stats.Passed = passed
}

func (s *SuiteInformation) Passed() bool {
	if s == nil {
		return true
	}
	for _, stats := range s.TestStats {
		if stats != nil && !stats.Passed {
			return false
		}
	}

	return true
}
