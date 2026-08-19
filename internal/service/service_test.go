package service

import (
	"errors"
	"testing"
	"time"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
)

func TestCreateCalibrationRunRejectsEmptyAndOversizedRequestsBeforePersistence(t *testing.T) {
	svc := New(nil)
	if _, err := svc.CreateCalibrationRun(t.Context(), RequestMeta{}, repository.CalibrationRunInput{Code: "B", Method: "m", Capacity: 1}, nil); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("empty case_recordBatch error = %v", err)
	}
	if _, err := svc.CreateCalibrationRun(t.Context(), RequestMeta{}, repository.CalibrationRunInput{Code: "B", Method: "m", Capacity: 1}, []string{"a", "b"}); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("oversized case_recordBatch error = %v", err)
	}
}

func TestCreateTestProgramRejectsMissingChipLotsBeforeTransaction(t *testing.T) {
	svc := New(nil)
	now := time.Now().UTC()
	_, err := svc.CreateTestProgram(t.Context(), RequestMeta{}, CreateTestProgramRequest{Code: "P", Name: "TestProgram", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: "calibration_operator", ChipLots: nil})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("missing chip_lots error = %v", err)
	}
}

func TestReviewOpticalReadingRejectsInvalidMeasurementJobVersion(t *testing.T) {
	if domain.MeasurementJobStatus("in_progress").CanMoveTo(domain.MeasurementJobRejected) == false {
		t.Fatal("in-progress chip_lot should support rejection")
	}
	if domain.MeasurementJobStatus("queued").CanMoveTo(domain.MeasurementJobRejected) {
		t.Fatal("queued task cannot be rejected")
	}
}
