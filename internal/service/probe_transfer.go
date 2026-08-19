package service

import (
	"context"
	"fmt"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
)

func (s *Service) VerifyProbeTransfer(ctx context.Context, taskID string) ([]repository.ProbeTransferRecord, error) {
	repo, ok := s.repo.(interface {
		ListProbeTransfer(context.Context, string) ([]repository.ProbeTransferRecord, error)
	})
	if !ok {
		return nil, fmt.Errorf("probe_transfer repository unavailable")
	}
	items, err := repo.ListProbeTransfer(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := repository.ValidateProbeTransferSequence(items); err != nil {
		return nil, err
	}
	return append([]repository.ProbeTransferRecord(nil), items...), nil
}

func (s *Service) ProbeTransferChecked(ctx context.Context, meta RequestMeta, in repository.ProbeTransferInput, version int64) error {
	if in.RecordedAt.IsZero() {
		in.RecordedAt = s.now()
	}
	probe_transfer := domain.ProbeTransfer{MeasurementJobID: in.MeasurementJobID, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt}
	if err := probe_transfer.Validate(); err != nil {
		return err
	}
	return s.ProbeTransferMeasurementJob(ctx, meta, in, version)
}

func (s *Service) AcceptChecked(ctx context.Context, meta RequestMeta, in repository.ProbeTransferInput, version int64) error {
	if in.RecordedAt.IsZero() {
		in.RecordedAt = s.now()
	}
	probe_transfer := domain.ProbeTransfer{MeasurementJobID: in.MeasurementJobID, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt}
	if err := probe_transfer.Validate(); err != nil {
		return err
	}
	return s.AcceptMeasurementJob(ctx, meta, in, version)
}
