package domain

import (
	"fmt"
	"strings"
	"time"
)

type ProbeTransfer struct {
	MeasurementJobID string
	From             string
	To               string
	Location         string
	RecordedAt       time.Time
}

func (c ProbeTransfer) Validate() error {
	if strings.TrimSpace(c.MeasurementJobID) == "" || strings.TrimSpace(c.To) == "" || strings.TrimSpace(c.Location) == "" {
		return fmt.Errorf("probe_transfer task, receiver and location are required: %w", ErrConflict)
	}
	if !c.RecordedAt.IsZero() && c.RecordedAt.After(time.Now().UTC().Add(5*time.Minute)) {
		return fmt.Errorf("probe_transfer timestamp is in the future: %w", ErrConflict)
	}
	return nil
}

func (s MeasurementJob) CanBePerformed(now time.Time) error {
	if s.Status != MeasurementJobAccepted {
		return fmt.Errorf("task is not accepted: %w", ErrInvalidTransition)
	}
	if now.After(s.ExpiresAt) {
		return ErrExpired
	}
	return nil
}

func (s MeasurementJob) CanBeArchived() bool {
	return s.Status == MeasurementJobVerified || s.Status == MeasurementJobRejected
}

func OpticalReadingDecision(riskScore, alertThreshold float64) (OpticalReadingStatus, error) {
	if alertThreshold < 0 {
		return "", fmt.Errorf("alert threshold cannot be negative: %w", ErrConflict)
	}
	if riskScore > alertThreshold {
		return OpticalReadingRejected, nil
	}
	return OpticalReadingVerified, nil
}
