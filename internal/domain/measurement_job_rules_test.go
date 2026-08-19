package domain

import (
	"errors"
	"testing"
	"time"
)

func TestProbeTransferValidation(t *testing.T) {
	c := ProbeTransfer{MeasurementJobID: "s1", To: "calibration_operator-2", Location: "lab", RecordedAt: time.Now().UTC()}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (ProbeTransfer{MeasurementJobID: "s1"}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("missing probe_transfer fields = %v", err)
	}
}

func TestMeasurementJobInProgressRequiresAcceptedAndUnexpired(t *testing.T) {
	now := time.Now().UTC()
	s := MeasurementJob{Status: MeasurementJobAccepted, ExpiresAt: now.Add(time.Hour)}
	if err := s.CanBePerformed(now); err != nil {
		t.Fatal(err)
	}
	s.Status = MeasurementJobCompleted
	if err := s.CanBePerformed(now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("status error = %v", err)
	}
	s.Status = MeasurementJobAccepted
	if err := s.CanBePerformed(now.Add(2 * time.Hour)); !errors.Is(err, ErrExpired) {
		t.Fatalf("expiry error = %v", err)
	}
}

func TestOpticalReadingDecisionRejectsNegativeLimit(t *testing.T) {
	status, err := OpticalReadingDecision(1, 2)
	if err != nil || status != OpticalReadingVerified {
		t.Fatalf("decision = %s, %v", status, err)
	}
	if _, err := OpticalReadingDecision(1, -1); !errors.Is(err, ErrConflict) {
		t.Fatalf("negative limit error = %v", err)
	}
}
