package service

import (
	"context"
	"fmt"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
)

func (s *Service) CreateMeasurementJobsBulk(ctx context.Context, meta RequestMeta, requests []domain.MeasurementJobRequest) ([]domain.BulkItemResult, error) {
	now := s.now()
	if len(requests) == 0 {
		return nil, fmt.Errorf("at least one task is required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBulkRequests(requests, now); err != nil {
		return nil, err
	}
	inputs := make([]repository.MeasurementJobInput, len(requests))
	for i, request := range requests {
		inputs[i] = repository.MeasurementJobInput{CaseID: request.CaseID, ChipLotID: request.ChipLotID, TaskCode: request.TaskCode, ExpiresAt: request.ExpiresAt}
	}
	var measurement_jobs []domain.MeasurementJob
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		for _, input := range inputs {
			placement, ok := tx.(interface {
				ValidateTestProgramChipLot(context.Context, string, string) error
			})
			if !ok {
				return fmt.Errorf("task placement repository unavailable")
			}
			if err := placement.ValidateTestProgramChipLot(ctx, input.CaseID, input.ChipLotID); err != nil {
				return err
			}
			task, err := tx.CreateMeasurementJob(ctx, input)
			if err != nil {
				return err
			}
			measurement_jobs = append(measurement_jobs, task)
		}
		return tx.WriteAudit(ctx, audit(meta, "task_case_recordBatch", requests[0].CaseID, "create_bulk", "success", nil))
	})
	if err != nil {
		return nil, err
	}
	result := make([]domain.BulkItemResult, len(measurement_jobs))
	for i, task := range measurement_jobs {
		result[i] = domain.BulkItemResult{Index: i, TaskCode: task.TaskCode, MeasurementJobID: task.ID}
	}
	return result, nil
}

func (s *Service) ValidateBulkForChipLot(requests []domain.MeasurementJobRequest, chip_lotID string) error {
	if err := domain.ValidateBulkRequests(requests, s.now()); err != nil {
		return err
	}
	for _, request := range requests {
		if request.ChipLotID != chip_lotID {
			return fmt.Errorf("task chip_lot differs from case_recordBatch chip_lot: %w", domain.ErrConflict)
		}
	}
	return nil
}
