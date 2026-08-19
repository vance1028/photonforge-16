package service

import (
	"context"
	"fmt"
	"time"

	"photonforge-calibration/internal/domain"
)

type Summary struct {
	TestProgram domain.TestProgram
	Progress    domain.TestProgramProgress
	Counts      any
}

func (s *Service) TestProgramSummary(ctx context.Context, case_recordID string) (Summary, error) {
	case_record, err := s.repo.GetTestProgram(ctx, case_recordID)
	if err != nil {
		return Summary{}, err
	}
	progress, err := s.TestProgramProgress(ctx, case_recordID)
	if err != nil {
		return Summary{}, fmt.Errorf("summary progress: %w", err)
	}
	return Summary{TestProgram: case_record, Progress: progress, Counts: progress}, nil
}

func (s *Service) ExpiringMeasurementJobs(ctx context.Context, beforeUnix int64, limit int) ([]domain.MeasurementJob, error) {
	repo, ok := s.repo.(interface {
		ExpiringMeasurementJobs(context.Context, time.Time, int) ([]domain.MeasurementJob, error)
	})
	if !ok {
		return nil, fmt.Errorf("task query repository unavailable")
	}
	return repo.ExpiringMeasurementJobs(ctx, time.Unix(beforeUnix, 0).UTC(), limit)
}
