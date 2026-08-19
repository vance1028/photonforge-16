package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/httpapi"
	"photonforge-calibration/internal/repository"
	"photonforge-calibration/internal/service"
)

func apiRequest(t *testing.T, handler http.Handler, method, path string, body any, calibration_operatorID string, wantStatus int, target any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "http-contract")
	if calibration_operatorID != "" {
		req.Header.Set("X-CalibrationOperator-ID", calibration_operatorID)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != wantStatus {
		t.Fatalf("%s %s status=%d want=%d body=%s", method, path, res.Code, wantStatus, res.Body.String())
	}
	if res.Header().Get("X-Request-ID") != "http-contract" {
		t.Fatalf("%s %s request id=%q", method, path, res.Header().Get("X-Request-ID"))
	}
	if target != nil {
		if err := json.Unmarshal(res.Body.Bytes(), target); err != nil {
			t.Fatalf("%s %s decode response: %v body=%s", method, path, err, res.Body.String())
		}
	}
}

func createCalibrationOperatorHTTP(t *testing.T, handler http.Handler, name string, role domain.CalibrationOperatorRole) domain.CalibrationOperator {
	t.Helper()
	var calibration_operator domain.CalibrationOperator
	apiRequest(t, handler, http.MethodPost, "/v1/calibration_operators", map[string]any{"name": name, "role": role}, "", http.StatusCreated, &calibration_operator)
	if calibration_operator.ID == "" || calibration_operator.Role != role {
		t.Fatalf("calibration_operator=%+v", calibration_operator)
	}
	return calibration_operator
}

