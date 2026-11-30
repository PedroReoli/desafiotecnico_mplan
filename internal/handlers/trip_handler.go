package handlers

import (
	"net/http"
	"strconv"

	"github.com/mplan/escala-viagens/internal/services"
)

// TripHandler expõe os endpoints de alocação e cancelamento de viagens.
type TripHandler struct {
	service *services.AllocationService
}

// NewTripHandler cria um TripHandler.
func NewTripHandler(service *services.AllocationService) *TripHandler {
	return &TripHandler{service: service}
}

// Allocate trata POST /trips/{id}/allocate.
func (h *TripHandler) Allocate(w http.ResponseWriter, r *http.Request) {
	tripID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || tripID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_trip_id", "id da viagem inválido", nil)
		return
	}

	var req services.AllocateInput
	if err := decodeJSONStrict(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "corpo JSON inválido", nil)
		return
	}

	resp, err := h.service.AllocateTrip(r.Context(), tripID, req)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// Cancel trata POST /trips/{id}/cancel.
func (h *TripHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	tripID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || tripID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_trip_id", "id da viagem inválido", nil)
		return
	}

	resp, err := h.service.CancelTrip(r.Context(), tripID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}
