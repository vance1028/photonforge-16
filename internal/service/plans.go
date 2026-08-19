package service

import (
	"context"
	"fmt"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
)

func (s *Service) ListTestPrograms(ctx context.Context, filter repository.TestProgramFilter) ([]domain.TestProgram, int, error) {
	repo, ok := s.repo.(interface {
		ListTestPrograms(context.Context, repository.TestProgramFilter) ([]domain.TestProgram, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("case_record query repository unavailable")
	}
	items, total, err := repo.ListTestPrograms(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.TestProgram(nil), items...), total, nil
}

func (s *Service) ListTestProgramChipLots(ctx context.Context, case_recordID string) ([]domain.ChipLot, error) {
	repo, ok := s.repo.(interface {
		ListTestProgramChipLots(context.Context, string) ([]domain.ChipLot, error)
	})
	if !ok {
		return nil, fmt.Errorf("chip_lot query repository unavailable")
	}
	items, err := repo.ListTestProgramChipLots(ctx, case_recordID)
	if err != nil {
		return nil, err
	}
	return append([]domain.ChipLot(nil), items...), nil
}
