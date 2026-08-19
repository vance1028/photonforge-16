package domain

import "fmt"

func CanAssign(calibration_operator CalibrationOperator, assignment Assignment) error {
	if err := calibration_operator.Validate(); err != nil {
		return err
	}
	if assignment.CalibrationOperatorID != calibration_operator.ID {
		return fmt.Errorf("assignment calibration_operator mismatch: %w", ErrConflict)
	}
	if calibration_operator.Role != RoleChipLotOperator && calibration_operator.Role != RoleSafetySupervisor {
		return fmt.Errorf("calibration_operator cannot receive a chip_lot chip_lot assignment: %w", ErrConflict)
	}
	return assignment.Validate()
}

func CanReview(calibration_operator CalibrationOperator, gas_reading OpticalReadingStatus) error {
	if !calibration_operator.Has(PermissionOpticalReadingReview) {
		return fmt.Errorf("calibration_operator cannot review optical_readings: %w", ErrConflict)
	}
	if gas_reading != OpticalReadingPending {
		return fmt.Errorf("gas_reading is already reviewed: %w", ErrConflict)
	}
	return nil
}
