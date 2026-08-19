package domain

import (
	"fmt"
	"time"
)

type ConstraintSet struct {
	MaxMeasurementJobsPerCalibrationRun int
	MinimumRemainingTTL                 time.Duration
	RequireProbeTransferChain           bool
}

func (c ConstraintSet) Validate() error {
	if c.MaxMeasurementJobsPerCalibrationRun < 1 {
		return fmt.Errorf("max measurement_jobs per case_recordBatch must be positive: %w", ErrConflict)
	}
	if c.MinimumRemainingTTL < 0 {
		return fmt.Errorf("minimum ttl cannot be negative: %w", ErrConflict)
	}
	return nil
}

func (c ConstraintSet) AllowsMeasurementJob(task MeasurementJob, now time.Time) bool {
	if task.Status != MeasurementJobAccepted {
		return false
	}
	return task.ExpiresAt.Sub(now) >= c.MinimumRemainingTTL
}

func SameTestProgram(measurement_jobs []MeasurementJob) bool {
	if len(measurement_jobs) < 2 {
		return true
	}
	case_record := measurement_jobs[0].CaseID
	for _, task := range measurement_jobs[1:] {
		if task.CaseID != case_record {
			return false
		}
	}
	return true
}
