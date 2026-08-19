package domain

import "testing"

func TestStatusCountsIncludesOnlyObservedStatuses(t *testing.T) {
	counts := StatusCounts([]MeasurementJob{{Status: MeasurementJobAccepted}, {Status: MeasurementJobAccepted}, {Status: MeasurementJobRejected}})
	if counts[MeasurementJobAccepted] != 2 || counts[MeasurementJobRejected] != 1 || counts[MeasurementJobVerified] != 0 {
		t.Fatalf("counts=%v", counts)
	}
}

func TestTestProgramProgressCompleteRequiresNoRejectedMeasurementJobs(t *testing.T) {
	progress := TestProgramProgress{Required: 2, Completed: 2}
	if !progress.Complete() {
		t.Fatal("complete progress rejected")
	}
	progress.Rejected = 1
	if progress.Complete() {
		t.Fatal("rejected progress marked complete")
	}
}

func TestCalibrationOperatorCanAction(t *testing.T) {
	calibration_operator := CalibrationOperator{ID: "o", Name: "Supervisor", Role: RoleSafetySupervisor}
	if !calibration_operator.Can("archive") || !calibration_operator.Can("review_gas_reading") {
		t.Fatal("safety_supervisor permissions missing")
	}
	field := CalibrationOperator{ID: "f", Name: "Field", Role: RoleChipLotOperator}
	if field.Can("archive") {
		t.Fatal("chip_lot_calibration_operator can archive")
	}
}
