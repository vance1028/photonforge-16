package domain

import (
	"testing"
	"time"
)

func TestCollectionRequiresAnOpenTestProgramWindow(t *testing.T) {
	now := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	case_record := TestProgram{Status: TestProgramActive, StartsAt: now.Add(-2 * time.Hour), EndsAt: now.Add(-time.Hour)}
	if TestProgramExecutionAllowed(case_record, now) {
		t.Fatal("collection allowed after case_record window ended")
	}
}
