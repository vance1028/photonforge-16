package httpapi

import (
	"encoding/json"
	"testing"
	"time"

	"photonforge-calibration/internal/repository"
)

func TestRepositoryInputsDecodePublicJSONFields(t *testing.T) {
	observedAt := "2026-08-18T09:00:00Z"

	var task repository.MeasurementJobInput
	decodeContractJSON(t, `{"case_id":"case_record-1","chip_lot_id":"chip_lot-1","task_code":"S-1","expires_at":"2026-08-18T10:00:00Z"}`, &task)
	if task.CaseID != "case_record-1" || task.ChipLotID != "chip_lot-1" || task.TaskCode != "S-1" || task.ExpiresAt.IsZero() {
		t.Fatalf("task input = %+v", task)
	}

	var case_recordBatch case_recordBatchRequest
	decodeContractJSON(t, `{"code":"ROUND-1","method":"evening-chip_lot","capacity":2,"measurement_job_ids":["task-1"]}`, &case_recordBatch)
	if case_recordBatch.Code != "ROUND-1" || case_recordBatch.Method != "evening-chip_lot" || case_recordBatch.Capacity != 2 || len(case_recordBatch.MeasurementJobIDs) != 1 {
		t.Fatalf("case_recordBatch input = %+v", case_recordBatch)
	}

	var gas_reading repository.OpticalReadingInput
	decodeContractJSON(t, `{"measurement_job_id":"task-1","calibration_run_id":"round-1","recorded_by":"gas_readingOperator-1","risk_score":2.5,"scale":"chip_lot-risk","alert_threshold":5,"observed_at":"`+observedAt+`"}`, &gas_reading)
	if gas_reading.MeasurementJobID != "task-1" || gas_reading.CalibrationRunID != "round-1" || gas_reading.RecorderID != "gas_readingOperator-1" || gas_reading.ObservedAt.IsZero() {
		t.Fatalf("gas_reading input = %+v", gas_reading)
	}

	var safety_alert repository.DriftAlertInput
	decodeContractJSON(t, `{"measurement_job_id":"task-1","kind":"repeat_chip_lot","reason":"verification","due_at":"2026-08-18T11:00:00Z"}`, &safety_alert)
	if safety_alert.MeasurementJobID != "task-1" || safety_alert.Kind != "repeat_chip_lot" || safety_alert.DueAt.IsZero() {
		t.Fatalf("safety_alert input = %+v", safety_alert)
	}

	if gas_reading.ObservedAt.Format(time.RFC3339) != observedAt {
		t.Fatalf("observed_at = %s", gas_reading.ObservedAt.Format(time.RFC3339))
	}
}

func decodeContractJSON(t *testing.T, value string, destination any) {
	t.Helper()
	if err := json.Unmarshal([]byte(value), destination); err != nil {
		t.Fatal(err)
	}
}
