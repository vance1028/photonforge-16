package domain

import (
	"errors"
	"testing"
)

func TestCalibrationRunAddsMeasurementJobsWithoutSharingSlice(t *testing.T) {
	b := CalibrationRun{Code: "B-1", Method: "water-ph", Capacity: 3, MeasurementJobs: []string{"s1"}}
	updated, err := b.AddMeasurementJobs([]string{"s2"})
	if err != nil {
		t.Fatal(err)
	}
	updated.MeasurementJobs[0] = "changed"
	if b.MeasurementJobs[0] != "s1" {
		t.Fatal("case_recordBatch input slice was polluted")
	}
	if len(updated.MeasurementJobs) != 2 {
		t.Fatalf("measurement_jobs = %v", updated.MeasurementJobs)
	}
}

func TestCalibrationRunRejectsDuplicateAndCapacityOverflow(t *testing.T) {
	b := CalibrationRun{Code: "B-1", Method: "water-ph", Capacity: 2, MeasurementJobs: []string{"s1"}}
	if _, err := b.AddMeasurementJobs([]string{"s1"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate error = %v", err)
	}
	if _, err := b.AddMeasurementJobs([]string{"s2", "s3"}); !errors.Is(err, ErrCapacityExceeded) {
		t.Fatalf("capacity error = %v", err)
	}
}

func TestCalibrationRunValidation(t *testing.T) {
	if err := (CalibrationRun{Code: "B", Method: "m", Capacity: 1}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (CalibrationRun{Code: "B", Method: "m", Capacity: 0}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("invalid capacity error = %v", err)
	}
}
