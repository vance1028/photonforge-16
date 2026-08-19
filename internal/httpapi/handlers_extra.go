package httpapi

import (
	"net/http"
	"strconv"

	"photonforge-calibration/internal/domain"
)

type calibration_operatorRequest struct {
	Name string                         `json:"name"`
	Role domain.CalibrationOperatorRole `json:"role"`
}

func (a *API) createCalibrationOperator(w http.ResponseWriter, r *http.Request) {
	var in calibration_operatorRequest
	if !decode(w, r, &in) {
		return
	}
	calibration_operator, err := a.service.RegisterCalibrationOperator(r.Context(), meta(r), in.Name, in.Role)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, calibration_operator)
}

func (a *API) case_recordProgress(w http.ResponseWriter, r *http.Request) {
	progress, err := a.service.TestProgramProgress(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, progress)
}

func (a *API) case_recordBatchVersion(w http.ResponseWriter, r *http.Request) (int64, bool) {
	version, err := strconv.ParseInt(r.URL.Query().Get("version"), 10, 64)
	if err != nil || version < 1 {
		writeError(w, domain.ErrConflict)
		return 0, false
	}
	return version, true
}

func (a *API) startCalibrationRun(w http.ResponseWriter, r *http.Request) {
	a.changeCalibrationRun(w, r, "start")
}
func (a *API) completeCalibrationRun(w http.ResponseWriter, r *http.Request) {
	a.changeCalibrationRun(w, r, "complete")
}
func (a *API) cancelCalibrationRun(w http.ResponseWriter, r *http.Request) {
	a.changeCalibrationRun(w, r, "cancel")
}

func (a *API) changeCalibrationRun(w http.ResponseWriter, r *http.Request, action string) {
	version, ok := a.case_recordBatchVersion(w, r)
	if !ok {
		return
	}
	var err error
	switch action {
	case "start":
		err = a.service.StartCalibrationRun(r.Context(), meta(r), r.PathValue("id"), version)
	case "complete":
		err = a.service.CompleteCalibrationRun(r.Context(), meta(r), r.PathValue("id"), version)
	case "cancel":
		err = a.service.CancelCalibrationRun(r.Context(), meta(r), r.PathValue("id"), version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": action})
}
