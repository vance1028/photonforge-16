package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"photonforge-calibration/internal/db"
	"photonforge-calibration/internal/domain"
)

type Postgres struct {
	pool *db.Pool
}

func NewPostgres(pool *db.Pool) *Postgres { return &Postgres{pool: pool} }

func (p *Postgres) InTx(ctx context.Context, fn func(Repository) error) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	if err := fn(&transaction{tx: tx}); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func (p *Postgres) Close() error { p.pool.Close(); return nil }

func (p *Postgres) CreateTestProgram(ctx context.Context, case_record *domain.TestProgram) error {
	return createTestProgram(ctx, p.pool, case_record)
}

func (p *Postgres) GetTestProgram(ctx context.Context, id string) (domain.TestProgram, error) {
	return getTestProgram(ctx, p.pool, id)
}

func (p *Postgres) AdvanceTestProgram(ctx context.Context, id string, status domain.TestProgramStatus, version int64) error {
	return advanceTestProgram(ctx, p.pool, id, status, version)
}

func (p *Postgres) CreateChipLot(ctx context.Context, in ChipLotInput) (string, error) {
	return createChipLot(ctx, p.pool, in)
}
func (p *Postgres) CreateMeasurementJob(ctx context.Context, in MeasurementJobInput) (domain.MeasurementJob, error) {
	return createMeasurementJob(ctx, p.pool, in)
}
func (p *Postgres) GetMeasurementJob(ctx context.Context, id string) (domain.MeasurementJob, error) {
	return getMeasurementJob(ctx, p.pool, id)
}
func (p *Postgres) MoveMeasurementJob(ctx context.Context, id string, status domain.MeasurementJobStatus, version int64, now time.Time) error {
	return moveMeasurementJob(ctx, p.pool, id, status, version, now)
}
func (p *Postgres) RecordProbeTransfer(ctx context.Context, in ProbeTransferInput) error {
	return recordProbeTransfer(ctx, p.pool, in)
}
func (p *Postgres) CreateCalibrationRun(ctx context.Context, in CalibrationRunInput) (string, error) {
	return createCalibrationRun(ctx, p.pool, in)
}
func (p *Postgres) AttachMeasurementJobs(ctx context.Context, case_recordBatchID string, taskIDs []string) error {
	return attachMeasurementJobs(ctx, p.pool, case_recordBatchID, taskIDs)
}
func (p *Postgres) CreateOpticalReading(ctx context.Context, in OpticalReadingInput) (string, error) {
	return createOpticalReading(ctx, p.pool, in)
}
func (p *Postgres) ReviewOpticalReadingRecord(ctx context.Context, id string, accepted bool, version int64, now time.Time) error {
	return reviewOpticalReadingRecord(ctx, p.pool, id, accepted, version, now)
}
func (p *Postgres) CreateDriftAlert(ctx context.Context, in DriftAlertInput) (string, error) {
	return createDriftAlert(ctx, p.pool, in)
}
func (p *Postgres) ListMeasurementJobs(ctx context.Context, offset, limit int, case_recordID string, status domain.MeasurementJobStatus) (Page, error) {
	return listMeasurementJobs(ctx, p.pool, offset, limit, case_recordID, status)
}
func (p *Postgres) DueDriftAlerts(ctx context.Context, before time.Time, limit int) ([]DriftAlertInput, error) {
	return dueDriftAlerts(ctx, p.pool, before, limit)
}
func (p *Postgres) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, p.pool, in)
}

type transaction struct{ tx pgx.Tx }

