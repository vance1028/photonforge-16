package service

import (
	"context"
	"errors"
	"testing"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
)

type calibration_operatorTransactionRepository struct {
	repository.Repository
	calibration_operators map[string]domain.CalibrationOperator
	auditErr              error
}

func (r *calibration_operatorTransactionRepository) InTx(ctx context.Context, fn func(repository.Repository) error) error {
	pending := make(map[string]domain.CalibrationOperator, len(r.calibration_operators))
	for id, calibration_operator := range r.calibration_operators {
		pending[id] = calibration_operator
	}
	tx := &calibration_operatorTransactionRepository{calibration_operators: pending, auditErr: r.auditErr}
	if err := fn(tx); err != nil {
		return err
	}
	r.calibration_operators = pending
	return nil
}

func (r *calibration_operatorTransactionRepository) CreateCalibrationOperatorOutsideTransaction(_ context.Context, calibration_operator domain.CalibrationOperator) error {
	r.calibration_operators[calibration_operator.ID] = calibration_operator
	return nil
}

func (r *calibration_operatorTransactionRepository) CreateCalibrationOperator(_ context.Context, calibration_operator domain.CalibrationOperator) error {
	r.calibration_operators[calibration_operator.ID] = calibration_operator
	return nil
}

func (r *calibration_operatorTransactionRepository) WriteAudit(context.Context, repository.AuditInput) error {
	return r.auditErr
}

func TestCalibrationOperatorRegistrationRollsBackWhenAuditFails(t *testing.T) {
	repo := &calibration_operatorTransactionRepository{calibration_operators: map[string]domain.CalibrationOperator{}, auditErr: errors.New("audit rejected")}
	_, err := New(repo).RegisterCalibrationOperator(t.Context(), RequestMeta{RequestID: "calibration_operator-create"}, "Rollback CalibrationOperator", domain.RoleSafetySupervisor)
	if err == nil {
		t.Fatal("calibration_operator registration succeeded despite audit failure")
	}
	if len(repo.calibration_operators) != 0 {
		t.Fatalf("persisted calibration_operators=%d", len(repo.calibration_operators))
	}
}
