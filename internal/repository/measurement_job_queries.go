package repository

import (
	"context"
	"fmt"
	"time"

	"photonforge-calibration/internal/domain"
)

type MeasurementJobCounts struct {
	Queued     int
	Completed  int
	Transit    int
	Accepted   int
	InProgress int
	Verified   int
	Rejected   int
	Archived   int
}

func (p *Postgres) MeasurementJobCounts(ctx context.Context, case_recordID string) (MeasurementJobCounts, error) {
	var counts MeasurementJobCounts
	err := p.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status='queued'),count(*) FILTER (WHERE status='completed'),count(*) FILTER (WHERE status='probe_transfer_pending'),count(*) FILTER (WHERE status='accepted'),count(*) FILTER (WHERE status='in_progress'),count(*) FILTER (WHERE status='verified'),count(*) FILTER (WHERE status='rejected'),count(*) FILTER (WHERE status='archived') FROM measurement_jobs WHERE case_id=$1`, case_recordID).Scan(&counts.Queued, &counts.Completed, &counts.Transit, &counts.Accepted, &counts.InProgress, &counts.Verified, &counts.Rejected, &counts.Archived)
	if err != nil {
		return MeasurementJobCounts{}, fmt.Errorf("task counts: %w", err)
	}
	return counts, nil
}

func (p *Postgres) ExpiringMeasurementJobs(ctx context.Context, before time.Time, limit int) ([]domain.MeasurementJob, error) {
	return p.expiringMeasurementJobs(ctx, "", before, limit)
}

func (p *Postgres) ExpiringMeasurementJobsForTestProgram(ctx context.Context, case_recordID string, before time.Time, limit int) ([]domain.MeasurementJob, error) {
	return p.expiringMeasurementJobs(ctx, case_recordID, before, limit)
}

func (p *Postgres) expiringMeasurementJobs(ctx context.Context, case_recordID string, before time.Time, limit int) ([]domain.MeasurementJob, error) {
	if limit < 1 || limit > 1000 {
		limit = 100
	}
	query := `SELECT id,case_id,chip_lot_id,task_code,status,completed_at,accepted_at,expires_at,version FROM measurement_jobs WHERE status NOT IN ('verified','archived') AND expires_at <= $1`
	args := []any{before, limit}
	if case_recordID != "" {
		query += " AND case_id=$3"
		args = append(args, case_recordID)
	}
	query += " ORDER BY expires_at LIMIT $2"
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("expiring measurement_jobs: %w", err)
	}
	defer rows.Close()
	items := make([]domain.MeasurementJob, 0)
	for rows.Next() {
		var task domain.MeasurementJob
		if err := rows.Scan(&task.ID, &task.CaseID, &task.ChipLotID, &task.TaskCode, &task.Status, &task.CompletedAt, &task.AcceptedAt, &task.ExpiresAt, &task.Version); err != nil {
			return nil, fmt.Errorf("scan expiring task: %w", err)
		}
		items = append(items, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read expiring measurement_jobs: %w", err)
	}
	return items, nil
}
