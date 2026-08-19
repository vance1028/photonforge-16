package service

import (
	"context"
	"fmt"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
)

func (s *Service) ListCalibrationOperators(ctx context.Context, role domain.CalibrationOperatorRole, limit, offset int) ([]domain.CalibrationOperator, int, error) {
	repo, ok := s.repo.(interface {
		ListCalibrationOperators(context.Context, domain.CalibrationOperatorRole, int, int) ([]domain.CalibrationOperator, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("calibration_operator query repository unavailable")
	}
	items, total, err := repo.ListCalibrationOperators(ctx, role, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.CalibrationOperator(nil), items...), total, nil
}

func (s *Service) RenameCalibrationOperator(ctx context.Context, meta RequestMeta, id, name string) error {
	if err := validateCode(name, "calibration_operator name"); err != nil {
		return err
	}
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			RenameCalibrationOperator(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("calibration_operator mutation repository unavailable")
		}
		if err := repo.RenameCalibrationOperator(ctx, id, name); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "calibration_operator", id, "rename", "success", nil))
	})
}