func TestHTTPWorkflowCoversPublicBackendRoutes(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	now := time.Now().UTC().Truncate(time.Second)
	svc := service.New(repository.NewPostgres(pool)).WithClock(func() time.Time { return now })
	handler := httpapi.New(svc, pool.Ping).Handler()

	apiRequest(t, handler, http.MethodGet, "/healthz", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/readyz", nil, "", http.StatusOK, nil)

	field := createCalibrationOperatorHTTP(t, handler, "ChipLotOperator Lin", domain.RoleChipLotOperator)
	gas_readingOperator := createCalibrationOperatorHTTP(t, handler, "GasReadingOperator Zhao", domain.RoleGasReadingOperator)
	reviewer := createCalibrationOperatorHTTP(t, handler, "Safety Reviewer Chen", domain.RoleQualityReviewer)
	apiRequest(t, handler, http.MethodPost, "/v1/calibration_operators/"+field.ID+"/rename", map[string]any{"name": "Senior ChipLotOperator Lin"}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/calibration_operators?role=chip_lot_calibration_operator", nil, "", http.StatusOK, nil)

	request := map[string]any{
		"code": "HTTP-PLAN", "name": "HTTP workflow", "timezone": "UTC",
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(24 * time.Hour), "created_by": field.ID,
		"chip_lots": []map[string]any{{"code": "CHIP_LOT-01", "testbed_slot": "A-101", "required_cycles": 2}},
	}
	var case_record service.CreateTestProgramResponse
	apiRequest(t, handler, http.MethodPost, "/v1/cases", request, field.ID, http.StatusCreated, &case_record)
	if case_record.TestProgram.ID == "" || len(case_record.ChipLotIDs) != 1 {
		t.Fatalf("case_record=%+v", case_record)
	}
	case_recordID, chip_lotID := case_record.TestProgram.ID, case_record.ChipLotIDs[0]
	apiRequest(t, handler, http.MethodGet, "/v1/cases?search=HTTP", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/cases/"+case_recordID+"/chip_lots", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/cases/"+case_recordID+"/schedule", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/cases/"+case_recordID+"/activate", map[string]any{"version": 2}, field.ID, http.StatusOK, nil)

	var assignment domain.Assignment
	apiRequest(t, handler, http.MethodPost, "/v1/assignments", map[string]any{
		"case_id": case_recordID, "chip_lot_id": chip_lotID, "calibration_operator_id": field.ID,
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &assignment)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "active", "version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "completed", "version": 2}, field.ID, http.StatusOK, nil)

	createMeasurementJob := func(code string) domain.MeasurementJob {
		var task domain.MeasurementJob
		apiRequest(t, handler, http.MethodPost, "/v1/measurement_jobs", map[string]any{
			"case_id": case_recordID, "chip_lot_id": chip_lotID, "task_code": code, "expires_at": now.Add(12 * time.Hour),
		}, field.ID, http.StatusCreated, &task)
		apiRequest(t, handler, http.MethodPost, "/v1/measurement_jobs/"+task.ID+"/complete", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/measurement_jobs/"+task.ID+"/probe_transfer", map[string]any{
			"to_operator": field.ID, "location": "A-101", "recorded_at": now, "version": 2,
		}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/measurement_jobs/"+task.ID+"/accept", map[string]any{
			"from_operator": field.ID, "to_operator": gas_readingOperator.ID, "location": "East chip_lot station", "recorded_at": now.Add(time.Minute), "version": 3,
		}, gas_readingOperator.ID, http.StatusOK, nil)
		return task
	}

	first := createMeasurementJob("HTTP-TASK-01")
	apiRequest(t, handler, http.MethodGet, "/v1/measurement_jobs?case_id="+case_recordID+"&status=accepted", nil, "", http.StatusOK, nil)
	var case_recordBatch map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/calibration_runs", map[string]any{
		"code": "HTTP-ROUND-01", "method": "evening-chip_lot", "capacity": 1, "measurement_job_ids": []string{first.ID},
	}, gas_readingOperator.ID, http.StatusCreated, &case_recordBatch)
	case_recordBatchID := case_recordBatch["id"]
	apiRequest(t, handler, http.MethodPost, "/v1/calibration_runs/"+case_recordBatchID+"/start?version=1", nil, gas_readingOperator.ID, http.StatusOK, nil)
	var gas_reading map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/gas_reading", map[string]any{
		"measurement_job_id": first.ID, "calibration_run_id": case_recordBatchID, "recorded_by": gas_readingOperator.ID,
		"risk_score": 3.5, "scale": "chip_lot-risk", "alert_threshold": 5.0, "observed_at": now,
	}, gas_readingOperator.ID, http.StatusCreated, &gas_reading)
	apiRequest(t, handler, http.MethodPost, "/v1/gas_reading/"+gas_reading["id"]+"/review", map[string]any{
		"measurement_job_id": first.ID, "accepted": true, "gas_reading_version": 1, "task_version": 5,
	}, reviewer.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/calibration_runs/"+case_recordBatchID+"/complete?version=2", nil, gas_readingOperator.ID, http.StatusOK, nil)

	var safety_alert map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/drift_alerts", map[string]any{
		"measurement_job_id": first.ID, "kind": "close_record", "reason": "scheduled record closure", "due_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &safety_alert)
	apiRequest(t, handler, http.MethodPost, "/v1/drift_alerts/"+safety_alert["id"]+"/start", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/drift_alerts/"+safety_alert["id"]+"/close", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/measurement_jobs/"+first.ID+"/archive", map[string]any{"version": 6}, field.ID, http.StatusOK, nil)

	second := createMeasurementJob("HTTP-TASK-02")
	var cancelCalibrationRun map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/calibration_runs", map[string]any{
		"code": "HTTP-ROUND-02", "method": "evening-chip_lot", "capacity": 1, "measurement_job_ids": []string{second.ID},
	}, gas_readingOperator.ID, http.StatusCreated, &cancelCalibrationRun)
	apiRequest(t, handler, http.MethodPost, "/v1/calibration_runs/"+cancelCalibrationRun["id"]+"/cancel?version=1", nil, gas_readingOperator.ID, http.StatusOK, nil)
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM measurement_jobs WHERE id=$1`, second.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.MeasurementJobAccepted) {
		t.Fatalf("cancelled case_recordBatch left task status=%s", status)
	}
	var collected int
	if err := pool.QueryRow(ctx, `SELECT completed_cycles FROM chip_lots WHERE id=$1`, chip_lotID).Scan(&collected); err != nil {
		t.Fatal(err)
	}
	if collected != 2 {
		t.Fatalf("chip_lot completed_cycles=%d want=2", collected)
	}

	apiRequest(t, handler, http.MethodGet, "/v1/cases/"+case_recordID+"/progress", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/cases/"+case_recordID+"/report", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, fmt.Sprintf("/v1/audit/chip_lot_task/%s?limit=20", first.ID), nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/cases/"+case_recordID+"/close", map[string]any{"version": 3}, field.ID, http.StatusOK, nil)
}
