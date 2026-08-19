package repository

import (
	"context"
	"fmt"

	"photonforge-calibration/internal/domain"
)

func (p *Postgres) TestProgramProgress(ctx context.Context, case_recordID string) (domain.TestProgramProgress, error) {
	return case_recordProgress(ctx, p.pool, case_recordID)
}

func case_recordProgress(ctx context.Context, q sqler, case_recordID string) (domain.TestProgramProgress, error) {
	var progress domain.TestProgramProgress
	progress.CaseID = case_recordID
	err := q.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM chip_lots WHERE case_id=$1),
		COALESCE((SELECT sum(required_cycles) FROM chip_lots WHERE case_id=$1),0),
		count(*) FILTER (WHERE status='completed'),
		count(*) FILTER (WHERE status='accepted'),
		count(*) FILTER (WHERE status='in_progress'),
		count(*) FILTER (WHERE status='verified'),
		count(*) FILTER (WHERE status='rejected'),
		count(*) FILTER (WHERE status='archived')
		FROM measurement_jobs WHERE case_id=$1`, case_recordID).Scan(&progress.ChipLots, &progress.Required, &progress.Completed, &progress.Accepted, &progress.InProgress, &progress.Verified, &progress.Rejected, &progress.Archived)
	if err != nil {
		return domain.TestProgramProgress{}, fmt.Errorf("case_record progress: %w", err)
	}
	return progress, nil
}
