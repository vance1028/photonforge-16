package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"photonforge-calibration/internal/domain"
)

func (p *Postgres) CloseDriftAlert(ctx context.Context, id string, now time.Time) error {
	return closeDriftAlert(ctx, p.pool, id, now)
}
func (t *transaction) CloseDriftAlert(ctx context.Context, id string, now time.Time) error {
	return closeDriftAlert(ctx, t.tx, id, now)
}

func (p *Postgres) GetDriftAlert(ctx context.Context, id string) (domain.DriftAlert, error) {
	var d domain.DriftAlert
	err := p.pool.QueryRow(ctx, `SELECT id,measurement_job_id,kind,status,reason,due_at,closed_at FROM drift_alerts WHERE id=$1`, id).Scan(&d.ID, &d.MeasurementJobID, &d.Kind, &d.Status, &d.Reason, &d.DueAt, &d.ClosedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.DriftAlert{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.DriftAlert{}, fmt.Errorf("get safety_alert: %w", err)
	}
	return d, nil
}

func closeDriftAlert(ctx context.Context, q sqler, id string, now time.Time) error {
	result, err := q.Exec(ctx, `UPDATE drift_alerts SET status='closed',closed_at=$1 WHERE id=$2 AND status IN ('open','in_progress')`, now, id)
	if err != nil {
		return fmt.Errorf("close safety_alert: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (p *Postgres) MarkDriftAlertInProgress(ctx context.Context, id string) error {
	return markDriftAlertInProgress(ctx, p.pool, id)
}

func (t *transaction) MarkDriftAlertInProgress(ctx context.Context, id string) error {
	return markDriftAlertInProgress(ctx, t.tx, id)
}

func markDriftAlertInProgress(ctx context.Context, q sqler, id string) error {
	result, err := q.Exec(ctx, `UPDATE drift_alerts SET status='in_progress' WHERE id=$1 AND status='open'`, id)
	if err != nil {
		return fmt.Errorf("mark safety_alert in progress: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
