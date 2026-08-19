package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"photonforge-calibration/internal/console"
	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
	"photonforge-calibration/internal/service"
)

type API struct {
	service      *service.Service
	ready        func(context.Context) error
	consoleStore *console.Store
}

func New(svc *service.Service, ready func(context.Context) error) *API {
	return &API{service: svc, ready: ready}
}

func (a *API) WithConsole(store *console.Store) *API {
	a.consoleStore = store
	return a
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /readyz", a.readyz)
	mux.HandleFunc("POST /v1/cases", a.createTestProgram)
	mux.HandleFunc("POST /v1/cases/{id}/schedule", a.scheduleTestProgram)
	mux.HandleFunc("POST /v1/cases/{id}/activate", a.activateTestProgram)
	mux.HandleFunc("POST /v1/cases/{id}/close", a.closeTestProgram)
	mux.HandleFunc("GET /v1/cases/{id}/progress", a.case_recordProgress)
	mux.HandleFunc("GET /v1/cases", a.listTestPrograms)
	mux.HandleFunc("GET /v1/cases/{id}/chip_lots", a.listTestProgramChipLots)
	mux.HandleFunc("GET /v1/cases/{id}/report", a.complianceReport)
	mux.HandleFunc("POST /v1/calibration_operators", a.createCalibrationOperator)
	mux.HandleFunc("GET /v1/calibration_operators", a.listCalibrationOperators)
	mux.HandleFunc("POST /v1/calibration_operators/{id}/rename", a.renameCalibrationOperator)
	mux.HandleFunc("POST /v1/assignments", a.createAssignment)
	mux.HandleFunc("POST /v1/assignments/{id}/advance", a.advanceAssignment)
	mux.HandleFunc("POST /v1/measurement_jobs", a.createMeasurementJob)
	mux.HandleFunc("POST /v1/measurement_jobs/{id}/complete", a.completeMeasurementJob)
	mux.HandleFunc("POST /v1/measurement_jobs/{id}/probe_transfer", a.transferMeasurementJob)
	mux.HandleFunc("POST /v1/measurement_jobs/{id}/accept", a.acceptMeasurementJob)
	mux.HandleFunc("POST /v1/measurement_jobs/{id}/archive", a.archiveMeasurementJob)
	mux.HandleFunc("GET /v1/measurement_jobs", a.listMeasurementJobs)
	mux.HandleFunc("POST /v1/calibration_runs", a.createCalibrationRun)
	mux.HandleFunc("POST /v1/calibration_runs/{id}/start", a.startCalibrationRun)
	mux.HandleFunc("POST /v1/calibration_runs/{id}/complete", a.completeCalibrationRun)
	mux.HandleFunc("POST /v1/calibration_runs/{id}/cancel", a.cancelCalibrationRun)
	mux.HandleFunc("POST /v1/gas_reading", a.submitOpticalReading)
	mux.HandleFunc("POST /v1/gas_reading/{id}/review", a.reviewOpticalReading)
	mux.HandleFunc("POST /v1/drift_alerts", a.openDriftAlert)
	mux.HandleFunc("POST /v1/drift_alerts/{id}/start", a.startDriftAlert)
	mux.HandleFunc("POST /v1/drift_alerts/{id}/close", a.closeDriftAlert)
	mux.HandleFunc("GET /v1/audit", a.queryAudit)
	mux.HandleFunc("GET /v1/audit/{object_type}/{object_id}", a.auditHistory)
	if a.consoleStore != nil {
		a.registerConsoleRoutes(mux)
	}
	return requestMiddleware(mux)
}

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "alive"})
}

