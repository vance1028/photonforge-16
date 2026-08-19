package service

import (
	"context"
	"fmt"
	"time"

	"photonforge-calibration/internal/domain"
)

func (s *Service) ComplianceReport(ctx context.Context, case_recordID string) (domain.ComplianceReport, error) {
	if _, err := s.repo.GetTestProgram(ctx, case_recordID); err != nil {
		return domain.ComplianceReport{}, err
	}
	repo, ok := s.repo.(interface {
		ComplianceReport(context.Context, string, time.Time) (domain.ComplianceReport, error)
	})
	if !ok {
		return domain.ComplianceReport{}, fmt.Errorf("report repository unavailable")
	}
	return repo.ComplianceReport(ctx, case_recordID, s.now())
}

func (s *Service) PublicMeasurementJob(task domain.MeasurementJob) map[string]any {
	return map[string]any{"id": task.ID, "task_code": domain.RedactTaskCode(task.TaskCode), "status": task.Status, "expires_at": task.ExpiresAt, "version": task.Version}
}
