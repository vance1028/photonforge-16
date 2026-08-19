package integration

import (
	"fmt"
	"testing"
	"time"

	"photonforge-calibration/internal/repository"
	"photonforge-calibration/internal/service"
)

func TestExpiredMeasurementJobCalibrationRunRollsBackOnAuditFailure(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	calibration_operator := insertCalibrationOperator(t, ctx, pool, "chip_lot_calibration_operator")
	now := time.Now().UTC()
	svc := service.New(repository.NewPostgres(pool))
	case_record, err := svc.CreateTestProgram(ctx, service.RequestMeta{RequestID: "expiry"}, service.CreateTestProgramRequest{Code: "ATOMIC-EXPIRY", Name: "Expiry", Timezone: "UTC", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: calibration_operator, ChipLots: []repository.ChipLotInput{{Code: "ATOMIC-SITE", TestbedSlot: "A", RequiredCycles: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	var rejectedID string
	if err := pool.QueryRow(ctx, `INSERT INTO measurement_jobs(id,case_id,chip_lot_id,task_code,status,expires_at) VALUES (gen_random_uuid(),$1,$2,'ATOMIC-1','queued',$3) RETURNING id`, case_record.TestProgram.ID, case_record.ChipLotIDs[0], now.Add(-time.Hour)).Scan(&rejectedID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO measurement_jobs(id,case_id,chip_lot_id,task_code,status,expires_at) VALUES (gen_random_uuid(),$1,$2,'ATOMIC-2','queued',$3)`, case_record.TestProgram.ID, case_record.ChipLotIDs[0], now.Add(-30*time.Minute)); err != nil {
		t.Fatal(err)
	}
	triggerSQL := fmt.Sprintf(`CREATE OR REPLACE FUNCTION reject_second_expiry_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.object_id <> %s::uuid THEN RAISE EXCEPTION 'audit rejected'; END IF; RETURN NEW; END $$; CREATE TRIGGER reject_expiry_audit BEFORE INSERT ON audit_events FOR EACH ROW WHEN (NEW.action='expire') EXECUTE FUNCTION reject_second_expiry_audit()`, quoteLiteral(rejectedID))
	if _, err := pool.Exec(ctx, triggerSQL); err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(ctx, `DROP TRIGGER IF EXISTS reject_expiry_audit ON audit_events; DROP FUNCTION IF EXISTS reject_second_expiry_audit()`)
	if _, err := svc.MarkExpiredMeasurementJobs(ctx, now, 10); err == nil {
		t.Fatal("reconciliation unexpectedly succeeded")
	}
	var changed int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM measurement_jobs WHERE case_id=$1 AND status='rejected'`, case_record.TestProgram.ID).Scan(&changed); err != nil {
		t.Fatal(err)
	}
	if changed != 0 {
		t.Fatalf("partially updated measurement_jobs=%d", changed)
	}
}

func quoteLiteral(value string) string {
	return "'" + value + "'"
}
