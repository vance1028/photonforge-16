package domain

import "strings"

type MeasurementJobFilter struct {
	CaseID string
	Status MeasurementJobStatus
	Search string
}

func (f MeasurementJobFilter) Normalize() MeasurementJobFilter {
	f.CaseID = strings.TrimSpace(f.CaseID)
	f.Search = strings.TrimSpace(strings.ToLower(f.Search))
	return f
}

func (f MeasurementJobFilter) Matches(s MeasurementJob) bool {
	f = f.Normalize()
	if f.CaseID != "" && s.CaseID != f.CaseID {
		return false
	}
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	if f.Search != "" && !strings.Contains(strings.ToLower(s.TaskCode), f.Search) {
		return false
	}
	return true
}