func (a *API) readyz(w http.ResponseWriter, r *http.Request) {
	if a.ready != nil {
		if err := a.ready(r.Context()); err != nil {
			writeError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

type case_recordRequest struct {
	Code      string                    `json:"code"`
	Name      string                    `json:"name"`
	Timezone  string                    `json:"timezone"`
	StartsAt  time.Time                 `json:"starts_at"`
	EndsAt    time.Time                 `json:"ends_at"`
	CreatedBy string                    `json:"created_by"`
	ChipLots  []repository.ChipLotInput `json:"chip_lots"`
}

func (a *API) createTestProgram(w http.ResponseWriter, r *http.Request) {
	var in case_recordRequest
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreateTestProgram(r.Context(), meta(r), service.CreateTestProgramRequest{Code: in.Code, Name: in.Name, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, CreatedBy: in.CreatedBy, ChipLots: in.ChipLots})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

type versionRequest struct {
	Version int64 `json:"version"`
}

func (a *API) scheduleTestProgram(w http.ResponseWriter, r *http.Request) {
	a.advanceTestProgram(w, r, domain.TestProgramScheduled)
}
func (a *API) activateTestProgram(w http.ResponseWriter, r *http.Request) {
	a.advanceTestProgram(w, r, domain.TestProgramActive)
}
func (a *API) closeTestProgram(w http.ResponseWriter, r *http.Request) {
	a.advanceTestProgram(w, r, domain.TestProgramClosed)
}

func (a *API) advanceTestProgram(w http.ResponseWriter, r *http.Request, next domain.TestProgramStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	switch next {
	case domain.TestProgramScheduled:
		err = a.service.ScheduleTestProgram(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.TestProgramActive:
		err = a.service.ActivateTestProgram(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.TestProgramClosed:
		err = a.service.CloseTestProgram(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) createMeasurementJob(w http.ResponseWriter, r *http.Request) {
	var in repository.MeasurementJobInput
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreateMeasurementJob(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (a *API) completeMeasurementJob(w http.ResponseWriter, r *http.Request) {
	a.moveMeasurementJob(w, r, domain.MeasurementJobCompleted)
}

func (a *API) archiveMeasurementJob(w http.ResponseWriter, r *http.Request) {
	a.moveMeasurementJob(w, r, domain.MeasurementJobArchived)
}

func (a *API) moveMeasurementJob(w http.ResponseWriter, r *http.Request, next domain.MeasurementJobStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	if next == domain.MeasurementJobCompleted {
		err = a.service.CompleteMeasurementJob(r.Context(), meta(r), r.PathValue("id"), in.Version)
	} else {
		err = a.service.ArchiveMeasurementJob(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) transferMeasurementJob(w http.ResponseWriter, r *http.Request) {
	a.probe_transfer(w, r, domain.MeasurementJobProbeTransferPending)
}

func (a *API) acceptMeasurementJob(w http.ResponseWriter, r *http.Request) {
	a.probe_transfer(w, r, domain.MeasurementJobAccepted)
}

type probe_transferRequest struct {
	From       *string   `json:"from_operator"`
	To         string    `json:"to_operator"`
	Location   string    `json:"location"`
	RecordedAt time.Time `json:"recorded_at"`
	Note       string    `json:"note"`
	Version    int64     `json:"version"`
}

func (a *API) probe_transfer(w http.ResponseWriter, r *http.Request, next domain.MeasurementJobStatus) {
	var in probe_transferRequest
	if !decode(w, r, &in) {
		return
	}
	if in.RecordedAt.IsZero() {
		in.RecordedAt = time.Now().UTC()
	}
	input := repository.ProbeTransferInput{MeasurementJobID: r.PathValue("id"), From: in.From, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt, Note: in.Note}
	var err error
	if next == domain.MeasurementJobProbeTransferPending {
		err = a.service.ProbeTransferChecked(r.Context(), meta(r), input, in.Version)
	} else {
		err = a.service.AcceptChecked(r.Context(), meta(r), input, in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) listMeasurementJobs(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := a.service.ListMeasurementJobs(r.Context(), offset, limit, r.URL.Query().Get("case_id"), domain.MeasurementJobStatus(r.URL.Query().Get("status")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

type case_recordBatchRequest struct {
	repository.CalibrationRunInput
	MeasurementJobIDs []string `json:"measurement_job_ids"`
}

func (a *API) createCalibrationRun(w http.ResponseWriter, r *http.Request) {
	var in case_recordBatchRequest
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.CreateCalibrationRun(r.Context(), meta(r), in.CalibrationRunInput, append([]string(nil), in.MeasurementJobIDs...))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) submitOpticalReading(w http.ResponseWriter, r *http.Request) {
	var in repository.OpticalReadingInput
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.SubmitOpticalReading(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

type reviewRequest struct {
	MeasurementJobID      string `json:"measurement_job_id"`
	Accepted              bool   `json:"accepted"`
	OpticalReadingVersion int64  `json:"gas_reading_version"`
	MeasurementJobVersion int64  `json:"task_version"`
}

func (a *API) reviewOpticalReading(w http.ResponseWriter, r *http.Request) {
	var in reviewRequest
	if !decode(w, r, &in) {
		return
	}
	err := a.service.ReviewOpticalReading(r.Context(), meta(r), r.PathValue("id"), in.MeasurementJobID, in.Accepted, in.OpticalReadingVersion, in.MeasurementJobVersion)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reviewed"})
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeError(w, fmt.Errorf("invalid json: %w", domain.ErrConflict))
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, fmt.Errorf("request body must contain one json value: %w", domain.ErrConflict))
		return false
	}
	return true
}

func meta(r *http.Request) service.RequestMeta {
	calibration_operator := strings.TrimSpace(r.Header.Get("X-CalibrationOperator-ID"))
	var calibration_operatorID *string
	if _, err := uuid.Parse(calibration_operator); err == nil {
		calibration_operatorID = &calibration_operator
	}
	return service.RequestMeta{RequestID: requestID(r.Context()), CalibrationOperatorID: calibration_operatorID}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, code = http.StatusNotFound, "not_found"
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrInvalidTransition):
		status, code = http.StatusConflict, "conflict"
	case errors.Is(err, domain.ErrCapacityExceeded):
		status, code = http.StatusUnprocessableEntity, "capacity_exceeded"
	case errors.Is(err, domain.ErrExpired):
		status, code = http.StatusUnprocessableEntity, "expired"
	}
	writeJSON(w, status, map[string]string{"code": code, "message": err.Error(), "request_id": requestIDFromWriter(w)})
}

func requestIDFromWriter(w http.ResponseWriter) string { return w.Header().Get("X-Request-ID") }