func (t *transaction) InTx(_ context.Context, _ func(Repository) error) error {
	return errors.New("nested transaction")
}
func (t *transaction) Close() error { return nil }
func (t *transaction) CreateTestProgram(ctx context.Context, p *domain.TestProgram) error {
	return createTestProgram(ctx, t.tx, p)
}
func (t *transaction) GetTestProgram(ctx context.Context, id string) (domain.TestProgram, error) {
	return getTestProgram(ctx, t.tx, id)
}
func (t *transaction) AdvanceTestProgram(ctx context.Context, id string, s domain.TestProgramStatus, v int64) error {
	return advanceTestProgram(ctx, t.tx, id, s, v)
}
func (t *transaction) CreateChipLot(ctx context.Context, in ChipLotInput) (string, error) {
	return createChipLot(ctx, t.tx, in)
}
func (t *transaction) CreateMeasurementJob(ctx context.Context, in MeasurementJobInput) (domain.MeasurementJob, error) {
	return createMeasurementJob(ctx, t.tx, in)
}
func (t *transaction) GetMeasurementJob(ctx context.Context, id string) (domain.MeasurementJob, error) {
	return getMeasurementJob(ctx, t.tx, id)
}
func (t *transaction) MoveMeasurementJob(ctx context.Context, id string, s domain.MeasurementJobStatus, v int64, now time.Time) error {
	return moveMeasurementJob(ctx, t.tx, id, s, v, now)
}
func (t *transaction) RecordProbeTransfer(ctx context.Context, in ProbeTransferInput) error {
	return recordProbeTransfer(ctx, t.tx, in)
}
func (t *transaction) CreateCalibrationRun(ctx context.Context, in CalibrationRunInput) (string, error) {
	return createCalibrationRun(ctx, t.tx, in)
}
func (t *transaction) AttachMeasurementJobs(ctx context.Context, id string, ids []string) error {
	return attachMeasurementJobs(ctx, t.tx, id, ids)
}
func (t *transaction) CreateOpticalReading(ctx context.Context, in OpticalReadingInput) (string, error) {
	return createOpticalReading(ctx, t.tx, in)
}
func (t *transaction) ReviewOpticalReadingRecord(ctx context.Context, id string, accepted bool, v int64, now time.Time) error {
	return reviewOpticalReadingRecord(ctx, t.tx, id, accepted, v, now)
}
func (t *transaction) CreateDriftAlert(ctx context.Context, in DriftAlertInput) (string, error) {
	return createDriftAlert(ctx, t.tx, in)
}
func (t *transaction) ListMeasurementJobs(ctx context.Context, offset, limit int, case_recordID string, status domain.MeasurementJobStatus) (Page, error) {
	return listMeasurementJobs(ctx, t.tx, offset, limit, case_recordID, status)
}
func (t *transaction) DueDriftAlerts(ctx context.Context, before time.Time, limit int) ([]DriftAlertInput, error) {
	return dueDriftAlerts(ctx, t.tx, before, limit)
}
func (t *transaction) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, t.tx, in)
}

type sqler interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func createTestProgram(ctx context.Context, q sqler, case_record *domain.TestProgram) error {
	_, err := q.Exec(ctx, `INSERT INTO test_programs(id,code,name,status,timezone,starts_at,ends_at,version,created_by) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, case_record.ID, case_record.Code, case_record.Name, case_record.Status, case_record.Timezone, case_record.StartsAt, case_record.EndsAt, case_record.Version, case_record.CreatedBy)
	return wrapWrite(err)
}

func getTestProgram(ctx context.Context, q sqler, id string) (domain.TestProgram, error) {
	var p domain.TestProgram
	err := q.QueryRow(ctx, `SELECT id,code,name,status,timezone,starts_at,ends_at,version,created_by FROM test_programs WHERE id=$1`, id).Scan(&p.ID, &p.Code, &p.Name, &p.Status, &p.Timezone, &p.StartsAt, &p.EndsAt, &p.Version, &p.CreatedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.TestProgram{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.TestProgram{}, fmt.Errorf("get case_record: %w", err)
	}
	return p, nil
}

func advanceTestProgram(ctx context.Context, q sqler, id string, status domain.TestProgramStatus, version int64) error {
	result, err := q.Exec(ctx, `UPDATE test_programs SET status=$1,version=version+1 WHERE id=$2 AND version=$3`, status, id, version)
	if err != nil {
		return fmt.Errorf("advance case_record: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createChipLot(ctx context.Context, q sqler, in ChipLotInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO chip_lots(id,case_id,code,testbed_slot,required_cycles) VALUES ($1,$2,$3,$4,$5)`, id, in.CaseID, in.Code, in.TestbedSlot, in.RequiredCycles)
	return wrapID(err, id)
}

func createMeasurementJob(ctx context.Context, q sqler, in MeasurementJobInput) (domain.MeasurementJob, error) {
	s := domain.MeasurementJob{ID: uuid.NewString(), CaseID: in.CaseID, ChipLotID: in.ChipLotID, TaskCode: in.TaskCode, Status: domain.MeasurementJobQueued, ExpiresAt: in.ExpiresAt, Version: 1}
	_, err := q.Exec(ctx, `INSERT INTO measurement_jobs(id,case_id,chip_lot_id,task_code,status,expires_at,version) VALUES ($1,$2,$3,$4,$5,$6,$7)`, s.ID, s.CaseID, s.ChipLotID, s.TaskCode, s.Status, s.ExpiresAt, s.Version)
	return wrapMeasurementJob(err, s)
}

