package httpapi

import (
	"net/http"
	"time"

	"photonforge-calibration/internal/domain"
	"photonforge-calibration/internal/repository"
)

type assignmentRequest struct {
	CaseID                string    `json:"case_id"`
	ChipLotID             string    `json:"chip_lot_id"`
	CalibrationOperatorID string    `json:"calibration_operator_id"`
	StartsAt              time.Time `json:"starts_at"`
	EndsAt                time.Time `json:"ends_at"`
}

func (a *API) createAssignment(w http.ResponseWriter, r *http.Request) {
	var in assignmentRequest
	if !decode(w, r, &in) {
		return
	}
	calibration_operator, err := a.service.LoadCalibrationOperator(r.Context(), in.CalibrationOperatorID)
	if err != nil {
		writeError(w, err)
		return
	}
	assignment := repository.NewAssignment(in.CaseID, in.ChipLotID, in.CalibrationOperatorID, in.StartsAt, in.EndsAt)
	if err := a.service.AssignChipLot(r.Context(), meta(r), assignment, calibration_operator); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, assignment)
}

type assignmentAdvanceRequest struct {
	Status  string `json:"status"`
	Version int64  `json:"version"`
}

func (a *API) advanceAssignment(w http.ResponseWriter, r *http.Request) {
	var in assignmentAdvanceRequest
	if !decode(w, r, &in) {
		return
	}
	if in.Status != "active" && in.Status != "completed" && in.Status != "cancelled" {
		writeError(w, domain.ErrConflict)
		return
	}
	if err := a.service.AdvanceAssignment(r.Context(), meta(r), r.PathValue("id"), in.Status, in.Version); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": in.Status})
}
