package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type CalibrationRunJob struct {
	ID          string
	Attempts    int
	MaxAttempts int
}
type CalibrationRunExecutor interface {
	Execute(context.Context, CalibrationRunJob) error
}

type CalibrationRunProcessor struct {
	executor CalibrationRunExecutor
	policy   RetryPolicy
	logger   *slog.Logger
	metrics  *Metrics
}

func NewCalibrationRunProcessor(executor CalibrationRunExecutor, policy RetryPolicy, logger *slog.Logger, metrics *Metrics) *CalibrationRunProcessor {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &CalibrationRunProcessor{executor: executor, policy: policy, logger: logger, metrics: metrics}
}

func (p *CalibrationRunProcessor) Process(ctx context.Context, job CalibrationRunJob) error {
	if job.ID == "" {
		return fmt.Errorf("case_recordBatch job id is required")
	}
	if p.executor == nil {
		return fmt.Errorf("case_recordBatch executor is nil")
	}
	policy := p.policy
	if job.MaxAttempts > 0 && policy.Attempts > job.MaxAttempts {
		policy.Attempts = job.MaxAttempts
	}
	start := time.Now()
	err := RunWithRetry(ctx, policy, func(callCtx context.Context) error { job.Attempts++; return p.executor.Execute(callCtx, job) })
	p.metrics.RecordRun()
	if err != nil {
		p.metrics.RecordFailure()
		p.logger.Error("case_recordBatch job failed", "calibration_run_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start), "error", err)
		return err
	}
	p.logger.Info("case_recordBatch job completed", "calibration_run_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start))
	return nil
}
