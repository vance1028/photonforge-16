package httpapi

import (
	"net/http"

	"photonforge-calibration/internal/domain"
)

func (a *API) listCalibrationOperators(w http.ResponseWriter, r *http.Request) {
	items, total, err := a.service.ListCalibrationOperators(r.Context(), domain.CalibrationOperatorRole(r.URL.Query().Get("role")), 50, 0)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

type renameCalibrationOperatorRequest struct {
	Name string `json:"name"`
}

func (a *API) renameCalibrationOperator(w http.ResponseWriter, r *http.Request) {
	var in renameCalibrationOperatorRequest
	if !decode(w, r, &in) {
		return
	}
	if err := a.service.RenameCalibrationOperator(r.Context(), meta(r), r.PathValue("id"), in.Name); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "renamed"})
}
