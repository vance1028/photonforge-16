package integration

import (
	"testing"

	"github.com/google/uuid"
	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
	"photonforge-calibration/internal/service"
)

func TestCalibrationOperatorCreationRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	svc := service.New(repository.NewPostgres(pool))
	missingCalibrationOperator := uuid.NewString()
	_, err := svc.RegisterCalibrationOperator(ctx, service.RequestMeta{RequestID: "rollback", CalibrationOperatorID: &missingCalibrationOperator}, "Rollback CalibrationOperator", domain.RoleSafetySupervisor)
	if err == nil {
		t.Fatal("calibration_operator creation succeeded despite rejected audit event")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM calibration_operators WHERE name='Rollback CalibrationOperator'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("calibration_operator survived audit rollback: %d", count)
	}
}

func TestCalibrationRunTransitionRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	case_recordBatchID, err := repo.CreateCalibrationRun(ctx, repository.CalibrationRunInput{Code: "ROLLBACK-ROUND", Method: "daily-chip_lot", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	missingCalibrationOperator := uuid.NewString()
	err = service.New(repo).StartCalibrationRun(ctx, service.RequestMeta{RequestID: "rollback", CalibrationOperatorID: &missingCalibrationOperator}, case_recordBatchID, 1)
	if err == nil {
		t.Fatal("case_recordBatch transition succeeded despite rejected audit event")
	}
	var status string
	var version int64
	if err := pool.QueryRow(ctx, `SELECT status,version FROM calibration_runs WHERE id=$1`, case_recordBatchID).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.CalibrationRunQueued) || version != 1 {
		t.Fatalf("case_recordBatch survived audit rollback: status=%s version=%d", status, version)
	}
}
