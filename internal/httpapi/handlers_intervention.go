package httpapi

import (
	"net/http"

	"photonforge-calibration/internal/repository"
)

func (a *API) openDriftAlert(w http.ResponseWriter, r *http.Request) {
	var in repository.DriftAlertInput
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.OpenDriftAlert(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) closeDriftAlert(w http.ResponseWriter, r *http.Request) {
	if err := a.service.CloseDriftAlert(r.Context(), meta(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}

func (a *API) startDriftAlert(w http.ResponseWriter, r *http.Request) {
	if err := a.service.MarkDriftAlertInProgress(r.Context(), meta(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "in_progress"})
}
