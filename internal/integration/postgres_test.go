package integration

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"photonforge-calibration/internal/db"
	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
	"photonforge-calibration/internal/service"
)

func openDatabase(t *testing.T) (*db.Pool, context.Context) {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL integration tests")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE TABLE audit_events, drift_alerts, optical_readings, calibration_run_items, calibration_runs, probe_transfer_events, measurement_jobs, chip_lots, test_programs, calibration_operators, idempotency_keys CASCADE`); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	return pool, ctx
}

func insertCalibrationOperator(t *testing.T, ctx context.Context, pool *db.Pool, role string) string {
	t.Helper()
	id := uuid.NewString()
	if _, err := pool.Exec(ctx, `INSERT INTO calibration_operators(id,name,role) VALUES ($1,$2,$3)`, id, "Test CalibrationOperator", role); err != nil {
		t.Fatal(err)
	}
	return id
}

func createWorkflow(t *testing.T, ctx context.Context, svc *service.Service, calibration_operator string) (service.CreateTestProgramResponse, domain.MeasurementJob) {
	t.Helper()
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	svc.WithClock(func() time.Time { return now })
	case_record, err := svc.CreateTestProgram(ctx, service.RequestMeta{RequestID: "req-create"}, service.CreateTestProgramRequest{
		Code: "PLAN-001", Name: "North river survey", Timezone: "Asia/Shanghai", StartsAt: now, EndsAt: now.Add(24 * time.Hour), CreatedBy: calibration_operator,
		ChipLots: []repository.ChipLotInput{{Code: "N-01", TestbedSlot: "A-101", RequiredCycles: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.ScheduleTestProgram(ctx, service.RequestMeta{RequestID: "req-schedule"}, case_record.TestProgram.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.ActivateTestProgram(ctx, service.RequestMeta{RequestID: "req-collect"}, case_record.TestProgram.ID, 2); err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateMeasurementJob(ctx, service.RequestMeta{RequestID: "req-task"}, repository.MeasurementJobInput{CaseID: case_record.TestProgram.ID, ChipLotID: case_record.ChipLotIDs[0], TaskCode: "S-001", ExpiresAt: now.Add(12 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteMeasurementJob(ctx, service.RequestMeta{RequestID: "req-collect-task"}, task.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.ProbeTransferMeasurementJob(ctx, service.RequestMeta{RequestID: "req-probe_transfer"}, repository.ProbeTransferInput{MeasurementJobID: task.ID, To: calibration_operator, Location: "A-101", RecordedAt: now}, 2); err != nil {
		t.Fatal(err)
	}
	if err := svc.AcceptMeasurementJob(ctx, service.RequestMeta{RequestID: "req-receive"}, repository.ProbeTransferInput{MeasurementJobID: task.ID, To: calibration_operator, Location: "ChipLot bay", RecordedAt: now}, 3); err != nil {
		t.Fatal(err)
	}
	page, err := svc.ListMeasurementJobs(ctx, 0, 10, case_record.TestProgram.ID, domain.MeasurementJobAccepted)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("task listing = %+v, %v", page, err)
	}
	return case_record, page.Items[0]
}

func TestMeasurementJobWorkflowPersistsAcrossOperations(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	calibration_operator := insertCalibrationOperator(t, ctx, pool, "chip_lot_calibration_operator")
	svc := service.New(repository.NewPostgres(pool))
	case_record, task := createWorkflow(t, ctx, svc, calibration_operator)
	if case_record.TestProgram.Status != domain.TestProgramDraft {
		t.Fatalf("created case_record status = %s", case_record.TestProgram.Status)
	}
	if task.Status != domain.MeasurementJobAccepted {
		t.Fatalf("task status = %s", task.Status)
	}
	if task.Version != 4 {
		t.Fatalf("task version = %d", task.Version)
	}
	var auditCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1`, task.ID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 4 {
		t.Fatalf("audit count = %d, want 4", auditCount)
	}
}

func TestTestProgramCreationRollsBackWhenASecondChipLotViolatesConstraint(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	calibration_operator := insertCalibrationOperator(t, ctx, pool, "safety_supervisor")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	_, err := svc.CreateTestProgram(ctx, service.RequestMeta{RequestID: "req-rollback"}, service.CreateTestProgramRequest{
		Code: "PLAN-ROLLBACK", Name: "Rollback test", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: calibration_operator,
		ChipLots: []repository.ChipLotInput{{Code: "GOOD", TestbedSlot: "A", RequiredCycles: 1}, {Code: "BAD", TestbedSlot: "B", RequiredCycles: 0}},
	})
	if err == nil {
		t.Fatal("invalid second chip_lot was accepted")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM test_programs WHERE code='PLAN-ROLLBACK'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("case_record survived rollback: %d", count)
	}
}

func TestConcurrentMeasurementJobTransitionAllowsOnlyOneVersionWinner(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	calibration_operator := insertCalibrationOperator(t, ctx, pool, "chip_lot_calibration_operator")
	svc := service.New(repository.NewPostgres(pool))
	repo := repository.NewPostgres(pool)
	case_record, task := createWorkflow(t, ctx, svc, calibration_operator)
	_ = case_record
	// The workflow leaves the task at received/version 4. Two workers race to start testing.
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- repo.MoveMeasurementJob(ctx, task.ID, domain.MeasurementJobInProgress, 4, time.Now().UTC())
		}()
	}
	wg.Wait()
	close(results)
	var success, conflict int
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, domain.ErrConflict) {
			conflict++
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("success=%d conflict=%d", success, conflict)
	}
}

func TestMigrationAndStateSurviveDatabaseReopen(t *testing.T) {
	pool, ctx := openDatabase(t)
	calibration_operator := insertCalibrationOperator(t, ctx, pool, "chip_lot_calibration_operator")
	svc := service.New(repository.NewPostgres(pool))
	_, task := createWorkflow(t, ctx, svc, calibration_operator)
	pool.Close()
	url := os.Getenv("DATABASE_URL")
	reopened, err := db.Open(ctx, url, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	loaded, err := repository.NewPostgres(reopened).GetMeasurementJob(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.TaskCode != "S-001" || loaded.Status != domain.MeasurementJobAccepted {
		t.Fatalf("reopened task = %+v", loaded)
	}
}
