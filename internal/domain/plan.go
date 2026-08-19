package domain

import (
	"fmt"
	"strings"
	"time"
)

type ChipLot struct {
	ID             string `json:"id"`
	CaseID         string `json:"case_id"`
	Code           string `json:"code"`
	TestbedSlot    string `json:"testbed_slot"`
	RequiredCycles int    `json:"required_cycles"`
	Completed      int    `json:"completed_cycles"`
}

func (s ChipLot) Validate() error {
	if strings.TrimSpace(s.Code) == "" || strings.TrimSpace(s.TestbedSlot) == "" {
		return fmt.Errorf("chip_lot code and testbed_slot are required: %w", ErrConflict)
	}
	if s.RequiredCycles < 1 {
		return fmt.Errorf("chip_lot requires at least one task: %w", ErrConflict)
	}
	if s.Completed < 0 || s.Completed > s.RequiredCycles {
		return fmt.Errorf("chip_lot completed task count is invalid: %w", ErrConflict)
	}
	return nil
}

func TestProgramExecutionAllowed(case_record TestProgram, now time.Time) bool {
	if case_record.Status != TestProgramActive {
		return false
	}
	if now.Before(case_record.StartsAt) {
		return false
	}
	return now.Before(case_record.EndsAt)
}

func (p TestProgram) CanExecuteAt(now time.Time) bool {
	return p.Status == TestProgramActive && !now.Before(p.StartsAt) && now.Before(p.EndsAt)
}

func (p TestProgram) RemainingWindow(now time.Time) time.Duration {
	if now.After(p.EndsAt) {
		return 0
	}
	return p.EndsAt.Sub(now)
}

func (p TestProgram) Summary() map[string]any {
	return map[string]any{"id": p.ID, "code": p.Code, "status": p.Status, "timezone": p.Timezone, "starts_at": p.StartsAt, "ends_at": p.EndsAt, "version": p.Version}
}
