package repository

import (
	"context"
	"fmt"
	"time"

	"photonforge-calibration/internal/domain"
)

type ProbeTransferRecord struct {
	ID               string
	MeasurementJobID string
	From             *string
	To               string
	Location         string
	RecordedAt       time.Time
	Note             string
}

func (p *Postgres) ListProbeTransfer(ctx context.Context, taskID string) ([]ProbeTransferRecord, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,measurement_job_id,from_operator,to_operator,location,recorded_at,note FROM probe_transfer_events WHERE measurement_job_id=$1 ORDER BY recorded_at,id`, taskID)
	if err != nil {
		return nil, fmt.Errorf("list probe_transfer: %w", err)
	}
	defer rows.Close()
	items := make([]ProbeTransferRecord, 0)
	for rows.Next() {
		var item ProbeTransferRecord
		if err := rows.Scan(&item.ID, &item.MeasurementJobID, &item.From, &item.To, &item.Location, &item.RecordedAt, &item.Note); err != nil {
			return nil, fmt.Errorf("scan probe_transfer: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ValidateProbeTransferSequence(items []ProbeTransferRecord) error {
	for i := 1; i < len(items); i++ {
		if items[i].RecordedAt.Before(items[i-1].RecordedAt) {
			return fmt.Errorf("probe_transfer sequence is not chronological: %w", domain.ErrConflict)
		}
		if items[i].From == nil || *items[i].From != items[i-1].To {
			return fmt.Errorf("probe_transfer chain has a broken probe_transfer: %w", domain.ErrConflict)
		}
	}
	return nil
}
