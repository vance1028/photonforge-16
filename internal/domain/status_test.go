package domain

import (
	"errors"
	"testing"
	"time"
)

func TestTestProgramTransitions(t *testing.T) {
	cases := []struct {
		from, to TestProgramStatus
		want     bool
	}{
		{TestProgramDraft, TestProgramScheduled, true},
		{TestProgramScheduled, TestProgramActive, true},
		{TestProgramActive, TestProgramClosed, true},
		{TestProgramDraft, TestProgramActive, false},
		{TestProgramClosed, TestProgramDraft, false},
	}
	for _, tc := range cases {
		if got := tc.from.CanMoveTo(tc.to); got != tc.want {
			t.Errorf("%s -> %s = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestMeasurementJobMoveSetsTimestampsAndVersion(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	task := MeasurementJob{ID: "s1", TaskCode: "S-1", Status: MeasurementJobQueued, ExpiresAt: now.Add(time.Hour), Version: 3}
	updated, err := task.Move(MeasurementJobCompleted, now)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != MeasurementJobCompleted || updated.Version != 4 || updated.CompletedAt == nil || !updated.CompletedAt.Equal(now) {
		t.Fatalf("unexpected collected task: %+v", updated)
	}
}

func TestMeasurementJobRejectsInvalidMoveAndExpiredMeasurementJob(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	task := MeasurementJob{TaskCode: "S-1", Status: MeasurementJobQueued, ExpiresAt: now.Add(-time.Minute), Version: 1}
	if _, err := task.Move(MeasurementJobAccepted, now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("invalid transition error = %v", err)
	}
	task.Status = MeasurementJobCompleted
	if _, err := task.Move(MeasurementJobProbeTransferPending, now); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired error = %v", err)
	}
}

func TestOpticalReadingOutcomeUsesInclusiveThreshold(t *testing.T) {
	if OpticalReadingVerified != OpticalReadingStatus("verified") {
		t.Fatal("approved value changed")
	}
	if OpticalReadingStatus(OpticalReadingVerified).Outcome(10, 10) != OpticalReadingVerified {
		t.Fatal("value at limit should be approved")
	}
	if OpticalReadingStatus(OpticalReadingVerified).Outcome(10.01, 10) != OpticalReadingRejected {
		t.Fatal("value over limit should be rejected")
	}
}
