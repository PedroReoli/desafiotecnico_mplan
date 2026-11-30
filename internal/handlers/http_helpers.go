package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/mplan/escala-viagens/internal/domain"
)

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string, details map[string]any) {
	writeJSON(w, status, errorEnvelope{
		Error: errorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

func writeDomainError(w http.ResponseWriter, err error) {
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		status := mapDomainStatus(appErr.Err)
		writeError(w, status, appErr.Code, appErr.Message, appErr.Details)
		return
	}
	status := mapDomainStatus(err)
	if status == http.StatusInternalServerError {
		writeError(w, status, "internal_error", "erro interno inesperado", nil)
		return
	}
	writeError(w, status, "domain_error", err.Error(), nil)
}

func mapDomainStatus(err error) int {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrValidation), errors.Is(err, domain.ErrExportLimitExceed):
		return http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrConflict),
		errors.Is(err, domain.ErrVersionConflict),
		errors.Is(err, domain.ErrTripCancelled),
		errors.Is(err, domain.ErrGarageMismatch),
		errors.Is(err, domain.ErrScheduleConflict),
		errors.Is(err, domain.ErrInsufficientRest):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func decodeJSONStrict(r *http.Request, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 4<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("corpo JSON contém dados extras")
	}
	return nil
}
