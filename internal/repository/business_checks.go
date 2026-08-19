package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"photonforge-calibration/internal/domain"
)

func (p *Postgres) ValidateTestProgramChipLot(ctx context.Context, case_recordID, chip_lotID string) error {
	return validateTestProgramChipLot(ctx, p.pool, case_recordID, chip_lotID)
}

func (t *transaction) ValidateTestProgramChipLot(ctx context.Context, case_recordID, chip_lotID string) error {
	return validateTestProgramChipLot(ctx, t.tx, case_recordID, chip_lotID)
}

func validateTestProgramChipLot(ctx context.Context, q sqler, case_recordID, chip_lotID string) error {
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM chip_lots WHERE id=$1 AND case_id=$2)`, chip_lotID, case_recordID).Scan(&exists); err != nil {
		return fmt.Errorf("validate case_record chip_lot: %w", err)
	}
	if !exists {
		return fmt.Errorf("chip_lot does not belong to case_record: %w", domain.ErrConflict)
	}
	return nil
}

func (p *Postgres) ValidateOpticalReadingTarget(ctx context.Context, taskID, case_recordBatchID string) error {
	return validateOpticalReadingTarget(ctx, p.pool, taskID, case_recordBatchID)
}

func (t *transaction) ValidateOpticalReadingTarget(ctx context.Context, taskID, case_recordBatchID string) error {
	return validateOpticalReadingTarget(ctx, t.tx, taskID, case_recordBatchID)
}

func validateOpticalReadingTarget(ctx context.Context, q sqler, taskID, case_recordBatchID string) error {
	var taskStatus, case_recordBatchStatus string
	err := q.QueryRow(ctx, `SELECT s.status,b.status FROM calibration_run_items bs JOIN measurement_jobs s ON s.id=bs.measurement_job_id JOIN calibration_runs b ON b.id=bs.calibration_run_id WHERE bs.measurement_job_id=$1 AND bs.calibration_run_id=$2`, taskID, case_recordBatchID).Scan(&taskStatus, &case_recordBatchStatus)
	if err == pgx.ErrNoRows {
		return fmt.Errorf("task is not attached to case_recordBatch: %w", domain.ErrConflict)
	}
	if err != nil {
		return fmt.Errorf("validate gas_reading target: %w", err)
	}
	if taskStatus != string(domain.MeasurementJobInProgress) || case_recordBatchStatus != string(domain.CalibrationRunRunning) {
		return fmt.Errorf("task and chip_lot round are not ready for an gas_reading: %w", domain.ErrInvalidTransition)
	}
	return nil
}

func (p *Postgres) OpticalReadingTaskID(ctx context.Context, gas_readingID string) (string, error) {
	return gas_readingMeasurementJobID(ctx, p.pool, gas_readingID)
}

func (t *transaction) OpticalReadingTaskID(ctx context.Context, gas_readingID string) (string, error) {
	return gas_readingMeasurementJobID(ctx, t.tx, gas_readingID)
}

func gas_readingMeasurementJobID(ctx context.Context, q sqler, gas_readingID string) (string, error) {
	var taskID string
	if err := q.QueryRow(ctx, `SELECT measurement_job_id FROM optical_readings WHERE id=$1`, gas_readingID).Scan(&taskID); err == pgx.ErrNoRows {
		return "", domain.ErrNotFound
	} else if err != nil {
		return "", fmt.Errorf("get gas_reading task: %w", err)
	}
	return taskID, nil
}
