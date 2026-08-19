package domain

import (
	"fmt"
	"strings"
	"time"
)

type DriftAlertStatus string

const (
	DriftAlertOpen       DriftAlertStatus = "open"
	DriftAlertInProgress DriftAlertStatus = "in_progress"
	DriftAlertClosed     DriftAlertStatus = "closed"
)

type DriftAlert struct {
	ID               string
	MeasurementJobID string
	Kind             string
	Status           DriftAlertStatus
	Reason           string
	DueAt            time.Time
	ClosedAt         *time.Time
}

func (d DriftAlert) Validate(now time.Time) error {
	if d.MeasurementJobID == "" || strings.TrimSpace(d.Kind) == "" || strings.TrimSpace(d.Reason) == "" {
		return fmt.Errorf("safety_alert fields are required: %w", ErrConflict)
	}
	switch d.Kind {
	case "reassess", "repeat_chip_lot", "safety_adjustment", "close_record":
	default:
		return fmt.Errorf("safety_alert kind is invalid: %w", ErrConflict)
	}
	if d.DueAt.Before(now.Add(-24 * time.Hour)) {
		return fmt.Errorf("safety_alert due time is too old: %w", ErrConflict)
	}
	if d.Status == DriftAlertClosed && d.ClosedAt == nil {
		return fmt.Errorf("closed safety_alert needs closed_at: %w", ErrConflict)
	}
	return nil
}

func (d DriftAlert) IsDue(now time.Time) bool {
	return d.Status != DriftAlertClosed && !d.DueAt.After(now)
}
