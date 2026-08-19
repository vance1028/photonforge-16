package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"photonforge-calibration/internal/repository"
)

type cancellationRepository struct {
	repository.Repository
}

func (cancellationRepository) DueDriftAlerts(ctx context.Context, _ time.Time, _ int) ([]repository.DriftAlertInput, error) {
	return nil, ctx.Err()
}

func (cancellationRepository) DueDriftAlertsDetached(context.Context, time.Time, int) ([]repository.DriftAlertInput, error) {
	return nil, nil
}

func TestDueDriftAlertQueryPreservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := New(cancellationRepository{}).DueDriftAlerts(ctx, time.Now().UTC(), 10)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v", err)
	}
}
