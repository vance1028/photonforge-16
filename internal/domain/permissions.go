package domain

type Permission string

const (
	PermissionTestProgramWrite       Permission = "case_record:write"
	PermissionMeasurementJobComplete Permission = "chip_lot_task:complete"
	PermissionOpticalReadingRecord   Permission = "gas_reading:record"
	PermissionOpticalReadingReview   Permission = "gas_reading:review"
	PermissionDriftAlertClose        Permission = "safety_alert:close"
)

func (o CalibrationOperator) Permissions() []Permission {
	switch o.Role {
	case RoleChipLotOperator:
		return []Permission{PermissionMeasurementJobComplete}
	case RoleGasReadingOperator:
		return []Permission{PermissionOpticalReadingRecord}
	case RoleQualityReviewer:
		return []Permission{PermissionOpticalReadingReview}
	case RoleSafetySupervisor:
		return []Permission{PermissionTestProgramWrite, PermissionMeasurementJobComplete, PermissionOpticalReadingRecord, PermissionOpticalReadingReview, PermissionDriftAlertClose}
	default:
		return nil
	}
}

func (o CalibrationOperator) Has(permission Permission) bool {
	for _, item := range o.Permissions() {
		if item == permission {
			return true
		}
	}
	return false
}
