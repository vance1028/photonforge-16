package service

import (
	"context"
	"fmt"
	"time"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
)

func (s *Service) MarkExpiredMeasurementJobs(ctx context.Context, now time.Time, limit int) (repository.ReconcileResult, error) {
	repo, ok := s.repo.(interface {
		MarkExpiredMeasurementJobsUncase_recordBatched(context.Context, time.Time, int) (repository.ReconcileResult, error)
	})
	if !ok {
		return repository.ReconcileResult{}, fmt.Errorf("reconcile repository unavailable")
	}
	return repo.MarkExpiredMeasurementJobsUncase_recordBatched(ctx, now, limit)
}

func (s *Service) SearchMeasurementJobsAdvanced(ctx context.Context, request domain.SearchRequest) (repository.Page, error) {
	repo, ok := s.repo.(interface {
		SearchMeasurementJobs(context.Context, domain.SearchRequest) (repository.Page, error)
	})
	if !ok {
		return repository.Page{}, fmt.Errorf("search repository unavailable")
	}
	return repo.SearchMeasurementJobs(ctx, request)
}
