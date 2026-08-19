package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
)

type Clock func() time.Time

type Service struct {
	repo repository.Repository
	now  Clock
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) WithClock(clock Clock) *Service {
	if clock != nil {
		s.now = clock
	}
	return s
}

type RequestMeta struct {
	RequestID             string
	CalibrationOperatorID *string
}

type CreateTestProgramRequest struct {
	Code      string
	Name      string
	Timezone  string
	StartsAt  time.Time
	EndsAt    time.Time
	CreatedBy string
	ChipLots  []repository.ChipLotInput
}

type CreateTestProgramResponse struct {
	TestProgram domain.TestProgram `json:"case_record"`
	ChipLotIDs  []string           `json:"chip_lot_ids"`
}

func (s *Service) CreateTestProgram(ctx context.Context, meta RequestMeta, in CreateTestProgramRequest) (CreateTestProgramResponse, error) {
	if in.Code == "" || in.Name == "" || in.CreatedBy == "" || len(in.ChipLots) == 0 {
		return CreateTestProgramResponse{}, fmt.Errorf("code, name, creator and chip_lots are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return CreateTestProgramResponse{}, err
	}
	if err := validateCode(in.Name, "case_record name"); err != nil {
		return CreateTestProgramResponse{}, err
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil {
		return CreateTestProgramResponse{}, fmt.Errorf("invalid case_record timezone: %w", domain.ErrConflict)
	}
	seenChipLots := make(map[string]struct{}, len(in.ChipLots))
	for _, chip_lot := range in.ChipLots {
		if err := (domain.ChipLot{Code: chip_lot.Code, TestbedSlot: chip_lot.TestbedSlot, RequiredCycles: chip_lot.RequiredCycles}).Validate(); err != nil {
			return CreateTestProgramResponse{}, err
		}
		if err := domain.ValidateBusinessCode(chip_lot.Code); err != nil {
			return CreateTestProgramResponse{}, err
		}
		if _, exists := seenChipLots[chip_lot.Code]; exists {
			return CreateTestProgramResponse{}, fmt.Errorf("duplicate chip_lot code %s: %w", chip_lot.Code, domain.ErrConflict)
		}
		seenChipLots[chip_lot.Code] = struct{}{}
	}
	case_record := domain.TestProgram{ID: uuid.NewString(), Code: in.Code, Name: in.Name, Status: domain.TestProgramDraft, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, Version: 1, CreatedBy: in.CreatedBy}
	if err := case_record.ValidateWindow(s.now()); err != nil {
		return CreateTestProgramResponse{}, err
	}
	response := CreateTestProgramResponse{TestProgram: case_record, ChipLotIDs: make([]string, 0, len(in.ChipLots))}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.CreateTestProgram(ctx, &case_record); err != nil {
			return err
		}
		for _, chip_lot := range in.ChipLots {
			chip_lot.CaseID = case_record.ID
			id, err := tx.CreateChipLot(ctx, chip_lot)
			if err != nil {
				return err
			}
			response.ChipLotIDs = append(response.ChipLotIDs, id)
		}
		return tx.WriteAudit(ctx, audit(meta, "chip_lot_case_record", case_record.ID, "create", "success", nil))
	})
	if err != nil {
		return CreateTestProgramResponse{}, err
	}
	return response, nil
}

func (s *Service) ScheduleTestProgram(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceTestProgram(ctx, meta, id, domain.TestProgramScheduled, version, "schedule")
}

func (s *Service) ActivateTestProgram(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceTestProgram(ctx, meta, id, domain.TestProgramActive, version, "activate")
}

func (s *Service) CloseTestProgram(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceTestProgram(ctx, meta, id, domain.TestProgramClosed, version, "close")
}

