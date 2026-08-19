package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"photonforge-calibration/internal/domain"
)

func (p *Postgres) CreateCalibrationOperator(ctx context.Context, calibration_operator domain.CalibrationOperator) error {
	return createCalibrationOperator(ctx, p.pool, calibration_operator)
}
func (t *transaction) CreateCalibrationOperator(ctx context.Context, calibration_operator domain.CalibrationOperator) error {
	return createCalibrationOperator(ctx, t.tx, calibration_operator)
}

func (p *Postgres) GetCalibrationOperator(ctx context.Context, id string) (domain.CalibrationOperator, error) {
	return getCalibrationOperator(ctx, p.pool, id)
}
func (t *transaction) GetCalibrationOperator(ctx context.Context, id string) (domain.CalibrationOperator, error) {
	return getCalibrationOperator(ctx, t.tx, id)
}

func createCalibrationOperator(ctx context.Context, q sqler, calibration_operator domain.CalibrationOperator) error {
	if err := calibration_operator.Validate(); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `INSERT INTO calibration_operators(id,name,role) VALUES ($1,$2,$3)`, calibration_operator.ID, calibration_operator.Name, calibration_operator.Role)
	return wrapWrite(err)
}

func getCalibrationOperator(ctx context.Context, q sqler, id string) (domain.CalibrationOperator, error) {
	var calibration_operator domain.CalibrationOperator
	err := q.QueryRow(ctx, `SELECT id,name,role FROM calibration_operators WHERE id=$1`, id).Scan(&calibration_operator.ID, &calibration_operator.Name, &calibration_operator.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.CalibrationOperator{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.CalibrationOperator{}, fmt.Errorf("get calibration_operator: %w", err)
	}
	return calibration_operator, nil
}
