package repository

import (
	"context"
	"time"

	"photonforge-calibration/internal/domain"
)

type Page struct {
	Items  []domain.MeasurementJob `json:"items"`
	Total  int                     `json:"total"`
	Offset int                     `json:"offset"`
	Limit  int                     `json:"limit"`
}

type ChipLotInput struct {
	CaseID         string `json:"case_id"`
	Code           string `json:"code"`
	TestbedSlot    string `json:"testbed_slot"`
	RequiredCycles int    `json:"required_cycles"`
}

type MeasurementJobInput struct {
	CaseID    string    `json:"case_id"`
	ChipLotID string    `json:"chip_lot_id"`
	TaskCode  string    `json:"task_code"`
	ExpiresAt time.Time `json:"expires_at"`
}

type ProbeTransferInput struct {
	MeasurementJobID string
	From             *string
	To               string
	Location         string
	RecordedAt       time.Time
	Note             string
}

type CalibrationRunInput struct {
	Code     string `json:"code"`
	Method   string `json:"method"`
	Capacity int    `json:"capacity"`
}

type OpticalReadingInput struct {
	MeasurementJobID string    `json:"measurement_job_id"`
	CalibrationRunID string    `json:"calibration_run_id"`
	RecorderID       string    `json:"recorded_by"`
	RiskScore        float64   `json:"risk_score"`
	Scale            string    `json:"scale"`
	AlertThreshold   float64   `json:"alert_threshold"`
	ObservedAt       time.Time `json:"observed_at"`
}

type DriftAlertInput struct {
	MeasurementJobID string    `json:"measurement_job_id"`
	Kind             string    `json:"kind"`
	Reason           string    `json:"reason"`
	DueAt            time.Time `json:"due_at"`
}

type AuditInput struct {
	RequestID             string
	CalibrationOperatorID *string
	ObjectType            string
	ObjectID              string
	Action                string
	Outcome               string
	Detail                []byte
}

type Repository interface {
	InTx(context.Context, func(Repository) error) error
	CreateTestProgram(context.Context, *domain.TestProgram) error
	GetTestProgram(context.Context, string) (domain.TestProgram, error)
	AdvanceTestProgram(context.Context, string, domain.TestProgramStatus, int64) error
	CreateChipLot(context.Context, ChipLotInput) (string, error)
	CreateMeasurementJob(context.Context, MeasurementJobInput) (domain.MeasurementJob, error)
	GetMeasurementJob(context.Context, string) (domain.MeasurementJob, error)
	MoveMeasurementJob(context.Context, string, domain.MeasurementJobStatus, int64, time.Time) error
	RecordProbeTransfer(context.Context, ProbeTransferInput) error
	CreateCalibrationRun(context.Context, CalibrationRunInput) (string, error)
	AttachMeasurementJobs(context.Context, string, []string) error
	CreateOpticalReading(context.Context, OpticalReadingInput) (string, error)
	ReviewOpticalReadingRecord(context.Context, string, bool, int64, time.Time) error
	CreateDriftAlert(context.Context, DriftAlertInput) (string, error)
	ListMeasurementJobs(context.Context, int, int, string, domain.MeasurementJobStatus) (Page, error)
	DueDriftAlerts(context.Context, time.Time, int) ([]DriftAlertInput, error)
	WriteAudit(context.Context, AuditInput) error
	Close() error
}
