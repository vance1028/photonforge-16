package repository

import (
	"context"
	"fmt"

	"photonforge-calibration/internal/domain"
)

type TestProgramFilter struct {
	Status domain.TestProgramStatus
	Search string
	Limit  int
	Offset int
}

func (p *Postgres) ListTestPrograms(ctx context.Context, filter TestProgramFilter) ([]domain.TestProgram, int, error) {
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 50
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	where := "WHERE TRUE"
	args := []any{filter.Limit, filter.Offset}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
	}
	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		where += fmt.Sprintf(" AND (code ILIKE $%d OR name ILIKE $%d)", len(args), len(args))
	}
	rows, err := p.pool.Query(ctx, fmt.Sprintf(`SELECT id,code,name,status,timezone,starts_at,ends_at,version,created_by FROM test_programs %s ORDER BY starts_at DESC LIMIT $1 OFFSET $2`, where), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list cases: %w", err)
	}
	defer rows.Close()
	items := make([]domain.TestProgram, 0)
	for rows.Next() {
		var item domain.TestProgram
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.Status, &item.Timezone, &item.StartsAt, &item.EndsAt, &item.Version, &item.CreatedBy); err != nil {
			return nil, 0, fmt.Errorf("scan case_record: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	countArgs := args[2:]
	countWhere := "WHERE TRUE"
	if filter.Status != "" {
		countWhere += " AND status=$1"
	}
	if filter.Search != "" {
		index := 1
		if filter.Status != "" {
			index = 2
		}
		countWhere += fmt.Sprintf(" AND (code ILIKE $%d OR name ILIKE $%d)", index, index)
	}
	var total int
	if err := p.pool.QueryRow(ctx, "SELECT count(*) FROM test_programs "+countWhere, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count cases: %w", err)
	}
	return items, total, nil
}

func (p *Postgres) ListTestProgramChipLots(ctx context.Context, case_recordID string) ([]domain.ChipLot, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,case_id,code,testbed_slot,required_cycles,completed_cycles FROM chip_lots WHERE case_id=$1 ORDER BY code`, case_recordID)
	if err != nil {
		return nil, fmt.Errorf("list case_record chip_lots: %w", err)
	}
	defer rows.Close()
	items := make([]domain.ChipLot, 0)
	for rows.Next() {
		var item domain.ChipLot
		if err := rows.Scan(&item.ID, &item.CaseID, &item.Code, &item.TestbedSlot, &item.RequiredCycles, &item.Completed); err != nil {
			return nil, fmt.Errorf("scan chip_lot: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
