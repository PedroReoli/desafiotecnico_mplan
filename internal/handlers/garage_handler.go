package handlers

import (
	"net/http"

	"github.com/mplan/escala-viagens/internal/services"
)

// GarageHandler expõe os endpoints de escala diária e exportação por garagem.
type GarageHandler struct {
	service *services.ScheduleService
}

// NewGarageHandler cria um GarageHandler.
func NewGarageHandler(service *services.ScheduleService) *GarageHandler {
	return &GarageHandler{service: service}
}

// DailySchedule trata GET /garages/{code}/daily-schedule?date=AAAA-MM-DD.
func (h *GarageHandler) DailySchedule(w http.ResponseWriter, r *http.Request) {
	garageCode := r.PathValue("code")
	dateStr := r.URL.Query().Get("date")

	resp, err := h.service.GetDailySchedule(r.Context(), garageCode, dateStr)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// Export trata GET /garages/{code}/export?date=AAAA-MM-DD.
func (h *GarageHandler) Export(w http.ResponseWriter, r *http.Request) {
	garageCode := r.PathValue("code")
	dateStr := r.URL.Query().Get("date")

	payload, filename, err := h.service.ExportDailySchedule(r.Context(), garageCode, dateStr)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=us-ascii")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}
