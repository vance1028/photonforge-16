package service

import (
	"context"
	"fmt"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
)

func (s *Service) StartCalibrationRun(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeCalibrationRun(ctx, meta, id, version, domain.CalibrationRunRunning, "start")
}

func (s *Service) CompleteCalibrationRun(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeCalibrationRun(ctx, meta, id, version, domain.CalibrationRunCompleted, "complete")
}

func (s *Service) CancelCalibrationRun(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeCalibrationRun(ctx, meta, id, version, domain.CalibrationRunCancelled, "cancel")
}

func (s *Service) changeCalibrationRun(ctx context.Context, meta RequestMeta, id string, version int64, next domain.CalibrationRunStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			StartCalibrationRun(context.Context, string, int64) error
			CompleteCalibrationRun(context.Context, string, int64) error
			CancelCalibrationRun(context.Context, string, int64) error
		})
		if !ok {
			return fmt.Errorf("case_recordBatch repository unavailable")
		}
		var err error
		switch next {
		case domain.CalibrationRunRunning:
			err = repo.StartCalibrationRun(ctx, id, version)
		case domain.CalibrationRunCompleted:
			err = repo.CompleteCalibrationRun(ctx, id, version)
		case domain.CalibrationRunCancelled:
			err = repo.CancelCalibrationRun(ctx, id, version)
		}
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "case_record_batch", id, action, "success", nil))
	})
}
