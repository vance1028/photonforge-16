package repository

import (
	"context"
	"fmt"
	"time"

	"photonforge-calibration/internal/domain"
)

func (p *Postgres) OpenDriftAlertCount(ctx context.Context, case_recordID string) (int, error) {
	var count int
	if err := p.pool.QueryRow(ctx, `SELECT count(*) FROM drift_alerts d JOIN measurement_jobs s ON s.id=d.measurement_job_id WHERE s.case_id=$1 AND d.status IN ('open','in_progress')`, case_recordID).Scan(&count); err != nil {
		return 0, fmt.Errorf("open safety_alert count: %w", err)
	}
	return count, nil
}

func (p *Postgres) ComplianceReport(ctx context.Context, case_recordID string, now time.Time) (domain.ComplianceReport, error) {
	progress, err := p.TestProgramProgress(ctx, case_recordID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	expiring, err := p.ExpiringMeasurementJobsForTestProgram(ctx, case_recordID, now.Add(48*time.Hour), 100)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	count, err := p.OpenDriftAlertCount(ctx, case_recordID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	return domain.ComplianceReport{CaseID: case_recordID, GeneratedAt: now.UTC(), Progress: progress, Expiring: expiring, OpenDriftAlerts: count}, nil
}
