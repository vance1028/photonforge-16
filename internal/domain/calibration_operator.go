package domain

import (
	"fmt"
	"strings"
)

type CalibrationOperatorRole string

const (
	RoleChipLotOperator    CalibrationOperatorRole = "chip_lot_calibration_operator"
	RoleGasReadingOperator CalibrationOperatorRole = "gas_reading_calibration_operator"
	RoleQualityReviewer    CalibrationOperatorRole = "quality_reviewer"
	RoleSafetySupervisor   CalibrationOperatorRole = "safety_supervisor"
)

type CalibrationOperator struct {
	ID   string                  `json:"id"`
	Name string                  `json:"name"`
	Role CalibrationOperatorRole `json:"role"`
}

func (o CalibrationOperator) Validate() error {
	if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(o.Name) == "" {
		return fmt.Errorf("calibration_operator identity is required: %w", ErrConflict)
	}
	switch o.Role {
	case RoleChipLotOperator, RoleGasReadingOperator, RoleQualityReviewer, RoleSafetySupervisor:
		return nil
	default:
		return fmt.Errorf("unknown calibration_operator role: %w", ErrConflict)
	}
}

func (o CalibrationOperator) CanRecordOpticalReading() bool {
	if err := o.Validate(); err != nil {
		return false
	}
	switch o.Role {
	case RoleGasReadingOperator, RoleSafetySupervisor:
		return true
	default:
		return false
	}
}

func (o CalibrationOperator) Can(action string) bool {
	switch action {
	case "complete", "probe_transfer":
		return o.Role == RoleChipLotOperator || o.Role == RoleSafetySupervisor
	case "record_gas_reading":
		return o.Role == RoleGasReadingOperator || o.Role == RoleSafetySupervisor
	case "review_gas_reading":
		return o.Role == RoleQualityReviewer || o.Role == RoleSafetySupervisor
	case "close_case_record", "archive":
		return o.Role == RoleSafetySupervisor
	default:
		return false
	}
}
