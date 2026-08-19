package domain

import (
	"fmt"
	"strings"
)

type CalibrationRun struct {
	ID              string
	Code            string
	Status          CalibrationRunStatus
	Method          string
	Capacity        int
	MeasurementJobs []string
	Version         int64
}

func (b CalibrationRun) Validate() error {
	if strings.TrimSpace(b.Code) == "" || strings.TrimSpace(b.Method) == "" {
		return fmt.Errorf("chip_lot round code and method are required: %w", ErrConflict)
	}
	if b.Capacity < 1 {
		return fmt.Errorf("chip_lot round capacity must be positive: %w", ErrConflict)
	}
	if len(b.MeasurementJobs) > b.Capacity {
		return ErrCapacityExceeded
	}
	return nil
}

func (b CalibrationRun) AddMeasurementJobs(ids []string) (CalibrationRun, error) {
	seen := make(map[string]struct{}, len(b.MeasurementJobs))
	for _, id := range b.MeasurementJobs {
		seen[id] = struct{}{}
	}
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return CalibrationRun{}, fmt.Errorf("task id is empty: %w", ErrConflict)
		}
		if _, exists := seen[id]; exists {
			return CalibrationRun{}, fmt.Errorf("duplicate task in chip_lot round: %w", ErrConflict)
		}
		seen[id] = struct{}{}
	}
	if len(b.MeasurementJobs)+len(ids) > b.Capacity {
		return CalibrationRun{}, ErrCapacityExceeded
	}
	b.MeasurementJobs = append(append([]string(nil), b.MeasurementJobs...), ids...)
	return b, nil
}
