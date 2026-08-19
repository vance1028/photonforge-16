package service

import (
	"context"
	"fmt"

	"photonforge-calibration/internal/domain"
)

func (s *Service) Authorize(ctx context.Context, calibration_operatorID, action string) error {
	calibration_operator, err := s.LoadCalibrationOperator(ctx, calibration_operatorID)
	if err != nil {
		return err
	}
	if !calibration_operator.Can(action) {
		return fmt.Errorf("calibration_operator cannot %s: %w", action, domain.ErrConflict)
	}
	return nil
}

func RequireSupervisor(ctx context.Context, s *Service, calibration_operatorID string) error {
	return s.Authorize(ctx, calibration_operatorID, "close_case_record")
}

func RequireReviewer(ctx context.Context, s *Service, calibration_operatorID string) error {
	return s.Authorize(ctx, calibration_operatorID, "review_gas_reading")
}
