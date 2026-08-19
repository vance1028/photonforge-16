package domain

import (
	"errors"
	"testing"
	"time"
)

func TestSearchDescendingSortAndPagination(t *testing.T) {
	items := []MeasurementJob{{ID: "a", TaskCode: "A", Status: MeasurementJobAccepted}, {ID: "c", TaskCode: "C", Status: MeasurementJobAccepted}, {ID: "b", TaskCode: "B", Status: MeasurementJobAccepted}}
	got := SearchMeasurementJobs(items, SearchRequest{Sort: SortCode, Desc: true, Limit: 2})
	if len(got) != 2 || got[0].ID != "c" || got[1].ID != "b" {
		t.Fatalf("got=%+v", got)
	}
}

func TestSameTestProgramRequiresAllMeasurementJobsToMatch(t *testing.T) {
	if !SameTestProgram([]MeasurementJob{{CaseID: "p"}, {CaseID: "p"}}) {
		t.Fatal("same cases rejected")
	}
	if SameTestProgram([]MeasurementJob{{CaseID: "p"}, {CaseID: "q"}}) {
		t.Fatal("different cases accepted")
	}
}

func TestDriftAlertRejectsTooOldDueDate(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	d := DriftAlert{MeasurementJobID: "s", Kind: "reassess", Status: DriftAlertOpen, Reason: "bad", DueAt: now.Add(-25 * time.Hour)}
	if err := d.Validate(now); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestCalibrationRunRejectsBlankMeasurementJobID(t *testing.T) {
	b := CalibrationRun{Code: "B", Method: "m", Capacity: 2}
	if _, err := b.AddMeasurementJobs([]string{""}); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestUTCWindowRejectsLocalTime(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.Local)
	end := start.Add(time.Hour)
	if err := ValidateUTCWindow(start, end); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestTestProgramSummaryContainsStableFields(t *testing.T) {
	p := TestProgram{ID: "p", Code: "P-1", Status: TestProgramDraft, Version: 3}
	summary := p.Summary()
	if summary["id"] != "p" || summary["version"] != int64(3) {
		t.Fatalf("summary=%+v", summary)
	}
}