func (s *Service) advanceTestProgram(ctx context.Context, meta RequestMeta, id string, next domain.TestProgramStatus, version int64, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		case_record, err := tx.GetTestProgram(ctx, id)
		if err != nil {
			return err
		}
		if !case_record.Status.CanMoveTo(next) {
			return fmt.Errorf("case_record %s: %w", id, domain.ErrInvalidTransition)
		}
		if err := tx.AdvanceTestProgram(ctx, id, next, version); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "chip_lot_case_record", id, action, "success", nil))
	})
}

func (s *Service) CreateMeasurementJob(ctx context.Context, meta RequestMeta, in repository.MeasurementJobInput) (domain.MeasurementJob, error) {
	request := domain.MeasurementJobRequest{CaseID: in.CaseID, ChipLotID: in.ChipLotID, TaskCode: in.TaskCode, ExpiresAt: in.ExpiresAt}
	if err := request.Validate(s.now()); err != nil {
		return domain.MeasurementJob{}, err
	}
	if err := domain.ValidateBusinessCode(in.TaskCode); err != nil {
		return domain.MeasurementJob{}, err
	}
	var task domain.MeasurementJob
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		placement, ok := tx.(interface {
			ValidateTestProgramChipLot(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("task placement repository unavailable")
		}
		if err := placement.ValidateTestProgramChipLot(ctx, in.CaseID, in.ChipLotID); err != nil {
			return err
		}
		var err error
		task, err = tx.CreateMeasurementJob(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "chip_lot_task", task.ID, "create", "success", nil))
	})
	return task, err
}

func (s *Service) CompleteMeasurementJob(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.moveMeasurementJob(ctx, meta, id, version, domain.MeasurementJobCompleted, "complete")
}

func (s *Service) ProbeTransferMeasurementJob(ctx context.Context, meta RequestMeta, in repository.ProbeTransferInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveMeasurementJob(ctx, in.MeasurementJobID, domain.MeasurementJobProbeTransferPending, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordProbeTransfer(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "chip_lot_task", in.MeasurementJobID, "probe_transfer", "success", nil))
	})
}

func (s *Service) AcceptMeasurementJob(ctx context.Context, meta RequestMeta, in repository.ProbeTransferInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveMeasurementJob(ctx, in.MeasurementJobID, domain.MeasurementJobAccepted, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordProbeTransfer(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "chip_lot_task", in.MeasurementJobID, "accept", "success", nil))
	})
}

func (s *Service) CreateCalibrationRun(ctx context.Context, meta RequestMeta, in repository.CalibrationRunInput, taskIDs []string) (string, error) {
	if len(taskIDs) == 0 || len(taskIDs) > in.Capacity {
		return "", domain.ErrCapacityExceeded
	}
	if err := (domain.CalibrationRun{Code: in.Code, Method: in.Method, Capacity: in.Capacity, MeasurementJobs: taskIDs}).Validate(); err != nil {
		return "", err
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return "", err
	}
	if err := validateIDs(taskIDs); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		var err error
		id, err = tx.CreateCalibrationRun(ctx, in)
		if err != nil {
			return err
		}
		if err := tx.AttachMeasurementJobs(ctx, id, append([]string(nil), taskIDs...)); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "case_record_batch", id, "create", "success", nil))
	})
	return id, err
}

func (s *Service) SubmitOpticalReading(ctx context.Context, meta RequestMeta, in repository.OpticalReadingInput) (string, error) {
	if in.MeasurementJobID == "" || in.CalibrationRunID == "" || in.RecorderID == "" || in.ObservedAt.IsZero() {
		return "", fmt.Errorf("gas_reading identifiers and observed_at are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateOpticalReading(in.RiskScore, in.AlertThreshold, in.Scale); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		target, ok := tx.(interface {
			ValidateOpticalReadingTarget(context.Context, string, string) error
			GetCalibrationOperator(context.Context, string) (domain.CalibrationOperator, error)
		})
		if !ok {
			return fmt.Errorf("gas_reading target repository unavailable")
		}
		if err := target.ValidateOpticalReadingTarget(ctx, in.MeasurementJobID, in.CalibrationRunID); err != nil {
			return err
		}
		recorder, err := target.GetCalibrationOperator(ctx, in.RecorderID)
		if err != nil {
			return err
		}
		if !recorder.CanRecordOpticalReading() {
			return fmt.Errorf("calibration_operator role %s cannot record optical_readings: %w", recorder.Role, domain.ErrConflict)
		}
		id, err = tx.CreateOpticalReading(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "gas_reading", id, "record", "success", nil))
	})
	return id, err
}

