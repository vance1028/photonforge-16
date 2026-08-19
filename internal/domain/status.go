package domain

import (
	"fmt"
	"time"
)

type TestProgramStatus string

const (
	TestProgramDraft     TestProgramStatus = "draft"
	TestProgramScheduled TestProgramStatus = "scheduled"
	TestProgramActive    TestProgramStatus = "active"
	TestProgramClosed    TestProgramStatus = "closed"
)

func (s TestProgramStatus) CanMoveTo(next TestProgramStatus) bool {
	switch s {
	case TestProgramDraft:
		return next == TestProgramScheduled
	case TestProgramScheduled:
		return next == TestProgramActive || next == TestProgramClosed
	case TestProgramActive:
		return next == TestProgramClosed
	default:
		return false
	}
}

type MeasurementJobStatus string

const (
	MeasurementJobQueued               MeasurementJobStatus = "queued"
	MeasurementJobCompleted            MeasurementJobStatus = "completed"
	MeasurementJobProbeTransferPending MeasurementJobStatus = "probe_transfer_pending"
	MeasurementJobAccepted             MeasurementJobStatus = "accepted"
	MeasurementJobInProgress           MeasurementJobStatus = "in_progress"
	MeasurementJobVerified             MeasurementJobStatus = "verified"
	MeasurementJobRejected             MeasurementJobStatus = "rejected"
	MeasurementJobArchived             MeasurementJobStatus = "archived"
)

func (s MeasurementJobStatus) CanMoveTo(next MeasurementJobStatus) bool {
	switch s {
	case MeasurementJobQueued:
		return next == MeasurementJobCompleted
	case MeasurementJobCompleted:
		return next == MeasurementJobProbeTransferPending
	case MeasurementJobProbeTransferPending:
		return next == MeasurementJobAccepted
	case MeasurementJobAccepted:
		return next == MeasurementJobInProgress
	case MeasurementJobInProgress:
		return next == MeasurementJobVerified || next == MeasurementJobRejected
	case MeasurementJobRejected:
		return next == MeasurementJobArchived
	case MeasurementJobVerified:
		return next == MeasurementJobArchived
	default:
		return false
	}
}

type TestProgram struct {
	ID        string            `json:"id"`
	Code      string            `json:"code"`
	Name      string            `json:"name"`
	Status    TestProgramStatus `json:"status"`
	Timezone  string            `json:"timezone"`
	StartsAt  time.Time         `json:"starts_at"`
	EndsAt    time.Time         `json:"ends_at"`
	Version   int64             `json:"version"`
	CreatedBy string            `json:"created_by"`
}

func (p TestProgram) ValidateWindow(now time.Time) error {
	if p.EndsAt.Before(p.StartsAt) || p.EndsAt.Equal(p.StartsAt) {
		return fmt.Errorf("case_record end must be after start: %w", ErrConflict)
	}
	if p.Timezone == "" {
		return fmt.Errorf("timezone is required: %w", ErrConflict)
	}
	if now.After(p.EndsAt) && p.Status != TestProgramClosed {
		return fmt.Errorf("case_record window has elapsed: %w", ErrExpired)
	}
	return nil
}

type MeasurementJob struct {
	ID          string               `json:"id"`
	CaseID      string               `json:"case_id"`
	ChipLotID   string               `json:"chip_lot_id"`
	TaskCode    string               `json:"task_code"`
	Status      MeasurementJobStatus `json:"status"`
	CompletedAt *time.Time           `json:"completed_at,omitempty"`
	AcceptedAt  *time.Time           `json:"accepted_at,omitempty"`
	ExpiresAt   time.Time            `json:"expires_at"`
	Version     int64                `json:"version"`
}

func EligibleForExecution(status MeasurementJobStatus, expiresAt, now time.Time) bool {
	if status != MeasurementJobAccepted {
		return false
	}
	if expiresAt.Before(now) {
		return false
	}
	return true
}

func (s MeasurementJob) Move(next MeasurementJobStatus, now time.Time) (MeasurementJob, error) {
	if !s.Status.CanMoveTo(next) {
		return MeasurementJob{}, fmt.Errorf("%s -> %s: %w", s.Status, next, ErrInvalidTransition)
	}
	if now.After(s.ExpiresAt) && next != MeasurementJobArchived {
		return MeasurementJob{}, fmt.Errorf("task %s expired: %w", s.TaskCode, ErrExpired)
	}
	s.Status = next
	s.Version++
	if next == MeasurementJobCompleted {
		s.CompletedAt = &now
	}
	if next == MeasurementJobAccepted {
		s.AcceptedAt = &now
	}
	return s, nil
}

type CalibrationRunStatus string

const (
	CalibrationRunQueued    CalibrationRunStatus = "queued"
	CalibrationRunRunning   CalibrationRunStatus = "running"
	CalibrationRunCompleted CalibrationRunStatus = "completed"
	CalibrationRunCancelled CalibrationRunStatus = "cancelled"
)

func (s CalibrationRunStatus) CanMoveTo(next CalibrationRunStatus) bool {
	switch s {
	case CalibrationRunQueued:
		return next == CalibrationRunRunning || next == CalibrationRunCancelled
	case CalibrationRunRunning:
		return next == CalibrationRunCompleted || next == CalibrationRunCancelled
	default:
		return false
	}
}

type OpticalReadingStatus string

const (
	OpticalReadingPending  OpticalReadingStatus = "pending"
	OpticalReadingVerified OpticalReadingStatus = "verified"
	OpticalReadingRejected OpticalReadingStatus = "rejected"
)

func (r OpticalReadingStatus) Outcome(riskScore, alertThreshold float64) OpticalReadingStatus {
	if riskScore > alertThreshold {
		return OpticalReadingRejected
	}
	return OpticalReadingVerified
}
