package integration

import (
	"errors"
	"testing"
	"time"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
	"photonforge-calibration/internal/service"
)

func TestTestProgramProgressCountsEachChipLotRequirementOnce(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	calibration_operator := insertCalibrationOperator(t, ctx, pool, "chip_lot_calibration_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	case_record, err := svc.CreateTestProgram(ctx, service.RequestMeta{RequestID: "progress"}, service.CreateTestProgramRequest{
		Code: "PROGRESS", Name: "Progress", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: calibration_operator,
		ChipLots: []repository.ChipLotInput{{Code: "P-1", TestbedSlot: "A", RequiredCycles: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	repo := repository.NewPostgres(pool)
	for _, code := range []string{"P-S1", "P-S2"} {
		if _, err := repo.CreateMeasurementJob(ctx, repository.MeasurementJobInput{CaseID: case_record.TestProgram.ID, ChipLotID: case_record.ChipLotIDs[0], TaskCode: code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	progress, err := repo.TestProgramProgress(ctx, case_record.TestProgram.ID)
	if err != nil {
		t.Fatal(err)
	}
	if progress.ChipLots != 1 || progress.Required != 2 {
		t.Fatalf("progress=%+v", progress)
	}
}

func TestComplianceReportContainsOnlyItsTestProgramMeasurementJobs(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	calibration_operator := insertCalibrationOperator(t, ctx, pool, "chip_lot_calibration_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreateTestProgramResponse {
		case_record, err := svc.CreateTestProgram(ctx, service.RequestMeta{RequestID: code}, service.CreateTestProgramRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: calibration_operator,
			ChipLots: []repository.ChipLotInput{{Code: code + "-CHIP_LOT", TestbedSlot: "A", RequiredCycles: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return case_record
	}
	first, second := create("REPORT-A"), create("REPORT-B")
	repo := repository.NewPostgres(pool)
	for _, item := range []struct{ case_record, chip_lot, code string }{{first.TestProgram.ID, first.ChipLotIDs[0], "REPORT-S1"}, {second.TestProgram.ID, second.ChipLotIDs[0], "REPORT-S2"}} {
		if _, err := repo.CreateMeasurementJob(ctx, repository.MeasurementJobInput{CaseID: item.case_record, ChipLotID: item.chip_lot, TaskCode: item.code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	report, err := repo.ComplianceReport(ctx, first.TestProgram.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Expiring) != 1 || report.Expiring[0].CaseID != first.TestProgram.ID {
		t.Fatalf("expiring=%+v", report.Expiring)
	}
}

func TestCalibrationRunRejectsMeasurementJobsThatAreNotReadyForInProgress(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	calibration_operator := insertCalibrationOperator(t, ctx, pool, "chip_lot_calibration_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	case_record, err := svc.CreateTestProgram(ctx, service.RequestMeta{RequestID: "case_recordBatch"}, service.CreateTestProgramRequest{
		Code: "ROUND-READY", Name: "CalibrationRun", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: calibration_operator,
		ChipLots: []repository.ChipLotInput{{Code: "B-1", TestbedSlot: "A", RequiredCycles: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateMeasurementJob(ctx, service.RequestMeta{RequestID: "task"}, repository.MeasurementJobInput{CaseID: case_record.TestProgram.ID, ChipLotID: case_record.ChipLotIDs[0], TaskCode: "B-S1", ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.CreateCalibrationRun(ctx, service.RequestMeta{RequestID: "case_recordBatch-create"}, repository.CalibrationRunInput{Code: "B-1", Method: "daily-chip_lot", Capacity: 1}, []string{task.ID})
	if !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("err=%v", err)
	}
	var calibration_runs int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM calibration_runs WHERE code='B-1'`).Scan(&calibration_runs); err != nil {
		t.Fatal(err)
	}
	if calibration_runs != 0 {
		t.Fatalf("partial case_recordBatch count=%d", calibration_runs)
	}
}

func TestCalibrationRunAndAssignmentRejectSkippedStates(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	case_recordBatchID, err := repo.CreateCalibrationRun(ctx, repository.CalibrationRunInput{Code: "STATE-B", Method: "daily-chip_lot", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteCalibrationRun(ctx, case_recordBatchID, 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("case_recordBatch err=%v", err)
	}
	calibration_operator := insertCalibrationOperator(t, ctx, pool, "chip_lot_calibration_operator")
	svc := service.New(repo)
	now := time.Now().UTC()
	case_record, err := svc.CreateTestProgram(ctx, service.RequestMeta{RequestID: "assignment"}, service.CreateTestProgramRequest{
		Code: "ASSIGN-STATE", Name: "Assignment", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: calibration_operator,
		ChipLots: []repository.ChipLotInput{{Code: "A-1", TestbedSlot: "A", RequiredCycles: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	assignment := repository.NewAssignment(case_record.TestProgram.ID, case_record.ChipLotIDs[0], calibration_operator, now, now.Add(time.Hour))
	if err := repo.CreateAssignment(ctx, assignment); err != nil {
		t.Fatal(err)
	}
	if err := repo.AdvanceAssignment(ctx, assignment.ID, "completed", 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("assignment err=%v", err)
	}
}

func TestMeasurementJobRejectsChipLotFromAnotherTestProgram(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	calibration_operator := insertCalibrationOperator(t, ctx, pool, "chip_lot_calibration_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreateTestProgramResponse {
		case_record, err := svc.CreateTestProgram(ctx, service.RequestMeta{RequestID: code}, service.CreateTestProgramRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: calibration_operator,
			ChipLots: []repository.ChipLotInput{{Code: code + "-CHIP_LOT", TestbedSlot: "A", RequiredCycles: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return case_record
	}
	first := create("CHIP_LOT-PLAN-A")
	second := create("CHIP_LOT-PLAN-B")
	_, err := svc.CreateMeasurementJob(ctx, service.RequestMeta{RequestID: "mismatch"}, repository.MeasurementJobInput{
		CaseID: first.TestProgram.ID, ChipLotID: second.ChipLotIDs[0], TaskCode: "MISMATCH-01", ExpiresAt: now.Add(time.Hour),
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM measurement_jobs WHERE task_code='MISMATCH-01'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("mismatched task persisted: %d", count)
	}
}

func TestExpiredMeasurementJobReconciliationWritesAudit(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	calibration_operator := insertCalibrationOperator(t, ctx, pool, "chip_lot_calibration_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	case_record, err := svc.CreateTestProgram(ctx, service.RequestMeta{RequestID: "expiry-case_record"}, service.CreateTestProgramRequest{
		Code: "EXPIRY-PLAN", Name: "Expiry", Timezone: "UTC", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: calibration_operator,
		ChipLots: []repository.ChipLotInput{{Code: "EXPIRY-CHIP_LOT", TestbedSlot: "A", RequiredCycles: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var taskID string
	if err := pool.QueryRow(ctx, `INSERT INTO measurement_jobs(id,case_id,chip_lot_id,task_code,status,expires_at,version) VALUES (gen_random_uuid(),$1,$2,'EXPIRED-01','queued',$3,1) RETURNING id`, case_record.TestProgram.ID, case_record.ChipLotIDs[0], now.Add(-time.Minute)).Scan(&taskID); err != nil {
		t.Fatal(err)
	}
	result, err := svc.MarkExpiredMeasurementJobs(ctx, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if result.Marked != 1 || result.Failed != 0 {
		t.Fatalf("result=%+v", result)
	}
	var status string
	var audits int
	if err := pool.QueryRow(ctx, `SELECT status FROM measurement_jobs WHERE id=$1`, taskID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1 AND action='expire'`, taskID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.MeasurementJobRejected) || audits != 1 {
		t.Fatalf("status=%s audits=%d", status, audits)
	}
}
