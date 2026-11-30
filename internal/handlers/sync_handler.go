package handlers

import (
	"net/http"

	"github.com/mplan/escala-viagens/internal/services"
)

type syncTripsRequest struct {
	Trips []services.SyncTripInput `json:"trips"`
}

// SyncHandler expõe o endpoint HTTP de sincronização de viagens.
type SyncHandler struct {
	service *services.SyncService
}

// NewSyncHandler cria um SyncHandler.
func NewSyncHandler(service *services.SyncService) *SyncHandler {
	return &SyncHandler{service: service}
}

// SyncTrips trata POST /sync/trips.
func (h *SyncHandler) SyncTrips(w http.ResponseWriter, r *http.Request) {
	var req syncTripsRequest
	if err := decodeJSONStrict(r, &req); err != nil || req.Trips == nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "corpo JSON inválido ou campo 'trips' ausente", nil)
		return
	}

	resp := h.service.SyncTrips(r.Context(), req.Trips)
	writeJSON(w, http.StatusOK, resp)
}
