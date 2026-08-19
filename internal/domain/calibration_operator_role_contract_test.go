package domain

import "testing"

func TestOpticalReadingRecordingRequiresGasReadingOperatorRole(t *testing.T) {
	tests := []struct {
		role    CalibrationOperatorRole
		allowed bool
	}{
		{role: RoleChipLotOperator, allowed: false},
		{role: RoleQualityReviewer, allowed: false},
		{role: RoleGasReadingOperator, allowed: true},
		{role: RoleSafetySupervisor, allowed: true},
	}
	for _, test := range tests {
		calibration_operator := CalibrationOperator{ID: "calibration_operator", Name: "CalibrationOperator", Role: test.role}
		if actual := calibration_operator.CanRecordOpticalReading(); actual != test.allowed {
			t.Fatalf("role=%s allowed=%v", test.role, actual)
		}
	}
}
