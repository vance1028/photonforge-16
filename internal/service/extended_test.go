package service

import (
	"errors"
	"testing"
	"time"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
)

func TestAuthorizeRequiresRepositoryAndPermission(t *testing.T) {
	svc := New(nil)
	if err := svc.Authorize(t.Context(), "calibration_operator", "complete"); err == nil {
		t.Fatal("authorization succeeded without repository")
	}
}

func TestOpenDriftAlertRejectsOldDueTime(t *testing.T) {
	svc := New(nil).WithClock(func() time.Time { return time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC) })
	_, err := svc.OpenDriftAlert(t.Context(), RequestMeta{}, repository.DriftAlertInput{MeasurementJobID: "s1", Kind: "reassess", Reason: "bad", DueAt: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestValidateBulkForChipLotRejectsMixedChipLots(t *testing.T) {
	svc := New(nil).WithClock(time.Now)
	requests := []domain.MeasurementJobRequest{{CaseID: "p", ChipLotID: "s1", TaskCode: "S-1", ExpiresAt: time.Now().Add(time.Hour)}, {CaseID: "p", ChipLotID: "s2", TaskCode: "S-2", ExpiresAt: time.Now().Add(time.Hour)}}
	if err := svc.ValidateBulkForChipLot(requests, "s1"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}