func (s *Service) ReviewOpticalReading(ctx context.Context, meta RequestMeta, gas_readingID, taskID string, accepted bool, gas_readingVersion, taskVersion int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		gas_reading, ok := tx.(interface {
			OpticalReadingTaskID(context.Context, string) (string, error)
		})
		if !ok {
			return fmt.Errorf("gas_reading query repository unavailable")
		}
		actualMeasurementJobID, err := gas_reading.OpticalReadingTaskID(ctx, gas_readingID)
		if err != nil {
			return err
		}
		if actualMeasurementJobID != taskID {
			return fmt.Errorf("gas_reading and task do not match: %w", domain.ErrConflict)
		}
		if err := tx.ReviewOpticalReadingRecord(ctx, gas_readingID, accepted, gas_readingVersion, s.now()); err != nil {
			return err
		}
		next := domain.MeasurementJobVerified
		if !accepted {
			next = domain.MeasurementJobRejected
		}
		if err := tx.MoveMeasurementJob(ctx, taskID, next, taskVersion, s.now()); err != nil {
			return err
		}
		if !accepted {
			safety_alertID, err := tx.CreateDriftAlert(ctx, repository.DriftAlertInput{MeasurementJobID: taskID, Kind: "reassess", Reason: "risk score exceeded the alert threshold", DueAt: s.now().Add(72 * time.Hour)})
			if err != nil {
				return err
			}
			if err := tx.WriteAudit(ctx, audit(meta, "safety_alert", safety_alertID, "open", "success", nil)); err != nil {
				return err
			}
		}
		return tx.WriteAudit(ctx, audit(meta, "gas_reading", gas_readingID, "review", "success", nil))
	})
}

func (s *Service) ArchiveMeasurementJob(ctx context.Context, meta RequestMeta, taskID string, version int64) error {
	return s.moveMeasurementJob(ctx, meta, taskID, version, domain.MeasurementJobArchived, "archive")
}

func (s *Service) ListMeasurementJobs(ctx context.Context, offset, limit int, case_recordID string, status domain.MeasurementJobStatus) (repository.Page, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.repo.ListMeasurementJobs(ctx, offset, limit, case_recordID, status)
}

func (s *Service) DueDriftAlerts(ctx context.Context, before time.Time, limit int) ([]repository.DriftAlertInput, error) {
	return s.repo.DueDriftAlerts(ctx, before, limit)
}

func (s *Service) moveMeasurementJob(ctx context.Context, meta RequestMeta, id string, version int64, next domain.MeasurementJobStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		task, err := tx.GetMeasurementJob(ctx, id)
		if err != nil {
			return err
		}
		if next == domain.MeasurementJobCompleted {
			case_record, err := tx.GetTestProgram(ctx, task.CaseID)
			if err != nil {
				return err
			}
			if !case_record.CanExecuteAt(s.now()) {
				return fmt.Errorf("case_record is not active for task execution: %w", domain.ErrInvalidTransition)
			}
		}
		updated, err := task.Move(next, s.now())
		if err != nil {
			return err
		}
		if err := tx.MoveMeasurementJob(ctx, id, updated.Status, version, s.now()); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "chip_lot_task", id, action, "success", nil))
	})
}

func audit(meta RequestMeta, objectType, objectID, action, outcome string, detail []byte) repository.AuditInput {
	return repository.AuditInput{RequestID: meta.RequestID, CalibrationOperatorID: meta.CalibrationOperatorID, ObjectType: objectType, ObjectID: objectID, Action: action, Outcome: outcome, Detail: detail}
}
