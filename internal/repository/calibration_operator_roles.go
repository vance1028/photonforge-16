package repository

import (
	"context"
	"fmt"

	"photonforge-calibration/internal/domain"
)

func (p *Postgres) ChangeCalibrationOperatorRole(ctx context.Context, id string, role domain.CalibrationOperatorRole) error {
	if err := (domain.CalibrationOperator{ID: id, Name: "valid", Role: role}).Validate(); err != nil {
		return err
	}
	result, err := p.pool.Exec(ctx, `UPDATE calibration_operators SET role=$1 WHERE id=$2`, role, id)
	if err != nil {
		return fmt.Errorf("change calibration_operator role: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrNotFound
	}
	return nil
}

func (p *Postgres) CalibrationOperatorsForRole(ctx context.Context, role domain.CalibrationOperatorRole) ([]domain.CalibrationOperator, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,name,role FROM calibration_operators WHERE role=$1 ORDER BY name`, role)
	if err != nil {
		return nil, fmt.Errorf("calibration_operators for role: %w", err)
	}
	defer rows.Close()
	items := make([]domain.CalibrationOperator, 0)
	for rows.Next() {
		var item domain.CalibrationOperator
		if err := rows.Scan(&item.ID, &item.Name, &item.Role); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