func getMeasurementJob(ctx context.Context, q sqler, id string) (domain.MeasurementJob, error) {
	var s domain.MeasurementJob
	err := q.QueryRow(ctx, `SELECT id,case_id,chip_lot_id,task_code,status,completed_at,accepted_at,expires_at,version FROM measurement_jobs WHERE id=$1`, id).Scan(&s.ID, &s.CaseID, &s.ChipLotID, &s.TaskCode, &s.Status, &s.CompletedAt, &s.AcceptedAt, &s.ExpiresAt, &s.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.MeasurementJob{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.MeasurementJob{}, fmt.Errorf("get task: %w", err)
	}
	return s, nil
}

func moveMeasurementJob(ctx context.Context, q sqler, id string, status domain.MeasurementJobStatus, version int64, now time.Time) error {
	if status == domain.MeasurementJobCompleted {
		result, err := q.Exec(ctx, `WITH eligible_chip_lot AS (
			SELECT id FROM chip_lots WHERE id=(SELECT chip_lot_id FROM measurement_jobs WHERE id=$3) AND completed_cycles < required_cycles FOR UPDATE
		), updated AS (
			UPDATE measurement_jobs SET status=$1,version=version+1,completed_at=$2 WHERE id=$3 AND version=$4 AND EXISTS (SELECT 1 FROM eligible_chip_lot) RETURNING chip_lot_id
		)
		UPDATE chip_lots SET completed_cycles=completed_cycles+1 WHERE id IN (SELECT chip_lot_id FROM updated)`, status, now, id, version)
		if err != nil {
			return fmt.Errorf("complete task: %w", err)
		}
		if result.RowsAffected() != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	result, err := q.Exec(ctx, `UPDATE measurement_jobs SET status=$1,version=version+1,completed_at=CASE WHEN $1='completed' THEN $2 ELSE completed_at END,accepted_at=CASE WHEN $1='accepted' THEN $2 ELSE accepted_at END WHERE id=$3 AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("move task: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func recordProbeTransfer(ctx context.Context, q sqler, in ProbeTransferInput) error {
	_, err := q.Exec(ctx, `INSERT INTO probe_transfer_events(id,measurement_job_id,from_operator,to_operator,location,recorded_at,note) VALUES ($1,$2,$3,$4,$5,$6,$7)`, uuid.NewString(), in.MeasurementJobID, in.From, in.To, in.Location, in.RecordedAt, in.Note)
	return wrapWrite(err)
}

func createCalibrationRun(ctx context.Context, q sqler, in CalibrationRunInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO calibration_runs(id,code,status,method,capacity) VALUES ($1,$2,'queued',$3,$4)`, id, in.Code, in.Method, in.Capacity)
	return wrapID(err, id)
}

func attachMeasurementJobs(ctx context.Context, q sqler, case_recordBatchID string, taskIDs []string) error {
	for _, taskID := range taskIDs {
		if _, err := q.Exec(ctx, `INSERT INTO calibration_run_items(calibration_run_id,measurement_job_id) VALUES ($1,$2)`, case_recordBatchID, taskID); err != nil {
			return wrapWrite(err)
		}
		result, err := q.Exec(ctx, `UPDATE measurement_jobs SET status='in_progress',version=version+1 WHERE id=$1 AND status='accepted' AND expires_at >= now()`, taskID)
		if err != nil {
			return wrapWrite(err)
		}
		if result.RowsAffected() != 1 {
			return fmt.Errorf("task %s is not eligible for chip_lot-round execution: %w", taskID, domain.ErrInvalidTransition)
		}
	}
	return nil
}

func createOpticalReading(ctx context.Context, q sqler, in OpticalReadingInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO optical_readings(id,measurement_job_id,calibration_run_id,recorded_by,status,risk_score,scale,alert_threshold,observed_at) VALUES ($1,$2,$3,$4,'pending',$5,$6,$7,$8)`, id, in.MeasurementJobID, in.CalibrationRunID, in.RecorderID, in.RiskScore, in.Scale, in.AlertThreshold, in.ObservedAt)
	return wrapID(err, id)
}

func reviewOpticalReadingRecord(ctx context.Context, q sqler, id string, accepted bool, version int64, now time.Time) error {
	status := domain.OpticalReadingVerified
	if !accepted {
		status = domain.OpticalReadingRejected
	}
	result, err := q.Exec(ctx, `UPDATE optical_readings SET status=$1,reviewed_at=$2,version=version+1 WHERE id=$3 AND status='pending' AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("review gas_reading: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createDriftAlert(ctx context.Context, q sqler, in DriftAlertInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO drift_alerts(id,measurement_job_id,kind,status,reason,due_at) VALUES ($1,$2,$3,'open',$4,$5)`, id, in.MeasurementJobID, in.Kind, in.Reason, in.DueAt)
	return wrapID(err, id)
}

func listMeasurementJobs(ctx context.Context, q sqler, offset, limit int, case_recordID string, status domain.MeasurementJobStatus) (Page, error) {
	page := Page{Offset: offset, Limit: limit, Items: make([]domain.MeasurementJob, 0)}
	args := []any{limit, offset}
	where := "WHERE TRUE"
	if case_recordID != "" {
		args = append(args, case_recordID)
		where += fmt.Sprintf(" AND case_id=$%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
	}
	query := fmt.Sprintf(`SELECT id,case_id,chip_lot_id,task_code,status,completed_at,accepted_at,expires_at,version FROM measurement_jobs %s ORDER BY created_at DESC LIMIT $1 OFFSET $2`, where)
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return Page{}, fmt.Errorf("list measurement_jobs: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var s domain.MeasurementJob
		if err := rows.Scan(&s.ID, &s.CaseID, &s.ChipLotID, &s.TaskCode, &s.Status, &s.CompletedAt, &s.AcceptedAt, &s.ExpiresAt, &s.Version); err != nil {
			return Page{}, fmt.Errorf("scan task: %w", err)
		}
		page.Items = append(page.Items, s)
	}
	if err := rows.Err(); err != nil {
		return Page{}, fmt.Errorf("list task rows: %w", err)
	}
	countWhere := "WHERE TRUE"
	countArgs := make([]any, 0, len(args)-2)
	if case_recordID != "" {
		countArgs = append(countArgs, case_recordID)
		countWhere += fmt.Sprintf(" AND case_id=$%d", len(countArgs))
	}
	if status != "" {
		countArgs = append(countArgs, status)
		countWhere += fmt.Sprintf(" AND status=$%d", len(countArgs))
	}
	countQuery := fmt.Sprintf("SELECT count(*) FROM measurement_jobs %s", countWhere)
	if err := q.QueryRow(ctx, countQuery, countArgs...).Scan(&page.Total); err != nil {
		return Page{}, fmt.Errorf("count measurement_jobs: %w", err)
	}
	return page, nil
}

func dueDriftAlerts(ctx context.Context, q sqler, before time.Time, limit int) ([]DriftAlertInput, error) {
	rows, err := q.Query(ctx, `SELECT measurement_job_id,kind,reason,due_at FROM drift_alerts WHERE status IN ('open','in_progress') AND due_at <= $1 ORDER BY due_at LIMIT $2`, before, limit)
	if err != nil {
		return nil, fmt.Errorf("due drift_alerts: %w", err)
	}
	defer rows.Close()
	out := make([]DriftAlertInput, 0)
	for rows.Next() {
		var item DriftAlertInput
		if err := rows.Scan(&item.MeasurementJobID, &item.Kind, &item.Reason, &item.DueAt); err != nil {
			return nil, fmt.Errorf("scan safety_alert: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func writeAudit(ctx context.Context, q sqler, in AuditInput) error {
	detail := in.Detail
	if len(detail) == 0 {
		detail = []byte(`{}`)
	}
	if !json.Valid(detail) {
		return fmt.Errorf("invalid audit detail: %w", domain.ErrConflict)
	}
	_, err := q.Exec(ctx, `INSERT INTO audit_events(id,request_id,calibration_operator_id,object_type,object_id,action,outcome,detail) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, uuid.NewString(), in.RequestID, in.CalibrationOperatorID, in.ObjectType, in.ObjectID, in.Action, in.Outcome, detail)
	return wrapWrite(err)
}

func wrapWrite(err error) error {
	if err == nil {
		return nil
	}
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "22003", "22P02", "23502", "23503", "23505", "23514":
			return fmt.Errorf("repository write: %w: %w", err, domain.ErrConflict)
		}
	}
	return fmt.Errorf("repository write: %w", err)
}
func wrapID(err error, id string) (string, error) {
	if err != nil {
		return "", wrapWrite(err)
	}
	return id, nil
}
func wrapMeasurementJob(err error, s domain.MeasurementJob) (domain.MeasurementJob, error) {
	if err != nil {
		return domain.MeasurementJob{}, wrapWrite(err)
	}
	return s, nil
}
