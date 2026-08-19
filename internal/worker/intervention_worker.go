package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"photonforge-calibration/internal/service"
)

type DriftAlertWorker struct {
	service  *service.Service
	interval time.Duration
	log      *slog.Logger
}

func NewDriftAlertWorker(svc *service.Service, interval time.Duration, logger *slog.Logger) *DriftAlertWorker {
	if interval <= 0 {
		interval = time.Minute
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &DriftAlertWorker{service: svc, interval: interval, log: logger}
}

func (w *DriftAlertWorker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if w.service == nil {
			return fmt.Errorf("safety_alert service is nil")
		}
		if err := w.reconcile(ctx); err != nil && ctx.Err() == nil {
			w.log.Error("safety_alert reconciliation failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (w *DriftAlertWorker) reconcile(ctx context.Context) error {
	items, err := w.service.DueDriftAlerts(ctx, time.Now().UTC(), 100)
	if err != nil {
		return err
	}
	for _, item := range items {
		w.log.Warn("safety_alert is due", "measurement_job_id", item.MeasurementJobID, "kind", item.Kind, "due_at", item.DueAt)
	}
	return nil
}
