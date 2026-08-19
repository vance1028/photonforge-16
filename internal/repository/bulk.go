package repository

import (
	"context"
	"fmt"

	"photonforge-calibration/internal/domain"
)

func (p *Postgres) CreateMeasurementJobsBulk(ctx context.Context, inputs []MeasurementJobInput) ([]domain.MeasurementJob, error) {
	var measurement_jobs []domain.MeasurementJob
	err := p.InTx(ctx, func(tx Repository) error {
		for _, input := range inputs {
			task, err := tx.CreateMeasurementJob(ctx, input)
			if err != nil {
				return fmt.Errorf("create task %s: %w", input.TaskCode, err)
			}
			measurement_jobs = append(measurement_jobs, task)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return append([]domain.MeasurementJob(nil), measurement_jobs...), nil
}

func ValidateBulkCapacity(inputs []MeasurementJobInput, capacity int) error {
	if capacity < 1 || len(inputs) > capacity {
		return domain.ErrCapacityExceeded
	}
	return nil
}
