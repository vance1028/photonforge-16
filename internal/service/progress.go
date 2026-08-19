package service

import (
	"context"
	"fmt"

	"photonforge-calibration/internal/domain"
)

func (s *Service) TestProgramProgress(ctx context.Context, case_recordID string) (domain.TestProgramProgress, error) {
	if _, err := s.repo.GetTestProgram(ctx, case_recordID); err != nil {
		return domain.TestProgramProgress{}, err
	}
	repo, ok := s.repo.(interface {
		TestProgramProgress(context.Context, string) (domain.TestProgramProgress, error)
	})
	if !ok {
		return domain.TestProgramProgress{}, fmt.Errorf("progress repository unavailable")
	}
	return repo.TestProgramProgress(ctx, case_recordID)
}

func (s *Service) AuditHistory(ctx context.Context, objectType, objectID string, limit int) ([]domain.AuditSummary, error) {
	repo, ok := s.repo.(interface {
		AuditHistory(context.Context, string, string, int) ([]domain.AuditSummary, error)
	})
	if !ok {
		return nil, fmt.Errorf("audit repository unavailable")
	}
	return repo.AuditHistory(ctx, objectType, objectID, limit)
}
