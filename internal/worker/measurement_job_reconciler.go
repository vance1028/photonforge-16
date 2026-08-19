package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"photonforge-calibration/internal/domain"
)

type MeasurementJobExpiryRepository interface {
	ExpiringMeasurementJobs(context.Context, time.Time, int) ([]domain.MeasurementJob, error)
}

type MeasurementJobExpiryReconciler struct {
	repo    MeasurementJobExpiryRepository
	log     *slog.Logger
	metrics *Metrics
}

func NewMeasurementJobExpiryReconciler(repo MeasurementJobExpiryRepository, logger *slog.Logger, metrics *Metrics) *MeasurementJobExpiryReconciler {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &MeasurementJobExpiryReconciler{repo: repo, log: logger, metrics: metrics}
}

func (r *MeasurementJobExpiryReconciler) Reconcile(ctx context.Context, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.repo == nil {
		return fmt.Errorf("task expiry repository is nil")
	}
	r.metrics.RecordRun()
	items, err := r.repo.ExpiringMeasurementJobs(ctx, now, 100)
	if err != nil {
		r.metrics.RecordFailure()
		return err
	}
	r.metrics.RecordDue(len(items))
	for _, item := range items {
		r.log.Warn("task is near expiry", "measurement_job_id", item.ID, "task_code", item.TaskCode, "expires_at", item.ExpiresAt)
	}
	return nil
}
